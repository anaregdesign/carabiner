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

## Red by design

| Check | Reason |
| --- | --- |
| `TestAutonomousInventory` | Reports six Flashlight sites outside the worker pool: `governor.New`, `Gate.monitor`, `PublishApplyLatency`, `applyWindow.publish` and the `startTTL` goroutine and timer. A static audit cannot prove that nothing runs |
| `integration/run.sh shared`, case `serve-no-work` | A serve replica reclaims an expired Document |

Both turn green only after the Flashlight release moves these loops into the pool.

## Not run or not verified

* `go test -race -count=1 ./...` is red because of the inventory test above. Every other package passes.
* `bash integration/run.sh both`, `CARABINER_MEASURE=1 bash scripts/scale-host.sh` and a candidate image smoke have not run.
* The 31, 2 and 0 pass counts, the events and polling `BatchGet` and `Scan` comparison, the 24 s ACK boundary, partial failure and offset expiry cases, one and two process scaling, one and ten Namespace call scaling and the separate counts of probes, assignment traffic and idle streams. They need Searchlight evidence from its owner and are not asserted here.
* Flashlight governor refresh Task and the final cost vectors. Provisional costs are TTL 17 MiB, static projection (4 + BatchKeys) MiB plus 256 KiB, managed Receiver 2 MiB. Two 8 MiB Receivers plus the TTL Task already need 33 MiB for the roster.
* Flint compatibility with a candidate runtime.

## Boundaries

**Proven** by Lean: role selection, Receiver slot count, roster fit and the concurrent byte boundary, chart mode selection and omissions. **Tested** by the rows above. **Assumed**: product Steps terminate and observe cancellation, Camp schedules fairly. **Unverified**: everything in the previous section.
