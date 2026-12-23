# Carabiner

Run Whistle, Searchlight and Flashlight on one HTTPS origin. Matching clients share a single origin and keep their product service paths. One process opens each product through its public Go hosting API and talks to Hitch. The full configuration serves 29 RPCs. Select a subset if an application uses fewer products.

[Namespace hosting](docs/namespace.md) uses one Keyspace per product and logical Namespace. Start on fresh storage with matching SDKs. The calling service chooses and authorizes the Namespace for each operation.

## Install the HA Helm chart

[Chart 0.4.0](deploy/helm/carabiner/README.md) runs two Carabiner replicas and three persistent Hitch Stores. Prepare the mTLS Secrets and select the [application or Flint profile](deploy/helm/README.md) before installing on fresh storage.

~~~sh
helm repo add carabiner https://anaregdesign.github.io/carabiner/charts
helm repo update carabiner
helm show values carabiner/carabiner --version 0.4.0
~~~

## Try the release

Use Go 1.26.11 and Docker with Linux containers. From a checkout, run the isolated example with three temporary Hitch Stores. It creates short-lived certificates and deletes the fixture on exit. The Node checks build pinned SDK sources with npm.

~~~sh
GOWORK=off bash integration/run.sh shared
~~~

For a deployment with preprovisioned storage and keys, see the [RPC settings](deploy/serve.env) and [maintenance settings](deploy/worker.env) for two Searchlight indexes. The files use Docker env-file syntax. The service account needs read access to its own mounted files as UID 65532. Never place secret contents in the env file.

~~~sh
docker run --rm --network backend -p 127.0.0.1:8443:8443 -p 127.0.0.1:8081:8081 --env-file deploy/serve.env \
  -v "$PWD/serve-keys:/run/car:ro" ghcr.io/anaregdesign/carabiner:v0.8.0
docker run --rm --network backend -p 127.0.0.1:8082:8081 --env-file deploy/worker.env \
  -v "$PWD/worker-keys:/run/car:ro" ghcr.io/anaregdesign/carabiner:v0.8.0
~~~

Provision each index with the Searchlight initialization command before starting replicas. In this example, first configure a one-partition Hitch Topic named `searchlight-maintenance` in `searchlight.flint` for both indexes with publisher and `searchlight-maintain` Group grants. Apply [the product's maintenance policy](https://github.com/anaregdesign/searchlight/blob/server/v0.10.1/docs/maintenance.md) and match its registration on every writer and worker. The cursor key is a shared 32-byte file across serving replicas.

## Configure the role

| Setting | Value |
| --- | --- |
| `CARABINER_PRODUCTS` | Defaults to `whistle,searchlight,flashlight`. For Flint use `whistle,flashlight`. |
| `CARABINER_MODE` | `serve` runs RPCs. `worker` runs selected jobs without an RPC listener. The default `all` combines them. |
| `CARABINER_WORKERS` | Comma-separated subset of products. Required in worker mode, forbidden in serve mode. In all mode it defaults to Whistle when enabled. Include Whistle explicitly if selecting additional jobs alongside it. |
| `CARABINER_LISTEN_ADDR` | Defaults to `:8443`. Use a numeric port from 1 through 65535. |
| `CARABINER_TLS_CERT_FILE`, `CARABINER_TLS_KEY_FILE` | Required PEM server chain and key when serving. |
| `CARABINER_HEALTH_ADDR` | Optional private HTTP address for every role. Omit to disable. Use a separate port, e.g. `:8081` inside a Pod or `127.0.0.1:8081` on a host. |
| `CARABINER_STARTUP_TIMEOUT` | Positive Go duration, default `60s`. One deadline covers configuration, product startup, registration and listener binding. |
| `CARABINER_POOL_RECEIVERS` | Process-wide Receiver limit for background work, default `2`. Set `0` to disable Receivers. |
| `CARABINER_PROBE_TIMEOUT`, `CARABINER_SHUTDOWN_TIMEOUT` | Positive Go durations. Defaults are `2s` shared across readiness checks and `10s` for graceful shutdown. |

The host creates one [Camp worker pool](https://github.com/anaregdesign/camp/tree/v0.4.0/workerpool) when background work is enabled. Each product registers tasks on that pool. Set positive integer limits per process. Defaults are `CARABINER_POOL_WORKERS=8`, `CARABINER_POOL_STREAMS=4`, `CARABINER_POOL_CONTROLS=4`, `CARABINER_POOL_QUEUE=1024`, `CARABINER_POOL_REGISTRATIONS=65536` and `CARABINER_POOL_BYTES=268435456`. The byte limit accounts for declared task costs. Provision memory for clients and RPCs separately.

For [combined hosting](docs/scale.md), reserve one Receiver each for Whistle delivery, notification-enabled Searchlight maintenance and managed Flashlight projection. The default fits the first two plus static Flashlight projection. Set `CARABINER_POOL_RECEIVERS=3` to run all three managed workloads. Serving alone creates no pool. Waiting Receivers consume their own slots and declared bytes. The sum of those bytes and the largest ordinary task must fit `CARABINER_POOL_BYTES` before admission. Increasing Namespace count changes membership, registration and memory needs while the number of Receivers stays fixed.

Whistle reserves 8 MiB, including a 4 MiB body window for at most eight outstanding events. The Hitch SDK groups assigned [SubscribeMany](https://github.com/anaregdesign/hitch/blob/v0.24.0/docs/design/subscribe-many.md) members by destination. Frame credits can circulate among more than eight Stores. The independent physical stream, metadata and registration limits still apply. See the [Whistle receiver contract](https://github.com/anaregdesign/whistle/blob/server/v0.17.0/docs/receiver.md) and [verification](docs/verification.md).

When using worker mode omit `CARABINER_LISTEN_ADDR` and the Carabiner serving certificate and key. Do not set standalone product listener addresses or serving certificates. Product parsers validate their own remaining settings.

* [Whistle](https://github.com/anaregdesign/whistle/blob/server/v0.17.0/docs/configuration.md) requires Hitch Direct, either `WHISTLE_NAMESPACES` or `WHISTLE_NAMESPACES_FILE` with explicit names, the complete messaging policy, caller trust roots and Topics. Use URI grants for publication. Push destinations keep their own credentials. Whistle owns subscription leases, due times, retries and recovery. One manifest can remain after failed startup. Set `max_continuations` on a Push subscription during fresh Keyspace initialization to allow durable checkpoints.
* [Searchlight](https://github.com/anaregdesign/searchlight/blob/server/v0.10.2/docs/configuration.md) accepts multiple entries in `SEARCHLIGHT_INDEXES` with an explicit `namespace` and local `name`. Enable `maintenance_events` per index after provisioning Hitch PubSub. Maintenance reconciles on startup, after missed notifications and for time-dependent cleanup.
* [Flashlight](https://github.com/anaregdesign/flashlight/blob/server/v0.23.0/docs/configuration.md) serves `FLASHLIGHT_NAMESPACES`, a JSON array of initialized names. Selecting Flashlight workers defaults `FLASHLIGHT_WORKLOADS` to `projection`; choose `ttl` for manifest-enrolled TTL cleanup without a feed, or `ttl,projection` for both. Projection requires an asynchronous feed, a unique `FLASHLIGHT_PROJECTION_CONSUMER` per replica and either a static partition or a managed principal. In `all`, prefix worker settings with `WORKER_`, including `WORKER_FLASHLIGHT_WORKLOADS`, `WORKER_FLASHLIGHT_NAMESPACES` and `WORKER_FLASHLIGHT_HITCH_*`. In `worker`, use normal product names. Unselected workers and `serve` perform no autonomous cleanup. Set `FLASHLIGHT_TTL_COLLECTIONS` only on `flashlight-init` when initializing fresh storage; existing manifests determine enrolled Collections.

An Apply-latency publisher requires both serving and selected Flashlight workers in the same process. Configure `FLASHLIGHT_APPLY_LATENCY_OUTPUT_FILE` on the serving runtime; duplicating it under `WORKER_` is unnecessary and a conflicting value is rejected. A split projection worker can instead consume an externally maintained sample using `FLASHLIGHT_PROJECTION_APPLY_LATENCY_FILE` and `FLASHLIGHT_PROJECTION_APPLY_BUDGET`. Initial file validation is synchronous startup work; later demand-driven reads and publishing run on the shared pool.

Upgrade the image and worker settings together. An old `serve` replica may have reclaimed TTL Documents; the new role does not. Before removing its last collector, start a selected `ttl` worker against the same initialized Namespaces. Preserve disk identity, bootstrap policy and Searchlight mode. Never rerun initialization on retained storage. For rollback, restore the previous image and its matching worker settings together, not a Helm revision that enables initialization Jobs. Static projection can retain its prior assignment until the inspected lease deadline after disconnect; do not assume Close releases it.

## Namespaces and storage

Each product resolves `<product>.<namespace>`, for example `whistle.flint`, `searchlight.flint` and `flashlight.flint`. Start a Namespace with a lowercase ASCII letter and continue with lowercase letters, digits or hyphens. The complete Keyspace has at most 64 bytes. Every index in one Searchlight Namespace shares that Keyspace. Names are explicit on requests. The same verified client can access multiple Namespaces with the required service grants. Enforce user authorization before calling Carabiner and provide exact storage grants to the product runtimes. See [the isolation test](integration/namespaces_test.go).

## Operate replicas

Give an external load balancer, DNS resolver or service registry the replica addresses. A Kubernetes Service is one option. Use TCP with TLS passthrough and a certificate for the externally advertised hostname. Every replica must see the same grants, manifests, cursor keys and Hitch cluster. There is no process registry or connection affinity requirement. HTTP/2 connections and live streams stay on their chosen replica until reconnected.

Enable the private HTTP listener with `CARABINER_HEALTH_ADDR`. Use GET or HEAD without credentials. The Docker examples above bind health to loopback only. Keep the health port off public networks, Services and Ingress.

~~~sh
curl -i http://127.0.0.1:8081/livez
curl -i http://127.0.0.1:8081/readyz
curl -i http://127.0.0.1:8082/readyz  # worker
~~~

* `/livez` returns 204 while the host can answer, including startup and drain. It never contacts storage.
* `/readyz` returns 204 when the role can accept work. Expect 503 during startup, drain, a failed check or timeout. Requests share one evaluation, with a two-second default deadline across products. Both success and failure are reused for less than one second. Local admission and the worker pool are checked on each request.
* Serving checks each enabled product. Whistle uses storage readiness in `serve` and includes delivery when running workers. The host supervises Searchlight maintenance and Flashlight projection through the shared pool. Monitor backlog and actual progress separately. Every probe response has an empty body and disables caching.

When upgrading to v0.7.0, remove `CARABINER_TLS_PROBE_CA_FILE` and `CARABINER_TLS_PROBE_CLIENT_URIS` from the new replicas. Startup rejects these obsolete settings. Switch monitoring from the mTLS origin to the private HTTP listener per replica. Keep valid probe credentials until the last old replica drains and the rollback window closes. If they have been removed, restore them before rolling back. See the [chart migration procedure](deploy/helm/carabiner/README.md#private-probes-and-migration). RPCs and scrapes stay on TLS 1.3 with mandatory client certificates. Scrape `/whistle/metrics`, `/searchlight/metrics` and `/flashlight/metrics` with the respective product grants.

For scheduled maintenance, keep a replacement Worker available and use Hitch v0.24.0 with the matching Whistle policy. No discovery service is embedded. A separate `serve` replica can keep serving requests throughout a Worker rollout.

Remove a replica from discovery and send SIGTERM. Give the process more time than the shutdown timeout. The host bounds the header read to 5s, request read to 10s, unary response write to 35s and idle time to 60s. Flashlight resets its deadline for each stream write and flush. Watchers should reconnect from their last acknowledged position. Reconcile any uncertain mutation by product ID or version before retrying. A worker crash or expired shutdown budget exits nonzero.

The host stops admission through Camp, lets active work finish and calls `ReleaseAssignments` on participating Whistle and Searchlight runtimes concurrently after all users have joined and before closing clients. Each call receives the same remaining deadline. Measure handoff at your scope count and increase `CARABINER_SHUTDOWN_TIMEOUT` if needed. With the default 10s budget the host asks any remaining workers to cancel after 9s. A handoff error also fails shutdown. If a process disappears, Hitch can retain its assignment until lease expiry. Keep delivery handlers idempotent. The [handoff rules](docs/contract.md#car-11) cover normal shutdown, failures and timeouts.

## Replace a replica

Provision each destination once. To alternate between standalone servers and a shared origin, pin matching product versions, share Hitch storage and cursor keys, and coordinate worker assignments. Drain the outgoing process, connect the clients to the new endpoint and verify reads and delivery progress. Reuse the initialized state on restart.

[Issue 3](https://github.com/anaregdesign/carabiner/issues/3) · [Contract and glossary](docs/contract.md) · [Verification and limits](docs/verification.md)
