# Operate Carabiner on Kubernetes

[Chart reference](carabiner/README.md) · [HA contract](../../docs/contract.md#car-ha-01) · [Verification](../../docs/verification.md#helm-chart) · [Issue 15](https://github.com/anaregdesign/carabiner/issues/15)

The default profile creates one application Namespace with a small example
schema. The [Flint profile](flint.yaml) targets a new issuer and uses
different routing, indexes and permissions. Choose the profile **before**
initialization. Neither profile installs Cloud Run services, certificate
issuers, DNS zones or Google Cloud IAM bindings.

## Trial in a dedicated namespace

From a checkout, use Helm 4.2.3, kubectl, curl, OpenSSL 3 and Go 1.26.11.
Use a fresh namespace. The script creates short-lived credentials in a new
directory and references the current cluster only by the supplied context.
Keep the directory private. Never commit it or use this trial PKI in production.

```sh
set -eu
umask 077
ctx=$(kubectl config current-context)
ns=car-trial-$(openssl rand -hex 4)
work=$(mktemp -d)
kubectl --context "$ctx" create namespace "$ns"
bash deploy/helm/test-pki.sh "$ctx" "$ns" car "$work/pki"
helm repo add carabiner https://anaregdesign.github.io/carabiner/charts
helm repo update carabiner
helm install car carabiner/carabiner --version 0.4.0 --kube-context "$ctx" -n "$ns" \
  --set initialize=true --wait --wait-for-jobs --timeout 15m
go build -o "$work/smoke" ./deploy/helm/smoke
for pod in $(kubectl --context "$ctx" -n "$ns" get pods -l app.kubernetes.io/component=api -o name) pod/car-store-{1..3}-0; do
  bash deploy/helm/probe.sh "$ctx" "$ns" car "$work/pki" "$work/smoke" "$pod" health trial001
done
for mode in write read deny; do
  bash deploy/helm/probe.sh "$ctx" "$ns" car "$work/pki" "$work/smoke" service/car "$mode" trial001
done
helm upgrade car carabiner/carabiner --version 0.4.0 --kube-context "$ctx" -n "$ns" \
  --set initialize=false --wait --timeout 15m
kubectl --context "$ctx" -n "$ns" rollout status deployment/car
```

The smoke client writes a Flashlight document and a Searchlight record and
publishes, pulls and acknowledges a Whistle message. Use an empty test
queue and a fresh ID for each write. Check ambiguous outcomes before retrying.
The health test forwards Pod port 8081 to loopback and expects anonymous
GET and HEAD to return 204 on both probes. Only RPC port 8443 goes through
the Service. The Whistle operator test client must receive permission
denied on Document Get. Use a Pod name in place of service/car to test a
specific replica. See [probe migration](carabiner/README.md#private-probes-and-migration).

After the trial follow the [shutdown procedure](carabiner/README.md#lifecycle).
Record each PVC, PV, reclaim policy and cloud disk ID. Only in this disposable
namespace, after checking ownership, remove the namespace and confirm disk
deletion with the storage provider. A Retain policy needs separate cleanup.
Delete the private test directory. For local CI, the self-contained alternative
is `bash deploy/helm/kind-smoke.sh` with Docker and kind 0.33.0. Set
`CARABINER_SMOKE_MODE=events` or `disabled` to exercise the other
[Searchlight modes](carabiner/README.md#searchlight-mode). The default is
`polling`. In `disabled` the smoke client expects Searchlight calls to return
not found and skips Searchlight writes.

## Certificate placement

```mermaid
flowchart LR
  subgraph Run["Cloud Run · planned"]
    S["Flint Server<br/>Document + publisher clients"]
    W["Flint Worker<br/>Document client"]
    I["Flint init<br/>Document client"]
  end
  subgraph K["GKE Autopilot"]
    L["Internal TCP 8443<br/>TLS passthrough"]
    A["Carabiner × 2<br/>1 serving identity<br/>3 coordinator identities"]
    H1["Store 1 · PVC 1<br/>hitch://store/1"]
    H2["Store 2 · PVC 2<br/>hitch://store/2"]
    H3["Store 3 · PVC 3<br/>hitch://store/3"]
    L --> A
    A -->|Direct mTLS| H1
    A -->|Direct mTLS| H2
    A -->|Direct mTLS| H3
  end
  S -->|mTLS through VPC| L
  W -->|mTLS through VPC| L
  I -->|mTLS through VPC| L
  A -.->|Whistle Push + Google ID token| W
```

The two replicas share four leaf identities. Each Store uses one leaf for
both peer and server connections. The trial adds an application caller
and a Whistle operator for nine total. Both test keys stay local. Flint
uses two client identities for nine total across its data path, excluding
any separate operator or Searchlight callers. These counts exclude CA
certificates, endpoint TLS for Flint and rotation overlap. A Pod count does not determine issuance volume.

| Issuer and scope | Private key location | Trust and renewal |
| --- | --- | --- |
| Hitch PKI | Three per-Store Secrets and one coordinator Secret per product | Hitch requires `hitch://store/I` and `hitch://coordinator/PRODUCT`. Use a private issuer supporting these exact URI SANs. |
| Serving CA | API server Secret shared across replicas | Include the Kubernetes Service DNS and the private name used from Cloud Run. Distribute its public roots to clients. |
| Document and publisher CAs | Separate Secret Manager versions mounted by Flint | The Server, Worker and init use Document. Only the Server needs the publisher key. Mount separate trusted CA bundles for these roles in Carabiner. |

Google Certificate Authority Service accepted the serving and SPIFFE
client CSRs. It rejected the single-label URI authority in
`hitch://store/1` during certificate linting. Do not change the Store
identity or switch off verification. Use an independent Hitch issuer,
with protected root, online issuing intermediate, renewal, revocation
and recovery procedures. Verify serverAuth and clientAuth before deployment.
Use separate trust domains or issuance policies restricting the SANs and
usages each identity may obtain. Never grant application Pods CA signing rights.

For a trial with an **existing** dedicated Google CA Pool, set the following
before test-pki.sh. The script generates keys locally and submits CSRs
only for the server and two test callers. The Hitch test issuer stays
local. Certificate issuance incurs fees. No API or CA is created by the script.

```sh
export CA_PROJECT=my-project CA_LOCATION=asia-northeast1 CA_POOL=my-test-pool
export CA_BUNDLE=/absolute/path/to/test-root.pem
export PRIVATE_DNS=carabiner.example.internal
```

[Certificate requests](https://docs.cloud.google.com/certificate-authority-service/docs/requesting-certificates) · [Issuance pricing](https://cloud.google.com/certificate-authority-service/pricing) · [Hitch certificate contract](https://github.com/anaregdesign/hitch/blob/v0.24.0/docs/configuration.md#L47-L49)

## Private access from Cloud Run

Use [Direct VPC egress](https://docs.cloud.google.com/run/docs/configuring/vpc-direct-vpc)
from the same region to a dedicated subnet in the VPC. Configure private
DNS for the frontend IP. Use a reserved regional internal address for a
stable endpoint. Allow only the client subnet. Keep the ordinary ClusterIP
for in-cluster users. The optional second Service passes TLS through to
Carabiner. Endpoints and keys stay private. Leave `gkeInternal` absent on
other platforms. An example values file for GKE follows.

```yaml
store:
  requireThreeZones: true
  storageClass: standard-rwo
gkeInternal:
  sourceRanges: ["10.24.0.0/26"] # Replace with the Cloud Run subnet.
  # addressName: carabiner-internal  # Existing address resource, requires GKE subsetting.
```

The chart uses the GKE Internal annotation. The loadBalancerClass-only
variant remained pending on the qualification cluster. Verify the
[Service parameters](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/service-load-balancer-parameters)
for your cluster, verify the assigned address and check the Compute Engine
forwarding rule has scheme INTERNAL before configuring DNS. Never point
clients at a temporary IP after reinstallation. On a cluster without
support for the address annotation, reserve the allocated internal IP and
plan the Service lifecycle before assigning production DNS. Do not use a
public Service or terminate mTLS at an HTTP proxy.

## Flint profile

Chart 0.4.0 follows [Flint #82](https://github.com/anaregdesign/flint/issues/82)
and explicitly selects the released Flashlight TTL worker contract.
The Flint profile requires a fresh Flashlight Namespace and Whistle Keyspace.
Provision empty storage and migrate explicitly when changing an existing deployment.
Chart 0.1.0 used different product manifests.

Set `FLINT_CARABINER_URL=https://carabiner.example.internal:8443`,
`FLINT_NAMESPACE=flint` and `FLINT_CARABINER_CA_FILE` on all Flint roles.
Use one verified URI per client leaf and grant each Cloud Run identity
access only to its own Secret Manager files. Mount the publisher credential
only on Flint Server. Flint needs no Hitch private keys.

1. Provision fresh storage and the [chart Secrets](carabiner/README.md#identity-and-persistent-state).
   Use the distinct URIs in [flint.yaml](flint.yaml). The Searchlight
   grant stays separate. Do not issue it to Flint.
2. Prepare a private Worker origin and the existing GKE ServiceAccount
   `carabiner-flint-push`. Use Workload Identity with a Google service
   account that can invoke only the intended Worker. Whistle uses the
   HTTPS Worker origin as the ID token audience. Verify token issuance,
   [Cloud Run authentication](https://docs.cloud.google.com/run/docs/authenticating/service-to-service)
   and ingress routing before enabling production writes.
3. Restrict Push to that caller. Set `FLINT_PUSH_AUTH=ingress` only on
   the Worker behind exclusive authenticated ingress. Prevent bypass
   and disable automatic Push retries at proxies. Budget for cold starts
   within the 20-second Push deadline. Flush durable progress before replying.
4. Set WORKER_URL to the Worker's canonical HTTPS run.app origin without
   a trailing slash. Supply the same files on every upgrade. Inspect
   initialization before starting the issuer.

```sh
helm repo add carabiner https://anaregdesign.github.io/carabiner/charts
helm repo update carabiner
helm install car carabiner/carabiner --version 0.4.0 -n backend \
  -f deploy/helm/flint.yaml -f private.yaml --set-string flint.workerOrigin="$WORKER_URL" \
  --set initialize=true --wait --wait-for-jobs --timeout 15m
helm upgrade car carabiner/carabiner --version 0.4.0 -n backend \
  -f deploy/helm/flint.yaml -f private.yaml --set-string flint.workerOrigin="$WORKER_URL" \
  --set initialize=false --wait --timeout 15m
```

The Flashlight initializer enables Document TTL for the `flint` collection
and creates `by_expiry` and `by_audit_expiry`. Whistle routes `mail.auth`,
`mail.notification`, `events` and `purge` to the matching Worker Push paths.
Each subscription has a private redrive topic and a limit of 65,535 durable
continuations. No periodic Push is configured. Run the matching Flint initializer
once for the new issuer, preserve its deployment history and check both index
probes. Qualify all four deliveries and a cold start before serving users.
The chart does not install Flint or manage its signing keys. Each API replica
selects TTL work with the `WORKER_` settings and its existing Flashlight
coordinator grant; it does not depend on serve-only cleanup. Preserve the
combined image/worker settings on upgrade or rollback, and never reinitialize
retained storage. See the [paired upgrade procedure](carabiner/README.md#defaults-and-sizing).
