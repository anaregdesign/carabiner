# Hosting multiple Receivers

[Issue 11](https://github.com/anaregdesign/carabiner/issues/11) extends
[CAR-11 and CAR-12](contract.md#car-11).

| ID | Term | Required behavior |
| --- | --- | --- |
| CAR-SCALE-01 | Receiver slot | A process-wide Camp reservation for one multiplexed reader, independent of its number of members |
| CAR-SCALE-02 | Startup deadline | A single absolute time from entry to configuration, through open, registration and listener binding |
| CAR-SCALE-03 | Confirmed handoff | Every participating product confirms release after join while clients and the shared shutdown deadline remain live |
| CAR-SCALE-04 | Scope | One delivery position in a product Namespace, including private positions required by the product |

## Budgets

Set `CARABINER_POOL_RECEIVERS` to a nonnegative count. The default
is two. Zero disables long-lived readers. Serving alone creates no pool.
Whistle delivery and notification-enabled Searchlight maintenance each
need one slot. Static Flashlight projection uses ordinary slots. Managed
Flashlight projection adds one slot across all Namespaces. For all three
managed workloads use at least three slots. Each product declares its
own bytes. All Receiver bytes plus the maximum ordinary reservation must
fit `CARABINER_POOL_BYTES` regardless of registration order. Only a
fully registered pool can admit service. A rejected configuration exits
after closing opened resources in reverse order.

## Lifecycle

Set `CARABINER_STARTUP_TIMEOUT` to a positive Go duration, default 60s.
Equality is late. Synchronous certificate and configuration reads count
against this deadline. A blocking external operation must respect
cancellation for a bound on elapsed wall time. Admission always checks
the clock, including after a successful late return. A startup failure
has no RPC endpoint. The optional private health listener reports
503 on readiness until admission starts. Record phase durations and product names without
credentials. Scale the timeout with measured initialization work.

A running replica serves authorized healthy products during routable
Store changes. The SDK handles routing and transient stream recovery.
Product checks and the live pool determine readiness. Configuration,
authorization and terminal failures fail closed. Operators replace a
failed process. The host does not replay writes. The supervisor stops
admission on signal, drains RPCs and joins active workers, attempts
conditional handoff and then closes resources. All shutdown phases
share one deadline. In the Lean model `rpcDone` requires sealed admission,
stopped listeners, a joined readiness check and the return of admitted
handlers including canceled HTTP/2 streams. Client disconnect alone cannot
establish this condition. Listener shutdown errors count as a failure
even after the stop signal. Join and clean up within the same deadline,
skip handoff and report unconfirmed release. A timeout, missing confirmation or failed join
requires lease expiry for affected work. Never assume release on crash.
Discovery, worker identities and placement remain external.

## Evidence

| ID | Lean | Tests |
| --- | --- | --- |
| CAR-SCALE-01 | combinedBounds, combinedOrder | TestCombinedBudget, TestCombined |
| CAR-SCALE-02 | startupStrict, noReset | TestStartupBoundary, TestStartupRollback |
| CAR-SCALE-03 | handoff_iff, afterFault, joinsCommute | TestJoinedHandoff, TestNineStores, TestProductHandoff, TestHTTP2ResetBlocksHandoff, TestListenerCloseErrorJoinsAndCloses |
| CAR-SCALE-04 | receiverScale, combinedBounds | TestReceiverOracle, TestCombinedBudget, TestScopeQualification |

Assume cooperative cancellation and durable fencing by Hitch. Proofs do
not establish network liveness, memory residency, fleet latency or
throughput. Counts of registered tasks and metadata may grow with scopes.
The concurrency budget is shared.
