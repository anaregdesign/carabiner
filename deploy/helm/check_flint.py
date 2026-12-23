"""Check the optional Flint bindings offline. Never contact a Worker or Google IAM."""
import argparse
import json
import sys
from pathlib import Path

sys.dont_write_bytecode = True
from check import HERE, MODES, REPLAY, check_probes, environment, named, render

# anaregdesign/flint#82
LANES = {
    "mail.auth": (4, 6, "1s", "15s"),
    "mail.notification": (2, 8, "2s", "60s"),
    "events": (2, 10, "5s", "5m"),
    "purge": (2, 12, "5s", "10m"),
}
ORIGIN = "https://worker-test-000000000000.asia-northeast1.run.app"
DOCUMENT = "spiffe://flint.local/document"
PUBLISHER = "spiffe://flint.local/publisher"


def check_profile(resources, namespace, fresh, mode="polling"):
    pod = resources["Deployment"]["ha"]["spec"]["template"]["spec"]
    assert pod["serviceAccountName"] == "carabiner-flint-push"
    server, = pod["containers"]
    check_probes(server, "CARABINER")
    env = environment(server)
    assert "FLASHLIGHT_TTL_COLLECTIONS" not in env
    assert json.loads(env["FLASHLIGHT_TLS_DOCUMENT_CLIENT_URIS"]) == [DOCUMENT]
    assert json.loads(env["FLASHLIGHT_NAMESPACES"]) == [namespace]
    assert env["WORKER_FLASHLIGHT_WORKLOADS"] == "ttl"
    assert env["WORKER_FLASHLIGHT_NAMESPACES"] == env["FLASHLIGHT_NAMESPACES"]
    for key in ("MODE", "SEEDS", "CA_FILE", "CERT_FILE", "KEY_FILE"):
        assert env["WORKER_FLASHLIGHT_HITCH_" + key] == env["FLASHLIGHT_HITCH_" + key]
    assert not [k for k in env if k.startswith("WORKER_FLASHLIGHT_TLS_")]
    assert env["FLASHLIGHT_TLS_CLIENT_CA_FILE"] == "/tls/server/flashlight-ca.pem"
    assert env["WHISTLE_TLS_CLIENT_CA_FILE"] == "/tls/server/whistle-ca.pem"
    assert ("Job" in resources) == fresh
    volume = named(pod["volumes"])["server"]["secret"]
    if mode == "disabled":
        assert not [k for k in env if k.startswith("SEARCHLIGHT_")]
        assert env["CARABINER_PRODUCTS"] == env["CARABINER_WORKERS"] == "whistle,flashlight"
        assert "searchlight" not in named(pod["volumes"])
        assert [i["key"] for i in volume["items"]] == ["cert.pem", "key.pem", "flashlight-ca.pem", "whistle-ca.pem"]
        assert ("ha-init-searchlight" in resources.get("Job", {})) is False
    else:
        assert "items" not in volume
        index, = json.loads(env["SEARCHLIGHT_INDEXES"])
        assert index["writers"] == ["spiffe://carabiner.local/search"]
        assert index.get("maintenance_events", False) is (mode == "events")
        assert env["CARABINER_WORKERS"] == "whistle,searchlight,flashlight"
        assert ("ha-init-searchlight" in resources.get("Job", {})) is fresh
        if fresh:
            searchlight = environment(named(resources["Job"]["ha-init-searchlight"]["spec"]["template"]["spec"]["containers"])["initialize"])
            assert searchlight["SEARCHLIGHT_INDEXES"] == env["SEARCHLIGHT_INDEXES"]
    if fresh:
        init = resources["Job"]["ha-init-flashlight"]["spec"]["template"]["spec"]
        settings = environment(named(init["containers"])["initialize"])
        assert settings["FLASHLIGHT_NAMESPACE"] == namespace
        assert json.loads(settings["FLASHLIGHT_TTL_COLLECTIONS"]) == ["flint"]
        assert json.loads(settings["FLASHLIGHT_INDEXES"]) == [
            {"collection": "flint", "name": name, "fields": [{"path": [key], "type": "int64"}]}
            for name, key in [("by_expiry", "expiry_ms"), ("by_audit_expiry", "audit_order")]]

    policy = resources["ConfigMap"]["ha-messaging"]["data"]["policy.json"]
    for workload in resources["StatefulSet"].values():
        store, = workload["spec"]["template"]["spec"]["containers"]
        check_probes(store, "HITCH_STORE")
        assert environment(store)["HITCH_STORE_MESSAGING"] == policy
    topics = json.loads(policy)
    replay = [t for t in topics if t["id"] == "searchlight-maintenance"]
    assert replay == ([{**REPLAY, "keyspace": "searchlight." + namespace}] if mode == "events" else [])
    topics = [t for t in topics if t not in replay]
    bindings = {t["id"]: t for t in topics}
    assert len(bindings) == len(topics) == 8
    routes, = json.loads(env["WHISTLE_NAMESPACES"])
    assert routes["name"] == namespace
    sources = named(routes["topics"])
    assert sources.keys() == {"flint." + lane for lane in LANES}
    for lane, (partitions, attempts, first, maximum) in LANES.items():
        name = "flint." + lane
        source = sources[name]
        group = name + ".worker"
        assert source["publish_client_uri"] == PUBLISHER
        assert "tick_on_assignment" not in source and "tick_interval" not in source
        sub, = source["subscriptions"]
        assert sub["max_continuations"] == 65535
        assert sub["name"] == group and sub["redrive_topic"] == name + ".redrive"
        assert sub["operators"] == [{"name": "operator", "client_uri": "spiffe://carabiner.local/operator"}]
        assert "pull_client_uri" not in sub and sub["max_in_flight"] == partitions
        assert sub["push"] == {"endpoint": f"{ORIGIN}/push/{lane}", "audience": ORIGIN, "timeout": "20s"}
        assert sub["retry"] == {"max_attempts": attempts, "initial_backoff": first,
                                "max_backoff": maximum, "multiplier": 2, "jitter": True}
        for topic in (bindings[name], bindings[sub["redrive_topic"]]):
            assert topic["keyspace"] == "whistle." + namespace and topic["partitions"] == partitions
            assert topic["publishers"] == ["whistle"] and topic["groups"] == {group: ["whistle"]}
            assert topic["retain_until_ack"] is True


def main():
    if not __debug__:
        raise RuntimeError("Run with Python assertions enabled")
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("chart", nargs="?", type=Path, default=HERE / "carabiner")
    chart = parser.parse_args().chart.resolve()
    profile = ["-f", HERE / "flint.yaml"]
    args = [*profile, "--set-string", "flint.workerOrigin=" + ORIGIN]
    fresh = render(chart, *args, "--set", "initialize=true")
    check_profile(fresh, "flint", True)
    server, = fresh["Deployment"]["ha"]["spec"]["template"]["spec"]["containers"]
    for key, wrong in (("WORKER_FLASHLIGHT_WORKLOADS", "projection"),
                       ("CARABINER_WORKERS", "whistle,searchlight")):
        setting = next(v for v in server["env"] if v["name"] == key)
        original = setting["value"]
        setting["value"] = wrong
        try:
            check_profile(fresh, "flint", True)
        except AssertionError:
            setting["value"] = original
        else:
            raise AssertionError(f"invalid Flint worker {key} escaped detection")
    check_profile(render(chart, *args, "--is-upgrade"), "flint", False)
    check_profile(render(chart, *args, "--set", "namespace=issuer"), "issuer", False)
    render(chart, *profile, rejection="workerOrigin")
    # Fresh install, upgrade and reuse for every mode. The shipped overlay selects events.
    for mode in MODES:
        select = ["-f", HERE / "events.yaml"] if mode == "events" else ["--set", "searchlight.mode=" + mode]
        check_profile(render(chart, *args, *select, "--set", "initialize=true"), "flint", True, mode)
        check_profile(render(chart, *args, *select, "--is-upgrade"), "flint", False, mode)
        check_profile(render(chart, *args, *select), "flint", False, mode)
    # Both profiles accept the same shipped overlay.
    assert "maintenance_events" in render(chart, "-f", HERE / "events.yaml", "--set", "initialize=true")["Job"]["ha-init-searchlight"]["spec"]["template"]["spec"]["containers"][0]["env"][-1]["value"]
    for setting, error in [
        ("flint.documentURI=" + PUBLISHER, "distinct Document"),
        ("flint.publisherURI=spiffe://carabiner.local/search", "distinct Document"),
        ("flint.documentURI=spiffe://carabiner.local/search", "distinct Document"),
        ("flint.publisherURI=spiffe://carabiner.local/operator", "distinct Document"),
        ("flint.serviceAccountName=default", "serviceAccountName"),
        ("flint.workerOrigin=http://worker.run.app", "workerOrigin"),
        ("flint.workerOrigin=" + ORIGIN + "/push", "workerOrigin"),
        ("flint.workerOrigin=" + ORIGIN + ".invalid", "workerOrigin"),
    ]:
        render(chart, *args, "--set-string", setting, rejection=error)
    print("Flint profile: 13 renders, 9 rejections and 2 worker mutations passed, 2 indexes, 4 Push routes and 3 Searchlight modes checked")


if __name__ == "__main__":
    main()
