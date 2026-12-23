# Carabiner service contract

[Issue 3](https://github.com/anaregdesign/carabiner/issues/3) defines [Namespace hosting](namespace.md). [Issue 6](https://github.com/anaregdesign/carabiner/issues/6) covers worker handoff. [Issue 8](https://github.com/anaregdesign/carabiner/issues/8) covers the shared receiver. The twelve host rules apply to the [Issue 15](https://github.com/anaregdesign/carabiner/issues/15) chart. [Issue 19](https://github.com/anaregdesign/carabiner/issues/19) applies HP-01 through HP-04 to probes. [Issue 23](https://github.com/anaregdesign/carabiner/issues/23) extends worker selection, shared capacity and chart modes. Product specifications govern storage, delivery, request limits and permissions.

## Glossary

| ID | Term | Meaning | Used in |
| --- | --- | --- | --- |
| G02 | product | Whistle for messages, Searchlight for search or Flashlight for documents. | CAR-01, CAR-02, CAR-HA-02 |
| G03 | replica | A running copy with the same configuration and shared durable state. | CAR-10, CAR-HA-01, CAR-HA-03, CAR-HA-04 |
| G04 | runtime | A product instance opened by the host. | CAR-04, CAR-08 |
| G05 | worker | A supervised, cancellable task that processes durable work. | CAR-09, CAR-HA-03 |
| G06 | Keyspace | One Hitch storage name derived by a product. | CAR-03, CAR-10 |
| G07 | grant | An exact identity permission for a resource and operation. | CAR-05, CAR-HA-02, CAR-HA-03 |
| G08 | identity | One valid URI subject alternative name on a verified client certificate. | CAR-05, CAR-HA-02 |
| G09 | probe | An unauthenticated liveness or readiness request on the health listener. | CAR-07, CAR-HA-02 |
| G10 | readiness | Whether the host can currently accept work under its selected role. | CAR-07, CAR-HA-02 |
| G11 | drain | The irreversible transition that stops admission. | CAR-06, CAR-08 |
| G12 | admission | Permission to occupy a slot of a product pool. | CAR-06 |
| G13 | dispatch | Selecting one registered handler for a request. | CAR-01 |
| G14 | RPC | A Connect procedure defined by a product descriptor. | CAR-01, CAR-HA-02, CAR-HA-03 |
| G15 | listener | A socket accepting connections for one protocol. | CAR-04, CAR-HA-02 |
| G16 | deadline | Latest permitted completion time. Equality means expired. | CAR-07, CAR-08 |
| G17 | scrape | A request for one product's Prometheus metrics. | CAR-05 |
| G18 | event | A notification to check durable work. | CAR-09, CAR-HA-03 |
| G19 | role | Selection of serving, worker execution or both. | CAR-09, CAR-HA-01 |
| G20 | index | A Searchlight registration with a local name in a Namespace. | CAR-10 |
| G21 | host | The process that opens runtimes and owns their lifetime. | CAR-02 |
| G22 | pool | Bounded capacity for one class of RPCs, or the shared Camp scheduler for selected background tasks, as stated by the rule. | CAR-06, CAR-09 |
| G23 | discovery | Finding reachable replicas outside the process. | CAR-10 |
| G26 | trust roots | The certificate authorities accepted by one product. | CAR-05, CAR-HA-02, CAR-HA-03 |
| G27 | stream | Responses to one Flashlight WatchChanges request. | CAR-01 |
| G28 | unary | One request with one response. | CAR-06 |
| G29 | manifest | Durable product configuration checked on opening storage. | CAR-04, CAR-HA-03 |
| G30 | metrics | Product counters and measurements exposed to an authorized client. | CAR-07 |
| G32 | liveness | Whether the local process can answer independently of storage and drain. | CAR-07, CAR-HA-02 |
| G33 | startup | Time from loading configuration to the first admission. | CAR-04, CAR-HA-02, CAR-HA-03 |
| G34 | shutdown | Time from drain until exit or the shutdown deadline. | CAR-08 |
| G35 | recovery | Reopening durable state and resuming pending work after interruption. | CAR-09, CAR-HA-03 |
| G36 | storage | The durable product data held by Hitch. | CAR-03, CAR-HA-03 |
| G37 | handler | Public product entry point for a request. | CAR-01 |
| G38 | TLS | Transport Layer Security with mutual certificate verification. | CAR-05, CAR-HA-02 |
| G39 | URI | Exact client identifier in the certificate subject alternative name. | CAR-05 |
| G40 | client | A caller with a certificate and product permissions. | CAR-10, CAR-HA-01 |
| G41 | Carabiner | Executable that hosts products and workers. | CAR-02, CAR-HA-01, CAR-HA-02 |
| G42 | serve | Role that accepts product requests without running workers. | CAR-09 |
| G43 | all | Role that combines serving and selected workers. | CAR-09, CAR-HA-01 |
| G45 | assignment | Exclusive right to consume a partition under a Hitch lease. | CAR-11 |
| G46 | handoff | Conditional release of a product assignment after all users finish. | CAR-11 |
| G47 | quiesce | Stop new worker admission while allowing running tasks to finish. | CAR-08 |
| G48 | join | Wait until every admitted task or request returns and gives up borrowed resources. | CAR-08 |
| G49 | lease | Limited time during which an assignment remains valid. | CAR-11 |
| G50 | receiver | A single Camp task that waits for product deliveries and dispatches work. | CAR-12 |
| G51 | member | One Topic partition and Group within a Keyspace. | CAR-12 |
| G52 | SubscribeMany | Hitch operation that returns deliveries for multiple members over one logical subscription. | CAR-12 |
| G53 | reservation | Capacity held until the task returns. | CAR-12 |
| G54 | chart | Versioned Helm package that renders Kubernetes resources. | CAR-HA-01, CAR-HA-02, CAR-HA-03, CAR-HA-04 |
| G55 | Store | A persistent Hitch server with its own disk and certificate. | CAR-HA-01, CAR-HA-02, CAR-HA-03 |
| G56 | voter | A Store participating in a decision for a replicated group. | CAR-HA-01 |
| G57 | quorum | A strict majority of voters, two of three here. | CAR-HA-01 |
| G58 | node | A Kubernetes machine identified by its hostname label, distinct from the Carabiner host process. | CAR-HA-01, CAR-HA-03 |
| G59 | Pod | A Kubernetes unit of containers scheduled together on one node. | CAR-HA-01, CAR-HA-02 |
| G60 | anti-affinity | Mandatory separation of Pods with matching labels across nodes. | CAR-HA-01 |
| G61 | healthy | All three voters and every configured Carabiner replica are ready and reachable with working storage. | CAR-HA-01, CAR-HA-03 |
| G62 | PodDisruptionBudget | Constraint on voluntary evictions through the Kubernetes eviction API. | CAR-HA-01 |
| G63 | Direct SDK | Library connecting a product directly to the Stores. | CAR-HA-01 |
| G64 | Secret | Existing Kubernetes resource holding confidential values outside Helm. | CAR-HA-02 |
| G65 | PVC | PersistentVolumeClaim that retains one Store disk across Pod replacement. | CAR-HA-02 |
| G66 | cluster incarnation | Stable identifier of the Hitch cluster bound to its storage. | CAR-HA-02 |
| G67 | Job | Kubernetes workload that runs a finite operation. | CAR-HA-03 |
| G68 | install | Creation of a Helm release, including reuse after removal. | CAR-HA-03 |
| G69 | upgrade | Replacement of an existing Helm release with a new revision. | CAR-HA-03 |
| G70 | image digest | Immutable reference to the exact container image content. | CAR-HA-04 |
| G71 | StatefulSet | Kubernetes controller giving a Store Pod a stable name and disk. | CAR-HA-01 |
| G72 | Deployment | Kubernetes controller replacing Carabiner replicas behind a shared endpoint. | CAR-HA-01 |
| G73 | cursor key | Shared bytes used by Searchlight on each replica to authenticate a cursor. | CAR-HA-02, CAR-HA-03 |
| G74 | private key | Confidential part of a TLS credential held by one principal. | CAR-HA-02 |
| G75 | Helm release | One named instance of a chart and its revision history. | CAR-HA-03 |
| G76 | fresh storage | Empty storage with no existing product data or pending initialization. | CAR-HA-03 |
| G77 | health listener | Optional private HTTP listener serving only probes. | CAR-04, CAR-07, CAR-09, CAR-HA-02 |
| G78 | readiness check | One bounded evaluation of the selected runtimes. | CAR-07 |
| G79 | cache | The last completed readiness check result, valid for less than one second from completion. | CAR-07 |
| G80 | Service | Kubernetes endpoint routing traffic to selected Pods. | CAR-HA-02 |
| G81 | sidecar | Additional container running with the application in one Pod. | CAR-HA-02 |
| G82 | autonomous work | Product tasks that run without a foreground request. Startup validation is separate. | CAR-09 |
| G83 | workload | A product-owned selection of background tasks. | CAR-09 |

## Rules

### CAR-01
The exact RPC prefix selects one product for dispatch. Reject duplicate handler registrations. Unknown procedures return 404. Denial before dispatch invokes no product. Keep the original 16 Whistle, 5 Searchlight and 8 Flashlight procedures including the document stream.

### CAR-02
The Carabiner host uses public product configuration, handlers and checks. No proxy, private imports or additional storage transaction. Use matching client APIs.

### CAR-03
Reject empty settings, conflicting listener settings and invalid Keyspace declarations before opening storage. Each product reports the product name, a dot and one Namespace as its Keyspace. A Namespace starts with a lowercase ASCII letter followed by lowercase letters, digits or hyphens. Limit the full name to 64 bytes. Reject duplicate entries in one declaration and conflicting owners. Serving and background work may share a declaration for the same product.

### CAR-04
During startup bind the health listener when configured. Open every configured runtime before binding the RPC listener. Start only selected workers. Release acquired resources in reverse order on partial failure. A Whistle manifest can survive a failed start.

### CAR-05
For RPCs and metrics require TLS 1.3 mutual authentication, one identity and verification against the product trust roots. Require an exact grant before product mutation or scrape. Ignore forwarded credentials. Reject repeated URI entries even when both match.

### CAR-06
Each product owns admission to its pool. A full pool rejects another call. Other pools retain their capacity. During drain the host refuses new RPCs. Interrupt the WatchChanges stream and pending Pull calls while allowing admitted unary calls to finish.

### CAR-07
The health listener accepts unauthenticated GET and HEAD probes on the exact paths `/livez` and `/readyz`. Other methods on these paths return 405 with `Allow: GET, HEAD`. Other paths including encoded paths, RPCs and metrics return 404. All responses have no body and set `Cache-Control: no-store`. Keep the health listener private.

Liveness on `/livez` returns 204 while the process can answer, including during startup and drain. Readiness on `/readyz` returns 204 only after startup and before drain when all enabled product readiness checks pass and any selected worker pool is running. Otherwise return 503. Serving checks each product. Whistle checks storage and also delivery when workers run. The shared worker pool supervises Searchlight maintenance and Flashlight projection. Share one readiness check across concurrent requests under one deadline, default two seconds. Reuse both success and failure through the cache. Recheck local admission and worker pool status even on cache reuse. Drain cancels the readiness check. Join readiness checks before handoff or closing runtimes.

### CAR-08
On planned shutdown stop readiness, quiesce the shared worker pool and drain RPCs. Allow running workers to finish. Request cancellation if they still run when one fifth of the budget or one second remains, whichever is shorter. Use one deadline for shutdown. On unexpected worker or listener exit cancel workers immediately and fail the process. In both cases join workers and RPCs before closing runtimes. At the deadline force connections closed and fail the process. A runtime must outlive all users of its borrowed clients. Never replay an uncertain write automatically.

### CAR-09
In the serve role run RPCs and check local storage. In the worker role run selected tasks without an RPC listener. Each role can use the health listener. In the all role do both and supervise Whistle delivery when enabled. Products handle event reception, duplicates, recovery, bounded retries, assignment and time based work. The host owns one shared worker pool when background work is enabled. Initialization and administration remain separate.

The worker role requires a nonempty explicit worker list that is a subset of configured products. The serve role rejects any explicit worker list, including an empty list. In the all role an omitted list selects Whistle when configured, otherwise none. An explicit all role list must include Whistle when configured. Reject empty explicit lists, duplicates, unknown names and workers outside configured products. Construct no worker pool for no selected work.

Run no autonomous work before the pool starts, in serve or unselected products, or after join. Startup validation may read storage or files without starting autonomous work. Only public product hosting APIs parse product settings and own time based work, retries and delivery. Forward the configured worker limit unchanged. Flashlight owns workload selection: projection is the default, and TTL requires explicit selection.

### CAR-10
Every replica opens the same product definitions. A client selects a Namespace explicitly. The client URI authenticates the caller. A Keyspace name grants no permission. Identical index names in different Namespaces must map to separate storage. External discovery and load balancing can replace a replica without moving stored data. Do not require sticky routing.

### CAR-11
Only a planned shutdown with successful worker and RPC completion can start handoff. In worker and all roles with Whistle workers or Searchlight maintenance, call `ReleaseAssignments` once per enabled runtime after both joins and strictly before the deadline, while clients remain open. Each runtime checks ownership of each assignment through Hitch. A failed handoff fails shutdown. A missed release or crash relies on lease expiry for recovery. A serve replica never releases assignments. Accept a replacement consuming queued work after release. Reject a release during active use, at the deadline or after unexpected worker exit.

### CAR-12
With Whistle workers selected, register one receiver in the shared Camp pool. Use Whistle to open SubscribeMany for all members. Keep the receiver reservation independent of the number of Namespaces and members. A serve replica registers none. A selected Searchlight maintenance runtime with notifications adds one receiver. Managed Flashlight projection adds one receiver. Reject a receiver count above the configured limit or a byte limit that cannot fit all receiver reservations and the largest other task together. Apply one startup deadline through listener registration. Reject late completion and close opened resources. A receiver waiting for a delivery occupies no worker, stream or control slot. Allow other work during the wait. On quiesce stop the wait, join admitted tasks and follow CAR-11. After a crash use durable assignment state to resume. Never acknowledge on receipt alone.

### CAR-HA-01
Render three Hitch Store voters, one Pod per StatefulSet. The chart accepts integer Carabiner replica counts from 2 through 2147483647 inclusive, default 2. The upper limit is the Kubernetes int32 limit for replicas. Reject 1 and 2147483648. Run one Deployment in the all role with Direct SDK access. Require node anti-affinity separately for Stores and for Carabiner replicas. A node may run both. Set the Store PodDisruptionBudget to `minAvailable` 2 and the Carabiner PodDisruptionBudget to `maxUnavailable` 1. From healthy placement, loss of any one node leaves a quorum and at least one Carabiner replica. Progress requires communication, working disks, a leader and client reconnection. A second node loss before repair can break quorum.

### CAR-HA-02
Use existing Secrets for TLS keys, the cursor key and the cluster incarnation. Keep private keys out of chart values and rendered resources. Give each Store its own PVC and credentials. Mount only the private keys needed by each container. Require TLS and exact product grants for each RPC identity. Use native HTTP probes for each Carabiner and Store Pod without credentials or a sidecar. Startup and liveness use `/livez`. Readiness uses `/readyz`. The health listener uses port 8081. Each Service publishes only port 8443. Preserve Store names, cluster incarnation, trust roots and disks on reuse.

### CAR-HA-03
With other settings valid, the chart renders Searchlight and Flashlight initialization Jobs exactly on an install with `initialize=true`. Reject `initialize=true` on upgrade. Default to `initialize=false` and omit initialization on reuse. Whistle can create its manifest on startup. The operator must verify fresh storage before enabling initialization. An install cannot infer freshness. Never roll back a Helm release to a revision with initialization Jobs. Check authenticated RPCs across replica replacement and Store recovery. Wait for healthy placement before disruption of another node. Verify stored data after reuse.

Select the Searchlight mode as polling, events or disabled. An omitted mode means polling and renders the existing resources. Reject any other value. Events add the same maintenance flag to the initializer, the writer and the worker, with one replay Topic and one Group for maintenance. Disabled omits every Searchlight registration, setting, credential, cursor key, grant, Topic, Job, wait and permission while retaining the shared trust roots. Never change the mode of a release that retains data.

### CAR-HA-04
Publish the chart with an independent version and an image digest for every container. Compare Lean decisions with rendered resources at both replica count limits and beyond each limit. Verify anonymous download and installation instructions against the published package.
