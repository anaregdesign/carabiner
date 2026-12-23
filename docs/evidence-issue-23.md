# Evidence for Issue 23 (interim)

[Issue 23](https://github.com/anaregdesign/carabiner/issues/23) is **open**. This record states what ran at each revision. It is not a release record. Nothing below is pushed, tagged, published or released. Update it at the final revision.

Toolchains: Go 1.26.11 (`GOTOOLCHAIN=go1.26.11 GOWORK=off`), Lean 4.36.0, Camp v0.4.0, Helm 4.2.3, kind 0.33.0. Baseline: main `2d202dfad6541c4704fad5906f777235d8ba618f` (v0.7.0 code, chart 0.3.0). Current product modules: flashlight server v0.22.0 and direct v0.18.0, whistle server v0.17.0 and direct v0.15.0, searchlight server v0.10.1 and direct v0.9.0, hitch sdk v0.18.0.

Code revisions below are local to `piroyoung-carabiner-worker-integration`.

## Status by stage

| Stage | State |
| --- | --- |
| Locally implemented | CAR-WORK-04 chart modes, CAR-WORK-01/05 host role matrix, capacity tests and Lean model |
| Integrated | Whistle server v0.17.0 and direct v0.15.0 are pinned locally; Flashlight CAR-WORK-02 remains pending |
| Released | Nothing. No image tag, chart tag or digest |
| Publicly verified | Nothing |

## Whistle integration following `0bdb940`

Whistle's released hosting `RegisterWorkers` receives the host's configured Worker limit unchanged. The host obtains a metrics handler before registration only for a serving runtime. The following results were observed on the Whistle integration changes, with Flashlight still at its baseline versions:

| Check | Command | Result |
| --- | --- | --- |
| Forwarding and role readiness | `go test ./internal/host -run 'TestWhistleWorkersForwarded\|TestReceiverOracle\|TestMetricsBeforeRegistration\|TestProbeOracle' -count=1` | pass; forwarding covers Worker limits 1, 2 and 7 in serve, worker and all roles |
| Module integrity | `go mod tidy -diff`, `go mod verify`, `go vet ./...` | pass |
| Race suite excluding known red inventory | `go test -race -count=1 -skip '^TestAutonomousInventory$' ./...` | pass; this is not a full race-suite pass |
| Autonomous inventory | `go test ./internal/host -run '^TestAutonomousInventory$' -count=1` | fail: the same six Flashlight autonomous constructs remain |
| Real-binary shared fixture | `CHECK_SUBNET=10.222.172.0/24 bash integration/run.sh shared` | budget, namespaces, both role cases and events-policy pass; serve-no-work fails because Flashlight reclaims an expired Document |

## Earlier results at `587d1a1` and `0bdb940`

| Check | Command | Result |
| --- | --- | --- |
| Format, modules | `gofmt -l cmd internal integration deploy/helm/smoke`, `go mod tidy -diff`, `go mod verify`, `go vet ./...`, no `replace` | pass |
| Formal audit | `bash scripts/verify.sh` | pass, 2 modules, 294 checked theorem declarations, 76 glossary terms |
| Role matrix | `TestWorkerSelection` against `internal/host/testdata/roles.txt` | pass, 252 Lean rows |
| Capacity | `TestReceiverSlots`, `TestConcurrentCapacity`, `TestOneWorkerIdleReaders`, `TestQueueOverflowRunsOnce`, `TestFailuresAndForeground` | pass |
| Zero host work | `TestNoWorkOutsideSelection` | pass, every accepted role row, one virtual hour per phase |
| Scrape order | `TestMetricsBeforeRegistration` | pass |
| Imports | `TestProductionImports` | pass |
| Chart | `helm lint --strict`, `deploy/helm/check.py`, `deploy/helm/check_flint.py` | pass, 24 Lean/Helm cases, 12 Searchlight mode cases, 13 rejections, 4 mutations |
| kind smoke | `CARABINER_SMOKE_MODE=polling`, `events`, `disabled bash deploy/helm/kind-smoke.sh` | pass for each mode with the v0.7.0 digest. This is not evidence for the new runtime |
| Nine Stores | `CARABINER_TEST_SUBNET=10.222.171.0/24 bash scripts/scale-host.sh` | pass. `CARABINER_MEASURE=1` has not been run |
| Real-binary roles | `integration/run.sh shared`, cases `roles-rejected` and `roles-accepted` | pass. 205 rejected Lean rows plus a worker listener rejection exit before any product opens. 7 accepted rows start for real and open and register only the selected products. A role with no selected work registers nothing |
| Events policy | `integration/run.sh shared`, case `events-policy` | pass. The initializer returns `permission_denied` and the host fails during open without binding |

## Searchlight owning evidence and separate host checks

The Searchlight owner supplied `searchlight-maintenance-evidence.json` and `searchlight-maintenance-evidence.zip` in session `a983cbdb-4e4e-43d9-a6b0-03cb8efe2359/files`. The archive SHA-256 is `e06ae9fc1efa7212fb57d0b0e103f0025d193673ef031942b25e6708a11ffd55`. Its `searchlight-maintenance-harness.bundle` SHA-256 is `109bd4ba9c22425fab284cad43e38d94466b56f49f8a227262c8858eda4dad5c`; the bundle requires the published server commit `f2f1829eac0b8f38608393a30f83f357818b0cdf`. Test harness commit `9bdb2e03cb8b89594bc0178e4ce784e5cb6639e9` is not published. Its production Direct code is unchanged from v0.9.0, commit `49ddc5b333caf82f368d6046fc2b69d27ee02695`.

The owner's `GOTOOLCHAIN=go1.26.11 bash scripts/check-maintenance.sh` and `SEARCHLIGHT_TEST_SUBNET=10.245.23.0/24 GOTOOLCHAIN=go1.26.11 bash scripts/check-receiver.sh` passed at the harness revision; the latter **omits** `SEARCHLIGHT_TEST_VERSION` to run the new tests. The manifest and archive retain the commands, logs, checksums, assumptions and rejected mutations. This is separate product-side evidence, not a released Carabiner binary check.

The owning live fixture observed actual Steps and Hitch logical `BatchGet`/`Scan` calls over 30.001 seconds of virtual clock, including startup; each entry below is both the BatchGet total and the Scan total:

| Runtime pools | Namespaces | Polling | Events |
| --- | --- | --- | --- |
| 1 | 1 | 31 | 2 |
| 2 | 1 | 62 | 4 |
| 1 | 10 | 310 | 20 |
| 2 | 10 | 620 | 40 |

These are **two pools in one OS process**, not two Carabiner processes. They observe 31 versus 2 passes per target; zero actual maintenance before Pool.Run and after join; and zero idle Workers held. Assignment traffic is excluded from that matrix, no probes were sent, and Hitch transport/replication is not counted. The instantaneous test adapter makes real I/O consume zero scheduler-clock time; the result is not a real-latency measurement. An index with notifications disabled is polling, not a disabled product.

The owning queued `aba` test observed one ACK attempt at 24 seconds minus 1 ns, none at equality or plus 1 ns, and none for stale assignment or partial transient/terminal failure; the callbacks are not themselves a native Hitch ACK. A negative-control 1 ns budget increase made equality fail as intended. Separate live tests observed a native ACK after 30 real idle seconds, zero repeated assignment opens/inspections in that sample and progress on eight other Namespaces while one Worker was held. Missed-event compaction used real writes and a withheld receiver; expiry was injected at the owning dispatcher seam, not caused by live retention expiration. Details and limits are in the manifest.

For Carabiner, `CHECK_SUBNET=10.222.173.0/24 CARABINER_TEST_CASE=searchlight-host bash integration/run.sh shared` was run with the pinned Go toolchain and the host executable built from `421da36`. The fixture code is in the commit containing this record. Two runs using distinct per-process Consumer IDs passed all polling/events × 1/10 Namespace × 1/2 **actual worker-process** combinations. Each row used a separate serving process, wrote eight runs per index and observed compaction through the serving process's public `searchlight_runs` gauge; each events row also observed a subsequent Write reach the native Group ACK in every Namespace. Separate role checks observed no compaction during 2.2-second windows in serve-only, product-disabled, and unselected-worker configurations, followed by selected-worker compaction and no compaction during a 2.2-second window after worker join. These are bounded state observations, **not proof of zero reads or zero task executions**. Metrics scrapes, Search and Describe requests, readiness probes, and test-side `Inspect` are observer traffic; assignment, streams, SDK retries and transport calls were not counted. Timing is wall-clock and does not establish a deadline; some two-process events rows took roughly 30 seconds to settle ACKs.

The first host ACK runs reused Consumer IDs across sequential cases and observed `maintenance assignment release unconfirmed` after join in both ten-Namespace events rows; a repeat failed in the two-process row. Their logs are `searchlight-host-matrix-ack.log` (SHA-256 `e0894d5dce8807363934f0a5cf80a57eab001be1d0e9330a8c628b8bdbef03b6`) and `searchlight-host-matrix-repeat.log` (`ca8a18538af5b6cfa6992912345ab923f9f9c0069b1acd73c6b6734d3ad591ca`) in this session's `files` directory. Successful unique-ID host logs are `searchlight-host-matrix-unique.log` (`d29013903f984f2543c5bf85c2f656fa0d22e88afeaf25af7d1770be357d0dcb`) and `searchlight-host-matrix-unique-repeat.log` (`09772096f877d0d6ab8471f49665c197671316be9dc848c8aa8aa09b0f570ae6`). **The owner also reproduced the failure with a unique Consumer** on the three-Store fixture and observed native `unavailable: assignment operation failed`; reuse is not established as its cause. The host quiesces and joins before calling public `ReleaseAssignments` and closes the client afterwards; unconfirmed release remains a failing shutdown, not a success or a retry in the host.

An unpublished Searchlight Direct fix at commit `fb666902746ded40e35df4dea6b35cc9beead3ff` was separately tested in the host using a temporary modfile replacing Direct only; Server remained v0.10.1. The Linux host executable SHA-256 was `e50940cb945876e12b54c64a089240b7684ea4c71cf567cf4efe0e2440f8548f`; its Direct `receiver.go` matched the candidate commit with SHA-256 `2d5512b98cf2d1f8d92abd82fdd2cbf33a0079f5d80ee323254b228819c2111c`. Two complete host matrix runs passed, including ACK and shutdown (`searchlight-host-candidate-1.log` SHA-256 `de1b6b054e959e4dedeaa4a8430bd784dc0bdba0643991d5a422c5a1295e934f`, and `searchlight-host-candidate-2.log` `e7e824515e040305f9fabf67a14f7e860794a9950a15341084145185a6969b82`). These are bounded candidate results, not evidence that the fix is published or that every transient release failure is resolved. No replacement was added to the repository manifests.

At this fixture revision, `helm lint --strict deploy/helm/carabiner`, `python3 deploy/helm/check.py` and `python3 deploy/helm/check_flint.py` passed. The checks include polling/events/disabled fresh, upgrade and reuse renders for the application and Flint profiles, not a live upgrade or a candidate image.

## Red by design

| Check | Reason |
| --- | --- |
| `TestAutonomousInventory` | Reports six Flashlight sites outside the worker pool: `governor.New`, `Gate.monitor`, `PublishApplyLatency`, `applyWindow.publish` and the `startTTL` goroutine and timer. A static audit cannot prove that nothing runs |
| `integration/run.sh shared`, case `serve-no-work` | A serve replica reclaims an expired Document |

Both turn green only after the Flashlight release moves these loops into the pool.

## Not run or not verified

* `go test -race -count=1 ./...` is red because of the inventory test above. Every other package passes.
* `bash integration/run.sh both`, `CARABINER_MEASURE=1 bash scripts/scale-host.sh` and a candidate image smoke have not run.
* Host-level actual maintenance-pass and `BatchGet`/`Scan` counts, zero actual reads/tasks for disabled and unselected work, and separately measured probe, assignment, transport and stream traffic. The owning virtual-clock results and host compaction observations above do not establish these counts.
* A released Searchlight fix and host verification of its published dependency closure; the intermittent assignment-release failure is not dismissed by passing runs.
* Flashlight governor refresh Task and the final cost vectors. Provisional costs are TTL 17 MiB, static projection (4 + BatchKeys) MiB plus 256 KiB, managed Receiver 2 MiB. Two 8 MiB Receivers plus the TTL Task already need 33 MiB for the roster.
* Flint compatibility with a candidate runtime.

## Boundaries

**Proven** by Lean: role selection, Receiver slot count, roster fit and the concurrent byte boundary, chart mode selection and omissions. **Tested** by the rows above. **Assumed**: product Steps terminate and observe cancellation, Camp schedules fairly. **Unverified**: everything in the previous section.
