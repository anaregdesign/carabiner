"""Compare CAR-HA-01..04 with live Helm renders of the directory or a release archive."""
import argparse
import json
import re
import subprocess
from itertools import product
from pathlib import Path

import yaml

HERE = Path(__file__).resolve().parent
PRODUCTS = ("whistle", "searchlight", "flashlight")
HOSTS = [f"ha-store-{i}-0.ha-peer.check.svc.cluster.local" for i in (1, 2, 3)]
SEEDS = ",".join(f"{i}=https://{host}:8443" for i, host in enumerate(HOSTS, 1))
APP = "spiffe://carabiner.local/app"
MODES = ("polling", "events", "disabled")
REPLAY = {"keyspace": "searchlight.app", "id": "searchlight-maintenance", "partitions": 1,
          "publishers": ["searchlight"], "groups": {"searchlight-maintain": ["searchlight"]},
          "retention_bytes": 1048576, "retention_millis": 3600000}
PROBES = {"startup": "/livez", "liveness": "/livez", "readiness": "/readyz"}


def render(chart, *flags, rejection=None, release="ha"):
    cmd = ["helm", "template", release, chart, "--namespace", "check", *flags]
    result = subprocess.run(cmd, capture_output=True, text=True, timeout=30)
    if rejection:
        assert result.returncode == 1 and re.search(rejection, result.stderr, re.I), (
            flags, "expected rejection", rejection, result.stderr)
        return
    assert result.returncode == 0, (flags, result.stderr)
    assert "PRIVATE KEY" not in result.stdout
    for obsolete in ("CARABINER_TLS_PROBE_", "probe-ca.pem", "-probe-tls", "/tls/probe", "spiffe://carabiner.local/probe"):
        assert obsolete not in result.stdout, obsolete
    resources = {}
    for obj in yaml.safe_load_all(result.stdout):
        group = resources.setdefault(obj["kind"], {})
        name = obj["metadata"]["name"]
        assert name not in group, ("duplicate", obj["kind"], name)
        group[name] = obj
    for service in resources["Service"].values():
        port, = service["spec"]["ports"]
        assert port["port"] == 8443 and port["targetPort"] in ("https", "rpc")
    return resources


def named(items):
    result = {item["name"]: item for item in items}
    assert len(result) == len(items), "duplicate name"
    return result


def environment(container):
    return {k: v.get("value", v.get("valueFrom")) for k, v in named(container["env"]).items()}


def selectors(resources, kind, service, budget, component):
    labels = {"app.kubernetes.io/name": "carabiner", "app.kubernetes.io/instance": "ha",
              "app.kubernetes.io/component": component}
    assert resources["Service"][service]["spec"]["selector"] == labels
    pdb = resources["PodDisruptionBudget"][budget]["spec"]
    assert pdb["selector"] == {"matchLabels": labels}
    for workload in resources[kind].values():
        spec = workload["spec"]
        template = spec["template"]
        assert spec["selector"] == {"matchLabels": template["metadata"]["labels"]}
        assert labels.items() <= template["metadata"]["labels"].items()
        affinity = template["spec"]["affinity"]["podAntiAffinity"]
        # The selector must include every sibling in this release and tier.
        assert affinity["requiredDuringSchedulingIgnoredDuringExecution"] == [{
            "topologyKey": "kubernetes.io/hostname", "labelSelector": {"matchLabels": labels}}]
    return pdb


def pod(spec, permissions):
    template = spec["template"]["spec"]
    assert template["automountServiceAccountToken"] is False
    assert template["securityContext"]["runAsNonRoot"] is True
    volumes = named(template["volumes"])
    for volume in volumes.values():
        if volume["name"] == "bootstrap-api":
            assert "wait-for-initialization" in permissions
            assert any("serviceAccountToken" in source for source in volume["projected"]["sources"])
        else:
            assert set(volume) in ({"name", "secret"}, {"name", "configMap"})
    containers = named(template["containers"] + template.get("initContainers", []))
    assert containers.keys() == permissions.keys()
    for name, c in containers.items():
        assert re.fullmatch(r"[^@\s]+@sha256:[a-f0-9]{64}", c["image"]), c["image"]
        assert c["securityContext"]["allowPrivilegeEscalation"] is False
        assert "envFrom" not in c
        for var in c.get("env", []):
            if "secretKeyRef" in var.get("valueFrom", {}):
                assert name == "store" and var["name"] == "HITCH_CLUSTER_INCARNATION"
        mounted = {}
        for mount in c.get("volumeMounts", []):
            volume = volumes.get(mount["name"], {})
            if mount["name"] == "bootstrap-api":
                assert name == "wait-for-initialization" and mount["readOnly"]
            if "secret" in volume:
                assert mount["readOnly"] and volume["secret"]["defaultMode"] == 0o440
                mounted[mount["mountPath"]] = volume["secret"]["secretName"]
        assert mounted == permissions[name], (name, mounted)
    return containers


def direct(env, product):
    prefix = product.upper() + "_HITCH_"
    assert env[prefix + "MODE"] == "direct" and env[prefix + "SEEDS"] == SEEDS
    for key in ("ca", "cert", "key"):
        assert env[prefix + key.upper() + "_FILE"] == f"/tls/{product}/{key}.pem"


def products(mode):
    return tuple(p for p in PRODUCTS if mode != "disabled" or p != "searchlight")


def check(resources, replicas, jobs, quorum, remaining, mode="polling"):
    assert resources.keys() == ({"Service", "Deployment", "StatefulSet", "PodDisruptionBudget",
                                 "ConfigMap", "NetworkPolicy", "ServiceAccount"} | ({"Job", "Role", "RoleBinding"} if jobs else set()))
    assert resources["Deployment"].keys() == {"ha"}
    assert resources["StatefulSet"].keys() == {f"ha-store-{i}" for i in (1, 2, 3)}
    assert resources["Service"].keys() == {"ha", "ha-peer"}
    assert resources["PodDisruptionBudget"].keys() == {"ha", "ha-stores"}
    store_budget = selectors(resources, "StatefulSet", "ha-peer", "ha-stores", "store")
    api_budget = selectors(resources, "Deployment", "ha", "ha", "api")
    assert store_budget["minAvailable"] == quorum and api_budget["maxUnavailable"] == 1
    peer = resources["Service"]["ha-peer"]["spec"]
    assert peer["clusterIP"] == "None" and peer["publishNotReadyAddresses"] is True
    if jobs:
        rules, = resources["Role"]["ha-bootstrap"]["rules"]
        assert rules["verbs"] == ["get"] and rules["resources"] == ["jobs"]
        assert set(rules["resourceNames"]) == {f"ha-init-{p}" for p in products(mode) if p != "whistle"}
        assert resources["RoleBinding"]["ha-bootstrap"]["subjects"][0]["name"] == "ha-api"
    check_stores(resources, mode)
    env = check_api(resources, replicas, quorum, remaining, mode)
    check_jobs(resources.get("Job", {}), jobs, env, mode)


def check_probes(container, prefix):
    assert environment(container)[prefix + "_HEALTH_ADDR"] == ":8081"
    assert named(container["ports"])["health"]["containerPort"] == 8081
    for phase, path in PROBES.items():
        probe = container[phase + "Probe"]
        assert probe["httpGet"] == {"path": path, "port": "health", "scheme": "HTTP"}
        assert not {"exec", "tcpSocket", "grpc"}.intersection(probe)
        assert probe["timeoutSeconds"] > 2
        if phase == "readiness":
            assert probe["failureThreshold"] == 1


def check_stores(resources, mode="polling"):
    policy = resources["ConfigMap"]["ha-messaging"]["data"]["policy.json"]
    topics = json.loads(policy)
    replay = [t for t in topics if t["id"] == "searchlight-maintenance"]
    # Only events adds the replay Topic. Whistle Topics are the same in every mode.
    assert replay == ([REPLAY] if mode == "events" else []), replay
    topics = [t for t in topics if t not in replay]
    assert {t["id"] for t in topics} == {"jobs", "retry-pull"}
    for topic in topics:
        assert topic["keyspace"] == "whistle.app" and topic["retain_until_ack"]
        assert topic["publishers"] == ["whistle"] and topic["groups"] == {"pull": ["whistle"]}
    for i in (1, 2, 3):
        spec = resources["StatefulSet"][f"ha-store-{i}"]["spec"]
        assert spec["replicas"] == 1 and spec["serviceName"] == "ha-peer"
        assert spec["updateStrategy"]["type"] == "OnDelete"
        assert spec["persistentVolumeClaimRetentionPolicy"] == {"whenDeleted": "Retain", "whenScaled": "Retain"}
        claim, = spec["volumeClaimTemplates"]
        assert claim["metadata"]["name"] == "data" and claim["spec"]["accessModes"] == ["ReadWriteOnce"]
        store = pod(spec, {"store": {"/tls/store": f"ha-store-{i}-tls"}})["store"]
        assert named(store["volumeMounts"])["data"]["mountPath"] == "/var/lib/hitch"
        check_probes(store, "HITCH_STORE")
        env = environment(store)
        assert env["HITCH_STORE_DATA_DIR"] == "/var/lib/hitch"
        assert env["HITCH_CLUSTER_INCARNATION"] == {"secretKeyRef": {"name": "ha-cluster", "key": "incarnation"}}
        assert env["HITCH_STORE_ID"] == str(i) and env["HITCH_STORE_SEEDS"] == SEEDS
        assert env["HITCH_STORE_MESSAGING"] == policy
        assert set(env["HITCH_STORE_KEYSPACE_GRANTS"].split(",")) == {
            f"coordinator/{p}={p}.app" for p in products(mode)}
        for key in ("ca", "cert", "key"):
            assert env[f"HITCH_TLS_{key.upper()}_FILE"] == f"/tls/store/{key}.pem"


def check_api(resources, replicas, quorum, remaining, mode="polling"):
    api = resources["Deployment"]["ha"]["spec"]
    # Hard hostname separation above bounds each tier's loss by one, even at int32 max.
    assert len(resources["StatefulSet"]) - 1 >= quorum
    assert type(api["replicas"]) is int and api["replicas"] == replicas
    assert api["replicas"] - 1 == remaining >= 1
    assert api["strategy"]["rollingUpdate"]["maxUnavailable"] == 0
    permissions = {
        "carabiner": {f"/tls/{p}": f"ha-{p}-tls" for p in (*products(mode), "server")}}
    if "Job" in resources:
        permissions["wait-for-initialization"] = {}
    else:
        permissions["wait-for-stores"] = {"/tls/coordinator": "ha-flashlight-tls"}
    assert api["template"]["spec"]["serviceAccountName"] == "ha-api"
    assert resources["ServiceAccount"]["ha-api"]["automountServiceAccountToken"] is False
    containers = pod(api, permissions)
    assert named(api["template"]["spec"]["volumes"])["messaging"]["configMap"]["name"] == "ha-messaging"
    server = containers["carabiner"]
    check_probes(server, "CARABINER")
    assert named(server["volumeMounts"])["messaging"]["mountPath"] == "/etc/whistle"
    env = environment(server)
    assert env["WHISTLE_HITCH_POLICY_FILE"] == "/etc/whistle/policy.json"
    consumers = ["WHISTLE_CONSUMER_ID"] + (["SEARCHLIGHT_MAINTENANCE_CONSUMER"] if mode != "disabled" else [])
    for consumer in consumers:
        assert env[consumer] == {"fieldRef": {"fieldPath": "metadata.uid"}}
    assert env["CARABINER_MODE"] == "all" and env["CARABINER_PRODUCTS"].split(",") == list(products(mode))
    assert env["CARABINER_WORKERS"] == ("whistle" if mode == "disabled" else "whistle,searchlight")
    assert env["CARABINER_TLS_CERT_FILE"] == "/tls/server/cert.pem"
    assert env["CARABINER_TLS_KEY_FILE"] == "/tls/server/key.pem"
    for p in products(mode):
        direct(env, p)
        assert env[p.upper() + "_TLS_CLIENT_CA_FILE"] == "/tls/server/client-ca.pem"
    server_volume = named(api["template"]["spec"]["volumes"])["server"]["secret"]
    if mode == "disabled":
        # No Searchlight setting, credential, cursor key or Topic remains. The shared roots stay.
        assert not [k for k in env if k.startswith("SEARCHLIGHT_")]
        assert "searchlight" not in named(api["template"]["spec"]["volumes"])
        assert all("searchlight" not in m["mountPath"] for m in server["volumeMounts"])
        assert [i["key"] for i in server_volume["items"]] == ["cert.pem", "key.pem", "client-ca.pem"]
    else:
        assert "items" not in server_volume
        assert env["SEARCHLIGHT_CURSOR_KEY_FILE"] == "/tls/server/cursor"
    assert json.loads(env["FLASHLIGHT_TLS_DOCUMENT_CLIENT_URIS"]) == [APP]
    assert json.loads(env["FLASHLIGHT_NAMESPACES"]) == ["app"]
    assert "FLASHLIGHT_TTL_COLLECTIONS" not in env
    if mode != "disabled":
        index, = json.loads(env["SEARCHLIGHT_INDEXES"])
        assert index["name"] == "articles" and index["fields"] == ["body"]
        assert index["namespace"] == "app" and index["writers"] == [APP] and not index.get("readers")
        assert index.get("maintenance_events", False) is (mode == "events")
    namespace, = json.loads(env["WHISTLE_NAMESPACES"])
    topic, = namespace["topics"]
    sub, = topic["subscriptions"]
    assert "max_continuations" not in sub
    assert topic["name"] == "jobs" and sub["name"] == "pull" and sub["redrive_topic"] == "retry-pull"
    assert namespace["name"] == "app" and topic["publish_client_uri"] == sub["pull_client_uri"] == APP
    assert sub["operators"] == [{"name": "operator", "client_uri": "spiffe://carabiner.local/operator"}]
    return env


def check_jobs(initializers, jobs, env, mode="polling"):
    assert initializers.keys() == ({f"ha-init-{p}" for p in products(mode) if p != "whistle"} if jobs else set())
    for name, job in initializers.items():
        p = name.removeprefix("ha-init-")
        spec = job["spec"]
        assert spec["backoffLimit"] == 0 and 0 < spec["activeDeadlineSeconds"] <= 600
        assert spec["template"]["spec"]["restartPolicy"] == "Never"
        units = pod(spec, {"initialize": {f"/tls/{p}": f"ha-{p}-tls"}, "wait-for-stores": {"/tls/coordinator": f"ha-{p}-tls"}})
        assert "LookupShard" in units["wait-for-stores"]["args"][0]
        assert units["wait-for-stores"]["args"][-3:] == HOSTS
        assert units["initialize"]["command"] == [f"/usr/local/bin/{p}-init"]
        settings = environment(units["initialize"])
        direct(settings, p)
        if p == "searchlight":
            assert settings["SEARCHLIGHT_INDEXES"] == env["SEARCHLIGHT_INDEXES"]
        else:
            assert settings["FLASHLIGHT_NAMESPACE"] == "app"
            assert "FLASHLIGHT_TTL_COLLECTIONS" not in settings


def rendered_modes(resources, mode):
    """Facts read back from the rendered release, compared with the Lean mode rows."""
    env = environment(resources["Deployment"]["ha"]["spec"]["template"]["spec"]["containers"][0])
    store, = resources["StatefulSet"]["ha-store-1"]["spec"]["template"]["spec"]["containers"]
    store_env = environment(store)
    indexes = json.loads(env["SEARCHLIGHT_INDEXES"]) if "SEARCHLIGHT_INDEXES" in env else []
    notifying = [i for i in indexes if i.get("maintenance_events")]
    topics = json.loads(store_env["HITCH_STORE_MESSAGING"])
    return {
        "selected": int(any(k.startswith("SEARCHLIGHT_") for k in env)),
        "notifies": int(bool(notifying)),
        "receivers": 1 + int(bool(notifying)),
        "grants": len(store_env["HITCH_STORE_KEYSPACE_GRANTS"].split(",")),
        "replay": sum(t["id"] == "searchlight-maintenance" for t in topics),
        "initializers": len(resources.get("Job", {})),
    }


def check_modes(chart, rows):
    """CAR-WORK-04: every mode against Lean for fresh install, upgrade and reuse."""
    assert len(rows) == 12 and {r[0] for r in rows} == set(MODES)
    for name, init, upgrade, accepted, selected, notifies, receivers, grants, replay, jobs in rows:
        flags = ["--set", f"searchlight.mode={name},initialize={'true' if init == '1' else 'false'}"]
        if upgrade == "1":
            flags.append("--is-upgrade")
        if accepted == "0":
            render(chart, *flags, rejection="initialize=true is for fresh installs only")
            continue
        resources = render(chart, *flags)
        check(resources, 2, int(jobs) > 0, 2, 1, name)
        facts = rendered_modes(resources, name)
        assert facts == dict(selected=int(selected), notifies=int(notifies), receivers=int(receivers),
                             grants=int(grants), replay=int(replay), initializers=int(jobs)), (name, facts)
    # The compatibility default and an explicit polling selection render the same release.
    assert render(chart) == render(chart, "--set", "searchlight.mode=polling")


def check_profiles(chart, rows):
    assert len(rows) == 6 and {(r[0], r[1]) for r in rows} == set(product(MODES, ("0", "1")))
    for mode, flint, workers in rows:
        flags = ["--set", f"searchlight.mode={mode}"]
        if flint == "1":
            flags += ["-f", HERE / "flint.yaml", "--set-string",
                      "flint.workerOrigin=https://worker-test-000000000000.asia-northeast1.run.app"]
        resources = render(chart, *flags)
        env = environment(resources["Deployment"]["ha"]["spec"]["template"]["spec"]["containers"][0])
        assert env["CARABINER_WORKERS"] == workers, (mode, flint, env)
        assert ("WORKER_FLASHLIGHT_WORKLOADS" in env) is (flint == "1")
        if flint == "1":
            assert env["WORKER_FLASHLIGHT_WORKLOADS"] == "ttl"


def main():
    if not __debug__:
        raise RuntimeError("Run with Python assertions enabled")
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("chart", nargs="?", type=Path, default=HERE / "carabiner")
    chart = parser.parse_args().chart.resolve()
    values = subprocess.check_output(["helm", "show", "values", chart], text=True, timeout=30)
    assert "PRIVATE KEY" not in values
    output = subprocess.check_output(
        ["lake", "env", "lean", "-DwarningAsError=true", "--run", "ChartTrace.lean"],
        cwd=HERE.parents[1] / "formal", text=True, timeout=90)
    paths, *cases = output.splitlines()
    assert paths.split() == list(PROBES.values()), "probe paths differ from Lean"
    modes = [line.split()[1:] for line in cases if line.startswith("mode ")]
    profiles = [line.split()[1:] for line in cases if line.startswith("profile ")]
    rows = [tuple(map(int, line.split())) for line in cases if not line.startswith(("mode ", "profile "))]
    assert all(bit in (0, 1) for row in rows for bit in row[3:5])
    assert [row[:3] for row in rows] == list(product((0, 1, 2, 3, 2147483647, 2147483648), (0, 1), (0, 1)))
    for n, init, upgrade, accepted, jobs, quorum, remaining in rows:
        flags = ["--set", f"carabiner.replicas={n},initialize={str(bool(init)).lower()}"]
        if upgrade:
            flags.append("--is-upgrade")
        if not accepted:
            assert not jobs
            reason = "initialize=true is for fresh installs only"
            if n < 2:
                reason = r"replicas.*(minimum|greater than or equal to)"
            elif n > 2147483647:
                reason = r"replicas.*(maximum|less than or equal to)"
            render(chart, *flags, rejection=reason)
        else:
            check(render(chart, *flags), n, jobs, quorum, remaining)

    check_modes(chart, modes)
    check_profiles(chart, profiles)
    for setting, reason in [
        ("searchlight.mode=bad", "mode.*one of"), ("searchlight.mode=Events", "mode.*one of"),
        ("searchlight.mode=", "mode.*one of"), ("searchlight.mode=true", "mode.*one of"),
        ("carabiner.replicas=2.5", "replicas.*integer"), ("namespace=bad.name", "namespace.*pattern"),
        ("carabiner.image=mutable:latest", "image.*pattern"), ("probeURI=" + APP, "additional propert"),
        ("probe.image=obsolete", "additional propert"),
        ("operatorURI=" + APP, "distinct client"), ("store.replicas=1", "additional propert")]:
        render(chart, "--set", setting, rejection=reason)
    for kind in ("Deployment", "Service", "PodDisruptionBudget"):
        assert "yes" in render(chart, release="yes")[kind]
    flag = "gkeInternal.sourceRanges[0]="
    render(chart, "--set", flag + "0.0.0.0/0", rejection="pattern")
    render(chart, "--kube-version", "1.36.0", "--set", flag + "10.24.0.0/26", rejection="requires a GKE")
    internal = render(chart, "--kube-version", "1.36.6-gke.1146000", "--set", flag + "10.24.0.0/26")
    private = internal["Service"]["ha-internal"]["spec"]
    anno = internal["Service"]["ha-internal"]["metadata"]["annotations"]
    assert anno["networking.gke.io/load-balancer-type"] == "Internal"
    assert private["type"] == "LoadBalancer"
    zones = render(chart, "--set", "store.requireThreeZones=true")
    for workload in zones["StatefulSet"].values():
        rule, = workload["spec"]["template"]["spec"]["topologySpreadConstraints"]
        assert rule["minDomains"] == 3 and rule["whenUnsatisfiable"] == "DoNotSchedule"
    assert private["loadBalancerSourceRanges"] == ["10.24.0.0/26"]
    assert private["selector"] == internal["Service"]["ha"]["spec"]["selector"]
    default = render(chart)
    check(default, 2, False, 2, 1)
    server, = default["Deployment"]["ha"]["spec"]["template"]["spec"]["containers"]
    server["livenessProbe"]["httpGet"]["path"] = "/readyz"
    try:
        check(default, 2, False, 2, 1)
    except AssertionError:
        server["livenessProbe"]["httpGet"]["path"] = "/livez"
    else:
        raise AssertionError("dependency-sensitive liveness escaped detection")
    # Reproduce the co-location counterexample by narrowing the selector to one voter.
    spec = default["StatefulSet"]["ha-store-1"]["spec"]["template"]["spec"]
    rules = spec["affinity"]["podAntiAffinity"]["requiredDuringSchedulingIgnoredDuringExecution"]
    rules[0]["labelSelector"]["matchLabels"]["hitch-store-id"] = "1"
    try:
        check(default, 2, False, 2, 1)
    except AssertionError:
        pass
    else:
        raise AssertionError("per-voter anti-affinity escaped detection")
    # Mode mutations: a registration without the flag, and a surviving cursor key, must fail.
    events = render(chart, "--set", "searchlight.mode=events")
    check(events, 2, False, 2, 1, "events")
    server, = events["Deployment"]["ha"]["spec"]["template"]["spec"]["containers"]
    index = next(v for v in server["env"] if v["name"] == "SEARCHLIGHT_INDEXES")
    index["value"] = index["value"].replace('"maintenance_events":true,', "")
    try:
        check(events, 2, False, 2, 1, "events")
    except AssertionError:
        pass
    else:
        raise AssertionError("events registration without maintenance_events escaped detection")
    disabled = render(chart, "--set", "searchlight.mode=disabled")
    check(disabled, 2, False, 2, 1, "disabled")
    volume = named(disabled["Deployment"]["ha"]["spec"]["template"]["spec"]["volumes"])["server"]["secret"]
    volume["items"].append({"key": "cursor", "path": "cursor"})
    try:
        check(disabled, 2, False, 2, 1, "disabled")
    except AssertionError:
        pass
    else:
        raise AssertionError("disabled mode with a cursor key mount escaped detection")
    print(f"CAR-HA-01..04: {len(rows)} Lean/Helm cases, {len(modes)} Searchlight mode cases, {len(profiles)} worker profiles, defaults, private Service, 13 rejections and 4 mutations passed")


if __name__ == "__main__":
    main()
