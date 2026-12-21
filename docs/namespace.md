# Namespace hosting

[Issue #3](https://github.com/anaregdesign/carabiner/issues/3) · Target for a fresh installation · [Shared decisions](https://github.com/anaregdesign/camp/issues/1) · [Naming examples](https://github.com/anaregdesign/camp/blob/937d008a51b0f63c72fc5014b4fa1bbfb50dc9b0/docs/specification.md#ns-02--same-naming-tests-in-each-repository)

When a caller selects `flint`, Carabiner dispatches the RPC to the registered product. That product resolves the same destination it would use standalone. The caller determines how to divide its data. Two callers selecting the same product and Namespace on one Hitch cluster share that storage.

The [v0.1.0 contract](contract.md) at [162e7a4](https://github.com/anaregdesign/carabiner/tree/162e7a4e5353ddaf58213ab6a03d9b3354090f8d) describes the prototype. The rules below replace its application selection, compatibility and storage rules for the next design. There is no existing data to support.

## Glossary

Use the [host glossary](contract.md#glossary) for shared terms such as product, worker, identity, grant and replica. G01, G24, G25, G31 and G44 describe the prototype only. Product contracts define their own resource types.

| ID | Term | Meaning | Used in |
| --- | --- | --- | --- |
| CN01 | Namespace | Explicit, caller-selected name grouping resources within one product. | CAR-NS-01 |
| CN02 | Keyspace | One exact Hitch storage name derived by the product. This narrows G06. | CAR-NS-02 |
| CN03 | declaration | A product's claim on one Keyspace, reported before opening storage. | CAR-NS-02 |
| CN04 | SharedWorkerPool | Camp scheduler with process-wide limits on background work. | CAR-NS-03 |
| CN05 | initialization | Preparing empty storage once for a declared destination. | CAR-NS-04 |

## CAR-NS-01 · Dispatch and authorization

The RPC path selects the product. The product validates the explicit Namespace. Every request for a scoped resource must identify it unambiguously. Credentials authenticate the caller. A verified URI, request header or deployment name cannot override the selection. Preserve mutual TLS, service grants, product trust roots, probe permissions and admission controls. End-user authorization belongs to the calling service. Deploy the endpoint behind that check. Do not add per-Namespace user roles, certificates or access lists.

Remove Environment and Application as routing and configuration dimensions. Delete `CARABINER_ENVIRONMENT`, `CARABINER_APPLICATIONS`, `APP_<name>_*` expansion, the URI dispatch table, application-specific runtime duplication and compatibility-only handlers. Unrelated listener and role settings remain host responsibilities.

- **Accept** · One verified service with the requisite grants calls `flint` and `preview`. Each operation observes only the selected data.
- **Reject** · A missing or unknown Namespace, an unauthorized service or an attempt to substitute a raw Keyspace cannot reach product data. An unknown procedure still returns 404.

## CAR-NS-02 · Validate ownership

Each product derives `<product>.<namespace>` through the same public interface as its standalone command. Carabiner checks declarations together before opening any storage. Delete `CARABINER_KEYSPACE_MODE` and both code paths for `scoped` and `existing`. No host-generated prefix, physical override or second resolver.

| Product | Namespace | Declared Keyspace | Maximum Namespace bytes |
| --- | --- | --- | --- |
| [Flashlight](https://github.com/anaregdesign/flashlight/issues/145) | `flint` | `flashlight.flint` | 53 |
| [Searchlight](https://github.com/anaregdesign/searchlight/issues/20) | `flint` | `searchlight.flint` | 52 |
| [Whistle](https://github.com/anaregdesign/whistle/issues/47) | `flint` | `whistle.flint` | 56 |

Require ASCII `^[a-z][a-z0-9-]*$` and at most 64 bytes including the product and one dot. A hyphen has no special meaning. Provision exact storage grants for every Keyspace. A name conveys no permission.

- **Accept** · Two Searchlight indexes in `flint` and maintenance for those indexes refer to a single declaration. Another Namespace can repeat either index name. Each row accepts exactly its maximum number of `a` bytes.
- **Reject** · Two owners declaring the same destination, `a.b`, `Flint` or one additional byte in any row must fail before storage opens.

## CAR-NS-03 · Bounded work and replicas

In `worker` and `all` with background work enabled, the host owns one SharedWorkerPool for the process. Register bounded steps through the products. Give Camp opaque identifiers. Notifications trigger work. Deadlines, retries, ownership recovery and missed notifications may require scheduled checks. Keep RPC admission separate. In `serve` start no background workers. Discovery and load balancing are external.

- **Accept** · With fixed endpoints, credentials and budgets, increase the Namespace count from one to ten. Check the same limits on running steps, streams, timers and connections. Stop one replica and resume pending work from shared state.
- **Reject** · Allocating a permanent reader, worker or pool per Namespace, starving an idle destination after a wakeup or acknowledging unfinished work.

## CAR-NS-04 · Fresh deployment

Start with empty storage. Each product completes initialization and verifies its grants before admitting traffic. Flashlight uses its dedicated initializer. Whistle can create its manifest during a guarded first open. Two concurrent opens must converge on the same committed history. Remove compatibility-only code, fixtures, examples and tests. Use only the current format and matching SDKs.

- **Accept** · Initialize the three destinations once. Write a document, query an index and publish to a topic. Replace a replica and verify the same records and delivery progress. With the [Flint subset](https://github.com/anaregdesign/flint/issues/72), check the account, pending jobs and Whistle `LookupPublish` result across replacement.
- **Reject** · A restart that erases data, reinitializes a live destination or routes progress across Namespaces.

## Verification boundary

The [current loader](../internal/host/config.go) and [Host.separate](../formal/Host.lean) still use the prototype's four fields. The [release evidence](verification.md) does not verify these rules. Replace that model and its traces when implementing. Compare valid and invalid declarations standalone and hosted. Exercise the two-replica cases above against Hitch. The public declaration type, new configuration syntax and scheduling budgets remain open.
