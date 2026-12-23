# Carabiner HA

Three Hitch Store voters keep their own disks. Two Carabiner replicas serve
Whistle, Searchlight and Flashlight over one mTLS endpoint. Each runs the
Whistle delivery and Searchlight maintenance workers. The Flint profile
also explicitly selects Flashlight TTL work on the same pool, using the
existing Flashlight coordinator credentials. Flashlight has no asynchronous
indexes in these profiles. No Gateway is needed.

This chart targets Kubernetes 1.31 or later. Use Helm 4.2.3, working Pod DNS,
a dynamic ReadWriteOnce StorageClass, and at least three schedulable nodes.
Each tier requires distinct hostnames. The default prefers zone diversity.
Set `store.requireThreeZones=true` on a regional cluster with three available
zones and a topology-aware StorageClass with WaitForFirstConsumer. Each of
the first three Stores must then land in a different zone. Keep room for
one extra API Pod during rolling updates. Three kind workers on one host
exercise scheduling, with no physical failure isolation.

## Install

Use a dedicated Kubernetes namespace. Create the Secrets below before install.
The [operator guide](https://github.com/anaregdesign/carabiner/blob/main/deploy/helm/README.md)
covers a disposable test, Google CA Service and the separate Flint profile.

```sh
helm repo add carabiner https://anaregdesign.github.io/carabiner/charts
helm repo update carabiner
helm show values carabiner/carabiner --version 0.4.0
# Empty storage only. The example assumes the release name car and namespace backend.
helm install car carabiner/carabiner --version 0.4.0 -n backend \
  --set initialize=true --wait --wait-for-jobs --timeout 15m
kubectl -n backend get jobs,pods,pdb,pvc
kubectl -n backend rollout status deployment/car
# Retire the one-time initialization Jobs and their read permissions.
helm upgrade car carabiner/carabiner --version 0.4.0 -n backend \
  --set initialize=false --wait --timeout 15m
```

Use the same values files and deployment settings on both commands. Change
only `initialize`. The release name starts with a lowercase letter, uses
lowercase letters, digits and hyphens, and has at most 40 characters.
Connect to `https://car.backend.svc.cluster.local:8443` over TLS 1.3.
The default ClusterIP accepts the configured identities. NetworkPolicy
restricts Store ingress to this release on clusters with policy enforcement.

## Identity and persistent state

For release R, Kubernetes namespace N and cluster domain D, pre-create
the following Secrets. Every TLS Secret includes `cert.pem` (leaf first,
then intermediates) and matching `key.pem`. A CA file contains public trust
anchors. Keep issuer private keys outside Kubernetes. Reuse the same trusted
identities when adding replicas. Restrict Secret access, Pod creation and
exec within this namespace.

| Secret | Additional files | Leaf requirements |
| --- | --- | --- |
| R-store-I-tls for I = 1, 2, 3 | ca.pem | clientAuth and serverAuth, one URI `hitch://store/I`, DNS `R-store-I-0.R-peer.N.svc.D` |
| R-whistle-tls, R-searchlight-tls, R-flashlight-tls | ca.pem | clientAuth, one `hitch://coordinator/PRODUCT` URI using the lowercase product name |
| R-server-tls | client-ca.pem, cursor | serverAuth, DNS `R.N.svc.D` plus any private DNS name that clients use |
| R-cluster | incarnation | No TLS files. Exactly 32 nonzero hexadecimal digits as a whole, no newline. |

Generate `incarnation` once with `openssl rand -hex 16 | tr -d '\n'` and
`cursor` once with `openssl rand 32` (32 binary bytes). Store both securely.
The six Store and coordinator Secrets use Hitch trust anchors. For the
Flint profile include `flashlight-ca.pem` and `whistle-ca.pem` in R-server-tls
as well. Use separate client trust domains for those products. The two
API Pods reference the same set of Secrets. The caller's client key stays
with the caller.

## Private probes and migration

Kubelet sends HTTP GET directly to port 8081 on every Carabiner and Store
Pod. No credentials or sidecar are needed. Startup and liveness use
`/livez`. Readiness uses `/readyz`. Successful probes return 204 with an
empty body. Expect 503 for readiness during startup, drain or a failed
check. A storage outage can remove API Pods from service without forcing
a liveness restart. Services expose only port 8443. Keep the health port
off external routes and restrict Pod access to trusted networks.

When upgrading from chart 0.2.0, start with this chart's defaults. Reapply
your deployment settings with `initialize=false`. Remove `probeURI` and
`probe` overrides from the new values file. Use `bootstrap.image` for a
custom digest-pinned curl image. Only initContainers need it. Update the
chart and images together. Preserve all product trust bundles, grants,
cluster incarnation, cursor key and disks. Follow the serial Store
replacement procedure below.

Keep `R-probe-tls` and the `probe-ca.pem` entry in `R-server-tls` until
all 0.2.0 API Pods have drained **and** the rollback window has closed.
Helm does not manage these Secrets. If you have removed either, restore
both before rolling back to 0.2.0. Verify that the probe certificate is
valid, matches the old `probeURI` and is trusted by `probe-ca.pem`. The
sidecar also needs a valid server CA in `R-probe-tls/ca.pem`. Roll back
only to a compatible revision with `initialize=false`. When you retire the
probe credentials, preserve every other file in `R-server-tls`.

## Defaults and sizing

| Setting | Default | Meaning |
| --- | --- | --- |
| carabiner.replicas | 2 | Minimum 2. The schema upper bound is the Kubernetes int32 limit. Actual capacity depends on placement and quotas. |
| namespace | app | Product Namespace. Keep it stable across upgrades. |
| clusterDomain | cluster.local | DNS suffix used by the server certificate and seed origins. |
| clientURI | spiffe://carabiner.local/app | Document calls, articles index access and jobs publish/pull in the default profile. Use the separate Flint configuration for Flint. |
| operatorURI | spiffe://carabiner.local/operator | Separate Whistle operator grant without payload inspection or discard. |
| initialize | false | Enable once for empty storage. |
| store.storageClass, store.size | cluster default, 20Gi | Per Store. Plan for WAL, checkpoints and compaction headroom. |
| store.requireThreeZones | false | Require three zones for Store Pods on supported clusters. |
| carabiner.resources, store.resources | see values.yaml | Starting requests per container. Measure usage with the intended workloads. |
| searchlight.mode | polling | `polling` keeps the existing interval maintenance. `events` adds notification maintenance on a replay Topic. `disabled` removes Searchlight. See [Searchlight mode](#searchlight-mode). |
| gkeInternal | omitted | Optional private GKE TCP Service requiring explicit source ranges. |
| flint.enabled | false | Dedicated storage and grants for a Flint issuer. |

The default configuration registers the `articles` index with one `body`
field, the `jobs` topic, its `pull` subscription and the `retry-pull` redrive
topic. It initializes an empty Flashlight document store. Each Whistle
topic uses 64 MiB retention with retain-until-ack. Monitor lag and pressure.
Pin the five images in values.yaml together. A new chart version can reuse
the same Carabiner image.

Chart 0.4.0 pins Carabiner v0.8.0 and compatible released initializers.
Upgrade the image and worker settings as one bundle. Start from this
version's defaults and reapply the saved namespace, mode, identities,
storage and deployment settings with `initialize=false`. Do not blindly
carry old image pins with `--reuse-values`: an old image does not implement
the new worker contract. In the Flint profile the explicit
`WORKER_FLASHLIGHT_WORKLOADS=ttl`, plural Namespaces and existing Hitch
credentials keep cleanup running; the generic profile selects no Flashlight
work. Neither profile enables projection or Flint ticks.

Before upgrading, save `helm get values --all`, `helm get manifest` and
`helm history`, and identify a compatible revision that has already retired
initialization. Inspect the new render's image and worker settings together.
Preserve Store bootstrap policy, disks, incarnation, grants, trust roots and
Searchlight mode. Roll back only to that initialized revision, restoring
its paired image and worker settings; never to the first initialization
revision. After either direction verify readiness and real writes, reads
and acknowledgments before replacing another replica.

## Searchlight mode

`searchlight.mode` is one of three values. A release that omits it renders
`polling`, so an existing values file keeps its resources. Any other value
fails to render. Choose the mode **before** the first install.

| Mode | Registrations and Jobs | Maintenance |
| --- | --- | --- |
| `polling` | Searchlight RPC, the maintenance worker and its initializer | Existing interval scan. Nothing else changes. |
| `events` | The same, `maintenance_events` on the initializer, writer and worker, and the Topic `searchlight-maintenance` in the Keyspace `searchlight.<namespace>` with one partition and the Group `searchlight-maintain` | Each Write publishes a notification. The worker acknowledges it after it settles the index. Lost hints are repaired by reconciliation. |
| `disabled` | None. No Searchlight settings, credentials, cursor mount, grant, Topic, initialization Job, wait or RBAC rule | None. The shared server and client trust roots remain. |

Use `-f deploy/helm/events.yaml` for the application profile, or
`-f deploy/helm/flint.yaml -f deploy/helm/events.yaml` for Flint. The overlay
sets only `searchlight.mode: events`. Events need a Searchlight initializer, a
writer and a worker that all declare the same `maintenance_events` flag and
the replay Topic on all three Stores. With `events` the host runs two
Receivers, Whistle and Searchlight, which fits the default limit of two. A
third Receiver, such as a managed Flashlight projection, needs an explicit
limit of three.

Do not switch the mode on a release that holds data. A mode changes the
registration and Topic policy, and there is no live Topic migration. To move
a release between modes, install a new release on fresh storage or follow a
tested export and import. After an upgrade that keeps `polling`, the render
matches the previous chart. Roll the image and the mode back together to a
revision with `initialize=false`. Never roll back to an initialization
revision.

## Lifecycle

* On a fresh install two Jobs wait for an authenticated Hitch catalog
  lookup before writing. Only a read-only preflight may be retried after
  interruption. The Pod deadline is 600 seconds. A failed write can have
  committed. Inspect both Jobs and product manifests before recovery.
  Never blindly rerun an initializer against existing state.
* Until the first upgrade, retain both completed Jobs and bootstrap RBAC.
  A short-lived projected token is available only to an initContainer
  checking those Jobs. The first upgrade removes the token, Jobs and
  temporary permissions while keeping the API ServiceAccount. Subsequent
  Pod startup waits for an authenticated catalog lookup.
* Never roll back to an initialization revision or use automatic rollback
  during the first upgrade. Check compatibility before every change.
  Keep Namespace, grants, topic routing, partition counts, DNS and
  persistent identities stable. A values change alone cannot migrate data.
* Store updates use OnDelete. Replace one Store at a time, after backup.
  Store readiness covers local recovery and admission. Confirm quorum,
  catalog and shard progress, replica catch-up and client reads before the
  next disruption. See [Hitch operations](https://github.com/anaregdesign/hitch/blob/v0.24.0/docs/operations.md).
  PodDisruptionBudgets constrain voluntary evictions. They cannot prevent
  direct deletion or hardware failures.
* For TLS rotation, overlap old and new trust roots before replacing leaves.
  Preserve the cursor and incarnation. Roll API Pods, verify the new
  certificate and readiness on each, then remove obsolete trust after every
  peer has migrated. Store certificate changes require serial replacement.
  Monitor expiry and provision an external renewal process.
* Before planned full removal, drain clients, scale the Deployment to zero
  and wait for the API Pods to exit while Stores can still serve handoff.
  Uninstall with foreground deletion. PVCs and external Secrets survive
  Helm uninstall. Reinstall with the original release name, namespace, PVCs,
  Secrets and settings, and `initialize=false`. Deleting a namespace can
  destroy its disks. A retained PVC does not replace a tested backup.
