# Carabiner service contract

[Issue 1](https://github.com/anaregdesign/carabiner/issues/1) defines the first release. For the next design use the [Namespace contract](namespace.md). The rules on application routing and Keyspace mode below describe the first release only. The glossary and ten rules below specify the host. Product specifications govern storage, delivery, request limits and permissions.

## Glossary

| ID | Term | Meaning | Used in |
| --- | --- | --- | --- |
| G01 | application | A named set of isolated product instances and authorized callers. | CAR-01, CAR-10 |
| G02 | product | Whistle for messages, Searchlight for search or Flashlight for documents. | CAR-01, CAR-02 |
| G03 | replica | A running copy with the same configuration and shared durable state. | CAR-10 |
| G04 | runtime | A product instance opened by the host. | CAR-04, CAR-08 |
| G05 | worker | A supervised, cancellable task that processes durable work. | CAR-09 |
| G06 | Keyspace | A named Hitch storage namespace. | CAR-03, CAR-10 |
| G07 | grant | An exact identity permission for a resource and operation. | CAR-05 |
| G08 | identity | One valid URI subject alternative name on a verified client certificate. | CAR-05 |
| G09 | probe | An authorized liveness or readiness request. | CAR-07 |
| G10 | readiness | Whether the host can currently accept work under its selected role. | CAR-07 |
| G11 | drain | The irreversible transition that stops admission. | CAR-06, CAR-08 |
| G12 | admission | Permission to occupy a slot of a product pool. | CAR-06 |
| G13 | dispatch | Selecting one registered handler for a request. | CAR-01 |
| G14 | RPC | A Connect procedure defined by a product descriptor. | CAR-01 |
| G15 | listener | The HTTPS socket accepting client connections. | CAR-04 |
| G16 | deadline | Latest permitted completion time. Equality means expired. | CAR-07, CAR-08 |
| G17 | scrape | A request for one product's Prometheus metrics. | CAR-05 |
| G18 | event | A notification to check durable work. | CAR-09 |
| G19 | role | Selection of serving, worker execution or both. | CAR-09 |
| G20 | index | A Searchlight registration with its own name, grants and storage. | CAR-10 |
| G21 | host | The process that opens runtimes and owns their lifetime. | CAR-02 |
| G22 | pool | The bounded capacity shared by one class of calls. | CAR-06 |
| G23 | discovery | Finding reachable replicas outside the process. | CAR-10 |
| G24 | environment | Deployment scope that owns a set of applications. | CAR-03 |
| G25 | resource | Local name within an application and product. | CAR-03 |
| G26 | trust roots | The certificate authorities accepted by one product or the probe policy. | CAR-05 |
| G27 | stream | Responses to one Flashlight WatchChanges request. | CAR-01 |
| G28 | unary | One request with one response. | CAR-06 |
| G29 | manifest | Durable product configuration checked on opening storage. | CAR-04 |
| G30 | metrics | Product counters and measurements exposed to an authorized client. | CAR-07 |
| G31 | Keyspace mode | Choice of scoped names or explicit reuse of existing names. | CAR-03 |
| G32 | liveness | An authorized response showing that the listener can answer. | CAR-07 |
| G33 | startup | Time from loading configuration to the first admission. | CAR-04 |
| G34 | shutdown | Time from drain until exit or the shutdown deadline. | CAR-08 |
| G35 | recovery | Reopening durable state and resuming pending work after interruption. | CAR-09 |
| G36 | storage | The durable product data held by Hitch. | CAR-03 |
| G37 | handler | Public product entry point for a request. | CAR-01 |
| G38 | TLS | Transport Layer Security with mutual certificate verification. | CAR-05 |
| G39 | URI | Exact client identifier in the certificate subject alternative name. | CAR-05 |
| G40 | client | A caller with a certificate and product permissions. | CAR-10 |
| G41 | Carabiner | Executable that hosts products and workers. | CAR-02 |
| G42 | serve | Role that accepts product requests without running workers. | CAR-09 |
| G43 | all | Role that combines serving and selected workers. | CAR-09 |
| G44 | cross-application isolation | Distinct identities and storage for each application. | CAR-10 |

## Rules

### CAR-01
The application and exact RPC prefix select one product for dispatch. Reject duplicate handler registrations. Unknown procedures return 404. Denial before dispatch invokes no product. Keep the original 16 Whistle, 5 Searchlight and 8 Flashlight procedures including the document stream.

### CAR-02
The Carabiner host uses public product configuration, handlers and checks. No proxy, private imports or additional storage transaction. Preserve the existing client APIs.

### CAR-03
Reject empty settings, conflicting listener settings and duplicate Keyspace names before opening storage. A named Keyspace has four components in order, environment, application, product and resource. Dots separate components. Each starts with a lowercase letter followed by lowercase letters, digits or hyphens. Limit the full name to 64 bytes. The existing Keyspace mode requires explicit single application configuration.

### CAR-04
During startup open every configured runtime before binding the listener. Start only selected workers. Release acquired resources in reverse order on partial failure. A Whistle manifest can survive a failed start.

### CAR-05
Require TLS 1.3 mutual authentication, one identity and verification against the product trust roots. Require an exact grant before product mutation or scrape. Ignore forwarded credentials. Reject repeated URI entries even when both match. The probe trust roots and allowlist are independent.

### CAR-06
Each product owns admission to its pool. A full pool rejects another call. Other pools retain their capacity. During drain the host refuses new RPCs. Interrupt the WatchChanges stream and pending Pull calls while allowing admitted unary calls to finish.

### CAR-07
GET and HEAD probe responses have no body and disable caching. The liveness probe returns 204 without storage. For readiness check all enabled services under one deadline, then check worker status and drain again. Return 204 only on success, otherwise 503. Serve metrics separately.

### CAR-08
Drain on shutdown or worker exit. Cancel and join workers. At the deadline force connections closed and fail the process. A runtime must outlive all users of its borrowed clients. Unexpected worker completion also fails the process. Never replay an uncertain write automatically.

### CAR-09
In the serve role run RPCs and check local storage. In the worker role run selected tasks without a listener. In the all role do both and supervise Whistle delivery when enabled. Products handle event reception, duplicates, recovery, bounded retries, assignment and time based work. Initialization and administration remain separate.

### CAR-10
Require cross-application isolation. Every replica opens the same application definitions with distinct credentials per isolation boundary. Identical index names in different applications must map to separate storage. A client URI selects at most one application. A Keyspace name grants no permission. External discovery and load balancing can replace a replica without moving stored data. Do not require sticky routing.
