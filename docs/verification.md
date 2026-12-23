# Verification record

[Issue 11](https://github.com/anaregdesign/carabiner/issues/11) covers [multi-product hosting](scale.md). [Issue 8](https://github.com/anaregdesign/carabiner/issues/8) adds the shared Whistle receiver. [Issue 6](https://github.com/anaregdesign/carabiner/issues/6) extends [Issue 3](https://github.com/anaregdesign/carabiner/issues/3) with planned shutdown and handoff. Each CI run checks the commit that it builds with the [contract](contract.md), Lean 4.36.0 and Go 1.26.11. The dependency versions and hashes are in go.mod and go.sum. Integration uses the matching clients, the executable from the image and three isolated Hitch Stores. The standalone commands use the same versions.

~~~sh
export GOWORK=off
go mod tidy -diff
go mod verify
go vet ./...
go test -race -count=1 ./...
bash scripts/verify.sh
bash integration/run.sh both
bash scripts/scale-host.sh
CARABINER_MEASURE=1 bash scripts/scale-host.sh
~~~

Set `CARABINER_BINARY` to test an existing Linux executable for the Docker host architecture. The fixture needs a local Docker socket, Bash, OpenSSL, Node and npm. Use `CHECK_SUBNET` to select an unused private subnet. The fixture tests actual TLS and delivery. The race detector covers the local Go tests. The Node SDK source revisions are pinned in [node.sh](../integration/node.sh).

## Shared workers for Issue 23

[Issue 23](https://github.com/anaregdesign/carabiner/issues/23) extends CAR-09,
CAR-12 and the chart rules. Revision-specific commands, failures and product
observations are retained in [the evidence record](evidence-issue-23.md).

| Requirement | Proven in the model | Implementation comparison |
| --- | --- | --- |
| CAR-WORK-01 | Roles.lean enumerates 252 configurations; `workerNeedsList`, `allWhistle`, `allSubset` and `allIdle` constrain selection. | `TestWorkerSelection`, real accepted/rejected role rows, public hosting import checks, and autonomous source inventory. |
| CAR-WORK-02 | The host model does not prove Flashlight internals. | Released Workers APIs; TTL, projection, publisher and feedback observations; `TestFlashlightHandoff` checks retained static ownership before the inspected lease deadline and progress by the same replacement after expiry. |
| CAR-WORK-03 | The host model assumes product-owned work registrations. | `TestWhistleWorkersForwarded` checks configured limits; actual maintenance, sampling and tick observations distinguish startup reads from autonomous work. |
| CAR-WORK-04 | Chart mode decisions and fresh/upgrade/reuse traces. | Native Write-to-ACK, rejected event policy, polling/events process matrices, both profile render checks and isolated kind lifecycle tests. |
| CAR-WORK-05 | `slotsFit`, `rosterOrder`, `rosterExact`, `rosterShortByte` and `rosterNotConcurrent`. | `TestReceiverSlots`, `TestConcurrentCapacity`, `TestOneWorkerIdleReaders`, `TestQueueOverflowRunsOnce`, `TestFailuresAndForeground`, and actual product roster/Receiver integration. |

Roster fit and simultaneous execution are different checks: two 8 MiB Receivers
plus the largest 16 MiB task fit 32 MiB at registration. Holding an additional
2 MiB Push prevents that task from starting at 34 MiB minus one byte and permits
it at exactly 34 MiB. The real three-product TTL roster separately requires
33 MiB because its largest task declares 17 MiB; it rejects one byte less in
every registration order and with one or ten Namespaces. These assertions are
not total-process memory bounds. Instrumented observations are test-only builds,
not the released executable; product and transport guarantees remain separately
scoped in the evidence record.

## Health checks for v0.7.0

[Issue 19](https://github.com/anaregdesign/carabiner/issues/19) updates [CAR-07](contract.md#car-07) for all three roles.

| Requirement | Model | Go comparison and limits |
| --- | --- | --- |
| HP-01 | The model supplies readiness decisions. HTTP and TLS are tested separately. | TestProbeBudgetAndRecovery checks exact paths, methods and response headers. TestCombined checks the separate HTTP listener, missing client certificate and authenticated product requests. |
| HP-02 | `hostReady_iff`, `cachedDrain`, `poolLost` and `recovered` cover product and local gates. | Probes.lean supplies 48 Whistle cases across role, storage, delivery, pool availability and drain. TestProbeOracle compares the HTTP handler with a stub Whistle runtime and real Camp pool. TestProbeLifecycle covers startup and listener loss on loopback. |
| HP-03 | `late` excludes success at or past the deadline. `noOverlap`, `reuse_iff` and `freshCheck` constrain check admission and reuse. | TestProbeBudgetAndRecovery uses a controlled clock, two checks and 32 callers to test coalescing, late completion, the one-second reuse boundary and recovery. Timing and scheduling are implementation tests. |
| HP-04 | scripts/verify.sh audits both modules and compares generated cases. | The shared and standalone Docker fixtures exercise HTTP probes. Worker-only replicas supervise maintenance and projection through Camp. Progress and network isolation require separate operational checks. |

## Hosted product checks for v0.6.0

[Flint #82](https://github.com/anaregdesign/flint/issues/82) uses two optional product contracts. [TestCombined/shared](../integration/command_test.go) exercises both through public SDKs on the shared origin.

* For [Flashlight #151](https://github.com/anaregdesign/flashlight/issues/151), the test initializes a collection with TTL and waits for removal of an expired document. It reads back a future deadline and a document without a deadline.
* For [Whistle #58](https://github.com/anaregdesign/whistle/issues/58), an isolated HTTP subscriber continues one publication 33 times with a two-attempt failure budget. The test checks the 68 history entries and confirms that the settled offset advances on the final ACK.

These integration tests cover the product implementations linked into this binary. The host model and interfaces stay unchanged. Flint command execution, deployment to Cloud Run and migration of existing data are outside these checks.

## Claims and boundaries

**Proven** describes the [Lean model](../formal/Host.lean) only. **Tested** names executable checks. **Assumed** records dependencies on deployment and product contracts. **Unverified** identifies limits of the checks.

| Rule | Proven | Tested | Assumed | Unverified |
| --- | --- | --- | --- | --- |
| CAR-01 | exact, unique, afterDrain | TestRollback, TestCombined inventory and unknown path | Stable service descriptors | Arbitrary future schema changes |
| CAR-02 | No API compatibility proof | Module build with no replacements, both client suites | Versioned public hosting APIs | Other SDKs |
| CAR-03 | encode_exact, exact_bytes, no_collision, separate, conflict, share and duplicate | TestInput and 360 Lean declaration comparisons in TestDeclarations | Product validators and least-privilege Hitch grants | Arbitrary external grant configurations |
| CAR-04 | Starting from opening can reach running | TestRollback checks a failed second Open and duplicate mounts | Products release internal acquisitions on failure | Process death midway through storage bootstrap |
| CAR-05 | denial and noMutation on an opaque update | deny, probe and scrape checks, post-denial reads | X.509 and product authorization | PKI issuance and live trust rotation |
| CAR-06 | bounded and noOvercommit for one capacity counter | records with a pending Pull and saturated watch pool, Ack and Search | Product admission and stream deadlines | Fleet-wide capacity and throughput |
| CAR-07 | noLateProbe, late, workerExit | TestDeadlineAndDrainDuringLastCheck, TestLeanTraces, GET and HEAD over private HTTP | Product readiness APIs honor cancellation | External monitoring behavior |
| CAR-08 | irreversible and afterDrain | TestSupervision, TestJoinedHandoff and TestListenerFailureDuringQuiesce cover cancellation, deadline, unexpected exit and a concurrent listener failure. TestCombined checks redelivery and switch-back | OS termination after a forced exit | Power loss and arbitrary network partitions |
| CAR-09 | workerExit, staleActivation and success | TestSharedBudget, TestPoolOwnershipAndReadiness, supervision, actual maintenance notification offsets and async projection counts | Product ownership of settlement and assignment | Arbitrary crash sequences |
| CAR-10 | separate, exact and unique | One principal, two Namespaces, four indexes, 16 query combinations and replacement of a serving replica | External discovery, stable configuration and shared storage | Production load balancers, Kubernetes scheduling and autoscaler capacity |
| CAR-11 | handoff_iff, afterFault, joinsCommute, normalHandoff and lossVisible | TestHandoffOracle, TestJoinedHandoff and checkHandoff in TestCombined | Whistle joins its work and Hitch fences old epochs | Timing during network partitions and arbitrary shutdown interleavings |
| CAR-12 | receiverFixed, serveNoConsumer, receiverHeadroom, receiverAccepted and receiverScale | TestReceiverOracle, TestWaitingReceiver and the Whistle handoff fixture with two Namespaces and three source partitions | Whistle registers exactly one aggregate task, Camp checks its reservation, Hitch bounds each physical stream | General transport liveness, end-to-end fairness and a fixed memory footprint for membership data |
| CAR-SCALE-01 | combinedBounds, combinedOrder | TestCombinedBudget, TestCombined, TestNineStores | Cost declarations | Total process memory bound |
| CAR-SCALE-02 | startupStrict, noReset | TestStartupBoundary, TestStartupRollback | Cooperative cancellation | Elapsed time of a stuck system call |
| CAR-SCALE-03 | handoff_iff, joinsCommute, afterFault | TestProductHandoff, TestHTTP2ResetBlocksHandoff, TestListenerCloseErrorJoinsAndCloses, TestNineStores, TestScopeQualification | Durable assignment fencing | Recovery SLA across clusters |
| CAR-SCALE-04 | receiverScale, combinedBounds | TestReceiverOracle, TestScopeQualification | Pinned Go toolchain for sampling | Fleet capacity |


TestCombined starts both standalone and shared configurations in sequence. After the shared writes, the fixture starts a second RPC replica, drains the original with an active Pull and watch, then reads from the survivor and acknowledges the redelivered event. The fixture inspects the Whistle source assignment on Hitch before and after shutdown. It requires an empty owner, zero lease, increased epoch and no cursor regression. Two worker processes then start in succession. The replacement must take ownership within eight seconds and deliver through the live RPC peer. Stopping it must clear the assignment again. The standalone clients subsequently read the shared writes. Node checks the write and delivery paths and reads through the surviving replica. See [Flint 72](https://github.com/anaregdesign/flint/issues/72) for a downstream deployment.

The [scale oracle](../formal/Scale.lean) produces 360 budget vectors, each tried in all six registration orders, and 60 startup vectors checked with a controlled clock. The nine-Store test provisions external routing and changes ownership with an operator identity. For a fixed local network, set `CARABINER_TEST_SUBNET` to an unused private /27.

The measurement mode also runs the real host in a test process. It includes product configuration, HTTP and mTLS in time from startup to first confirmed Whistle ACK. It verifies the durable transport cursor separately. One public Job partition and one private redrive partition contribute two scopes. The measurement captures active SDK reader stacks at the first ACK and samples Go heap and goroutines every 25 ms through shutdown. The heap includes the test client and observer. A shutdown follows the first confirmed position, so this measures neither time for every idle assignment to open nor the cost of releasing every possible lease. The 1 ns deadline run exits in a separate process. Its successor checks a live prior lease, a greater epoch and preserved progress. Fresh runs use separate Namespaces.

## Review procedure

[Receiver.lean](../formal/Receiver.lean) generates 432 cases with three roles, three membership sizes, two registration multiplicities and varying byte limits. TestReceiverOracle compares host registration and rollback with the real Camp pool in both registration orders. A test runtime supplies the task costs. TestWaitingReceiver holds the receiver with 1, 16 and 128 members under a single worker slot. It wakes another product, checks idle readiness and verifies join before close. These tests use controlled product registrations. TestCombined exercises the actual Whistle implementation with the same Topic and Group names under `flint` and `shop`. It checks the source leases after worker replacement, with one ordinary stream slot.

For the current scale tests see [Camp #9](https://github.com/anaregdesign/camp/issues/9), [Whistle #54](https://github.com/anaregdesign/whistle/issues/54), [Hitch #208](https://github.com/anaregdesign/hitch/issues/208), [Searchlight #23](https://github.com/anaregdesign/searchlight/issues/23), [Flashlight #148](https://github.com/anaregdesign/flashlight/issues/148) and [Flint #78](https://github.com/anaregdesign/flint/issues/78). Earlier product-level checks are recorded in [Camp #7](https://github.com/anaregdesign/camp/issues/7), [Whistle #51](https://github.com/anaregdesign/whistle/issues/51), [Hitch #199](https://github.com/anaregdesign/hitch/issues/199) and [Flint #76](https://github.com/anaregdesign/flint/issues/76).

[Handoff.lean](../formal/Handoff.lean) enumerates 64 combinations of planned stop, worker selection, pool failure, expiry, release failure and close failure after joining the RPC server and pool. [TestHandoffOracle](../internal/host/handoff_test.go) calls the shutdown path and compares invocation and exit status. TestJoinedHandoff separately uses a real pool with a controlled clock, including a worker that returns after the deadline. The Lean model treats completion observations as inputs. Go tests check the order of those observations.

TestSharedBudget uses a synthetic registration per product with one and ten Namespaces, four tasks per product and Namespace. It checks worker, stream, control, queue and byte limits, wakes all tasks again and verifies the idle reservations. This checks scheduling independently of the transport and product-specific costs.

TestScopeQualification samples its live stream footprint after observing the
durable cursor. A foreground ACK is not a connection barrier: the released Hitch
SDK joins a lost physical route before planning its replacement. The observation
therefore requires a positive physical witness within the original case context,
not an arbitrarily timed snapshot. Logical count must remain one and physical
count must never exceed nine in these samples; the final witness must have one
to nine physical readers and one Receiver. Host exit, including an apparently
live stale sample, missing readers until the deadline, a late positive sample
and either overbound fail. TestStreamFootprint
exercises these transitions in the default race suite; a single-snapshot mutation
must fail its rebind case. These samples do not prove continuous connectivity.

The kernel replays Host. The audit rejects missing named claims and nonstandard axioms. Trace.lean enumerates all 64 combinations of starting state, storage health, deadline validity, TLS verification, registration and failure during a check. TestLeanTraces compares readiness and actual HTTP dispatch with those expected outcomes. Declarations.lean checks accepted and rejected product declarations with and without prior owners, including collisions and length boundaries. TestDeclarations exercises the host validator against its output. The fixtures observe real operations independently. The [Namespace contract](namespace.md) adds positive and negative cases for CAR-01, CAR-03, CAR-09 and CAR-10. Camp verifies its scheduling model independently. Product tests cover their own resource budgets. A process budget does not establish fleet capacity or a bound on all open network connections. These comparisons cover the specified inputs and do not prove implementation equivalence for other inputs.

The English normative text is docs/contract.md including its glossary and references to the twelve host rules and four chart rules. The vocabulary classifies names and inflections, fixed identifiers and protocol literals, structural labels and ordinary prose. Prose supplies grammar and descriptions with no independent protocol meanings. The glossary identifies contract-specific meanings. The checker scans the full file and rejects vocabulary drift, missing usage references, duplicated terms and duplicated IDs. Negative tests inject a new word, a variant and duplicate definitions. Human review checks meanings and component boundaries. Setup examples, this evidence record and upstream product specifications have separate scopes.

## Helm chart

[Issue 15](https://github.com/anaregdesign/carabiner/issues/15) · [Contract](contract.md#car-ha-01) · [Runbook](../deploy/helm/README.md)

Run `bash scripts/verify.sh` with the pinned Lean toolchain, then
`python3 deploy/helm/check.py` and `python3 deploy/helm/check_flint.py`
with Helm 4.2.3 and PyYAML 6.0.3. Both checks accept an archive path.
Run `bash deploy/helm/kind-smoke.sh` for an isolated deployment with
kind 0.33.0 and Kubernetes 1.36.4. CI runs the proof audit, actual Helm
comparisons and kind deployment. GKE checks are manual.

| Rule | Proven in formal/Chart.lean | Tested | Assumed or unverified |
| --- | --- | --- | --- |
| CAR-HA-01 | accepted_iff, quorum_iff, singleLoss, initial, preserve, serialLosses, duplicateLoss, twoLosses and colocation | check.py checks both tiers' selectors and PDBs. kind-smoke.sh checks distinct nodes, loss of one serving replica and a held voter outage. | Healthy, distinct placements per tier and full recovery before each new loss. The proof counts survivors. No guarantee of election timing, storage progress, traffic continuity or zone recovery. |
| CAR-HA-02 | readinessOnly, restartIndependent and readinessRequired determine which probe can depend on workload readiness. No chart proof of TLS, IAM or Kubernetes policy. | check.py checks Secret mounts, grants, image references, all native probes and Service ports. kind-smoke.sh checks anonymous Pod health and denied operator Document access. | Trusted issuers, correct certificates and protected storage. CA compromise and automatic renewal remain outside the model. |
| CAR-HA-03 | jobs_iff, upgradeSafe and boundaries constrain the install decision. | kind-smoke.sh tests first install, upgrade without bootstrap permissions, rollback only to initialized revision 2 with matching image/settings, replacement, quorum, reuse of exact claims and data. | The operator must establish freshness, compatible manifests and recoverability. No claim about replay of an ambiguous initializer, rollback to a bootstrap revision or recovery from destroyed disks. |
| CAR-HA-04 | The executable decision functions produce ChartTrace.lean rows. | check.py compares all 24 combinations of six replica counts, both initialization choices and both Helm operations with helm template. It also corrupts a liveness path and an anti-affinity selector. check_flint.py exercises three renders and nine invalid inputs. | Python, the template engine and Kubernetes admission are outside Lean. Public availability and archive integrity require a separate release check. |

Chart 0.3.0 covers [Issue 19](https://github.com/anaregdesign/carabiner/issues/19).
Both profiles check that the API Pod has one service container and the
Store and API Pods use HTTP probes on a separate port. Rendering rejects
legacy probe values. Test certificates are issued for the API, application
and operator roles. No health credentials are used.

Chart 0.4.0 adds six independent Lean profile selections compared with actual
Helm renders, and two negative-control mutations of Flint's TTL worker settings.
To exercise a downloaded public package, pass its absolute path as
`CARABINER_SMOKE_CHART`. In compatible polling mode,
`CARABINER_SMOKE_PREVIOUS_CHART` accepts the previously published package:
the fixture retires its initialization before upgrading, checks paired
image/settings rollback and reads the retained data in both directions.
`CARABINER_SMOKE_EXPECTED_IMAGE` asserts the target's immutable image pin.
This option rejects cross-version events/disabled tests rather than silently
migrating a live Topic policy.

For 0.2.0 and later the Flint render checks require Document TTL on initialization, four
Push subscriptions with 65,535 continuations each, no periodic or assignment
ticks, and matching Store policies for four source and four redrive topics.
The generic profile omits both options. These offline checks cover deployment
settings only.

A separate isolated three-Store trial used the rendered product settings
with test certificates, matching coordinator grants and a local Google
metadata stub. The Flashlight initializer accepted both indexes and TTL.
The combined host reclaimed the expired test document and kept the two
controls. Two serving replicas then published and read back one synthetic
message per route across replicas. This trial did not exercise Google ID
tokens, live Worker delivery or Cloud Run networking.

### Historical qualification for chart 0.1.0

The 0.1.0 qualification used Carabiner v0.5.0 and Hitch Store v0.23.1.
A first trial exposed early API startup before index creation. An early
upgrade removed the ServiceAccount while a controller retained its name.
The chart now waits for successful Jobs, uses an authenticated catalog
read before initialization or reuse, and preserves a stable ServiceAccount.
The upgrade test checks that the account UID survives and bootstrap
permissions and token mounts disappear.

On GKE Autopilot 1.36.6 in Tokyo, tests included three zonal disks,
cross-replica reads, rejection of a probe-only client, and real writes
and acknowledgments with the catalog leader scaled down. The next leader
served a catalog lookup. Separate checks replaced an API Pod and reopened
all three retained claims. A Google CA Service leaf rotation changed the
serial seen over the internal TCP Service. The caller was a verification
Pod using the frontend IP and TLS hostname. These checks do not exercise
Cloud Run egress or private DNS resolution. See the release record for
the exact archive and test scope.

The optional Flint bindings were exercised with isolated Linux arm64
containers. Both replicas opened the two Flint indexes. Synthetic records
written through one replica were visible through both expiry queries.
Five source publications were looked up through both replicas. Swapped
client certificates were rejected. No live Worker, Google ID token,
wake request, user enrollment or outbound delivery was exercised.
