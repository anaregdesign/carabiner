# Carabiner

Run Whistle, Searchlight and Flashlight on one HTTPS origin. The existing clients keep their service paths. One process opens each product through its public Go hosting API and talks to Hitch. The full configuration serves 29 RPCs. Select a subset if an application uses fewer products.

**Next design** · [Namespace hosting](docs/namespace.md) removes Environment and Application routing. Each product resolves its own `<product>.<namespace>` on fresh storage. The commands and settings below describe v0.1.0.

## Try the release

Use Go 1.26.11 and Docker with Linux containers. From a checkout, run the isolated example with three temporary Hitch Stores. It creates short-lived certificates and deletes the fixture on exit. The Node checks build pinned SDK sources with npm.

~~~sh
GOWORK=off bash integration/run.sh shared
~~~

For a deployment with preprovisioned storage and keys, see the [RPC settings](deploy/serve.env) and [maintenance settings](deploy/worker.env) for two Searchlight indexes. The files use Docker env-file syntax. The service account needs read access to its own mounted files as UID 65532. Never place secret contents in the env file.

~~~sh
docker run --rm --network backend -p 8443:8443 --env-file deploy/serve.env \
  -v "$PWD/serve-keys:/run/car:ro" ghcr.io/anaregdesign/carabiner:v0.1.0
docker run --rm --network backend --env-file deploy/worker.env \
  -v "$PWD/worker-keys:/run/car:ro" ghcr.io/anaregdesign/carabiner:v0.1.0
~~~

Provision each index with the Searchlight initialization command before starting replicas. In this example, first configure a one-partition Hitch Topic named `searchlight-maintenance` in **each** Keyspace with publisher and `searchlight-maintain` Group grants. Apply [the product's maintenance policy](https://github.com/anaregdesign/searchlight/blob/server/v0.7.0/docs/maintenance.md) and match its registration on every writer and worker. The cursor key is a shared 32-byte file across replicas of one application.

## Configure the role

| Setting | Value |
| --- | --- |
| `CARABINER_ENVIRONMENT`, `CARABINER_APPLICATIONS` | Required environment and comma-separated applications, such as `prod` and `shop,blog`. |
| `CARABINER_PRODUCTS` | Defaults to `whistle,searchlight,flashlight`. For Flint use `whistle,flashlight`. |
| `CARABINER_MODE` | `serve` runs RPCs. `worker` runs only selected jobs without a listener. The default `all` combines them. |
| `CARABINER_WORKERS` | Comma-separated subset of products. Required in worker mode, forbidden in serve mode. In all mode it defaults to Whistle when enabled. Include Whistle explicitly if selecting additional jobs alongside it. |
| `CARABINER_KEYSPACE_MODE` | Defaults to `scoped`. Set `existing` only for one application reusing existing storage names. |
| `CARABINER_LISTEN_ADDR` | Defaults to `:8443`. Use a numeric port from 1 through 65535. |
| `CARABINER_TLS_CERT_FILE`, `CARABINER_TLS_KEY_FILE` | Required PEM server chain and key when serving. |
| `CARABINER_TLS_PROBE_CA_FILE`, `CARABINER_TLS_PROBE_CLIENT_URIS` | Required probe trust bundle and JSON array of exact client URIs when serving. |
| `CARABINER_PROBE_TIMEOUT`, `CARABINER_SHUTDOWN_TIMEOUT` | Positive Go durations. Defaults are `2s` shared across readiness checks and `10s` for graceful shutdown. |

When using worker mode omit all listener and probe TLS settings. Do not set standalone product listener addresses or serving certificates. Product parsers validate their own remaining settings.

* [Whistle](https://github.com/anaregdesign/whistle/blob/server/v0.10.0/docs/configuration.md) requires Hitch Direct, a dedicated Keyspace, the complete messaging policy, caller trust roots and Topics. Use URI grants for publication. Push destinations keep their own credentials. Whistle owns subscription leases, due times, retries and recovery. One manifest can remain after failed startup.
* [Searchlight](https://github.com/anaregdesign/searchlight/blob/server/v0.7.0/docs/configuration.md) accepts multiple `SEARCHLIGHT_INDEXES`. Enable `maintenance_events` per index after provisioning Hitch PubSub. Maintenance reconciles on startup, after missed notifications and for time-dependent cleanup.
* [Flashlight](https://github.com/anaregdesign/flashlight/blob/server/v0.18.0/docs/configuration.md) serves `FLASHLIGHT_DATABASES`. All Document clients for one runtime have access to its registered databases. Keep separate applications in separate runtimes. One projection job consumes one `FLASHLIGHT_HITCH_KEYSPACE` with a unique `FLASHLIGHT_PROJECTION_CONSUMER` and either a static partition or a managed principal. Prefix every projection setting with `WORKER_` when combined with serving, including its Hitch settings. In worker mode use the product's normal names. Use independent managed assignments or distinct static partitions for additional workers.

## Applications and storage

Scope each Keyspace as `environment.application.product.resource`, for example `prod.shop.whistle.main`, `prod.shop.searchlight.articles` and `prod.shop.flashlight.main`. Each component starts with a lowercase ASCII letter and continues with lowercase letters, digits or hyphens. The full name has at most 64 bytes. Assign separate Hitch grants and credentials. Names alone convey no permission.

With a single application use ordinary product variables. With multiple applications supply complete settings for each application. For `shop,blog` use `APP_SHOP_SEARCHLIGHT_INDEXES`, `APP_BLOG_SEARCHLIGHT_INDEXES` and similarly prefixed settings for every product. Uppercase the application and change hyphens to underscores in the prefix. Include `APP_SHOP_CLIENT_URIS` and `APP_BLOG_CLIENT_URIS` as disjoint JSON arrays of client and scraper identities when serving. Combined projection keys begin with `APP_SHOP_WORKER_FLASHLIGHT_`. The verified client URI selects one application. That product independently verifies its CA and permissions. Neither request headers nor document IDs select an application. See [the isolation test](integration/apps_test.go).

## Operate replicas

Give an external load balancer, DNS resolver or service registry the replica addresses. A Kubernetes Service is one option. Use TCP with TLS passthrough and a certificate for the externally advertised hostname. Every replica must see the same grants, manifests, cursor keys and Hitch cluster. There is no process registry or connection affinity requirement. HTTP/2 connections and live streams stay on their chosen replica until reconnected.

Check `/livez` and `/readyz` using GET or HEAD over TLS 1.3 with a probe identity. A deployment can use an external probe client such as curl. Expect an empty 204 on success. Readiness becomes 503 on failure or drain. In serve mode it reflects storage availability. Monitor delivery and projection progress separately. In all mode any worker exit triggers drain. Scrape `/whistle/metrics`, `/searchlight/metrics` and `/flashlight/metrics` separately with the respective product grants.

~~~sh
curl --fail --silent --show-error --cacert server-ca.pem --cert probe.crt --key probe.key \
  https://api.example.org:8443/readyz
~~~

Remove a replica from discovery and send SIGTERM. Give the process more time than the shutdown timeout. The host bounds the header read to 5s, request read to 10s, unary response write to 35s and idle time to 60s. Flashlight resets its deadline for each stream write and flush. Watchers should reconnect from their last acknowledged position. Reconcile any uncertain mutation by product ID or version before retrying. A worker crash or expired shutdown budget exits nonzero.

## Upgrade and rollback

Pin a matching product release. Preserve the original Keyspaces, cursor keys, routing manifest and delivery groups. Use explicit existing mode for legacy names. Initialize only new empty storage. Take standalone listeners out of rotation, coordinate worker assignments, verify product reads and change progress, then point clients at the shared origin. For rollback restore the old listeners, grants, client origins and worker assignments against the same storage. Disable new maintenance flags before starting older binaries that cannot parse them.

[Issue 1](https://github.com/anaregdesign/carabiner/issues/1) · [Contract and glossary](docs/contract.md) · [Verification and limits](docs/verification.md)
