# Evidence for Issue 23 (interim)

[Issue 23](https://github.com/anaregdesign/carabiner/issues/23) is **open**. This record states what ran at each revision. It is not a release record. Nothing below is pushed, tagged, published or released. Update it at the final revision.

Toolchains: Go 1.26.11 (`GOTOOLCHAIN=go1.26.11 GOWORK=off`), Lean 4.36.0, Camp v0.4.0, Helm 4.2.3, kind 0.33.0. Baseline: main `2d202dfad6541c4704fad5906f777235d8ba618f` (v0.7.0 code, chart 0.3.0). Current product modules: flashlight server v0.22.0 and direct v0.18.0, whistle server v0.17.0 and direct v0.15.0, searchlight server v0.10.2 and direct v0.9.1, hitch sdk v0.18.0.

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
| Nine Stores | `CARABINER_TEST_SUBNET=10.222.171.0/24 bash scripts/scale-host.sh` | pass |
| Measured nine Stores | `GOTOOLCHAIN=go1.26.11 GOWORK=off CARABINER_TEST_SUBNET=10.222.174.0/24 CARABINER_MEASURE=1 bash scripts/scale-host.sh` | pass at `b306f85` with published Whistle dependencies. The 8192-scope case reported one Receiver, one logical and nine physical streams, 48,593,552 bytes sampled heap peak and 1.595 s shutdown. The 1 ns deadline correctly returned an unconfirmed release; the replacement waited for the live lease. Log SHA-256 `2303f27a5c41f96fd3de1328c352c5b14aa53093c2bfce5a4d4f488d08125ceb` |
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

Direct v0.9.1 and Server v0.10.2 are now selected in `go.mod` without replacements. With those published module tags, `go mod tidy -diff` and `go mod verify` passed, and the uninstrumented Linux host at source `b306f85` plus those module changes passed the complete role and polling/events × 1/10 Namespace × 1/2 process host matrix, including native ACK and confirmed shutdown. Binary SHA-256: `60cfff2eb60e35856e8c86755470601bbad26c585f35120248e9e61be303fbf9`; log SHA-256: `153869713752f026a019d4ee1b8fa0b82dada8459c566841421122773a6525cd`. Direct's release and [Server's release workflow](https://github.com/anaregdesign/searchlight/actions/runs/51260600635) succeeded; the Server image digest is `sha256:fd0bcfbbbc7a75468e049d1b288e9b547afffd46fc19a6cedac688e2ade77f57`. These bounded runs do not prove every possible release failure has been eliminated.

At this fixture revision, `helm lint --strict deploy/helm/carabiner`, `python3 deploy/helm/check.py` and `python3 deploy/helm/check_flint.py` passed. The checks include polling/events/disabled fresh, upgrade and reuse renders for the application and Flint profiles, not a live upgrade or a candidate image.

### Instrumented real-process observation

At `b306f85`, a separate test-only source overlay on a verified copy of Direct v0.9.0 and the host recorded actual Searchlight Step and `Maintain` starts/completions, logical Store calls, receiver/watch activity, `InspectMany`, and host pool entry/return. Server remained v0.10.1. A temporary modfile selected the copied source; no module cache or repository manifest was modified for this observation. The Linux executable SHA-256 was `2193ab692fb296a368f597106624a55832f9a08e9f86fb92da4dc76ff789cbc2`. Original file hashes, the overlay and fixture diffs, temporary modfile, analyzer and full records are in this session's `files/searchlight-observation`; `run.log` SHA-256 is `1cc6cc50329b1b3e201ae9bc9a8810fa38ed478141fb4823fef62574afb26802`, and `results.json` SHA-256 is `451abf25832f6c5648ea341daa9ffc98b3dbf0a540d9c9c32bc795842b5bec44`.

The isolated three-Store fixture passed serve-only, product-disabled and unselected-worker roles, and the 1/2 actual worker-process by 1/10 Namespace matrix. No Searchlight Step, maintenance pass, or maintenance-attributed logical read occurred in those role samples, before pool entry, or between pool return and process exit. Startup/foreground logical reads were recorded separately; this is not a claim that startup or probes perform no reads. Each events process held one observed receiver/watch; `InspectMany` was separately recorded. Raw transport and physical streams were not counted. Observer writes and context labels add overhead, and the instrumented binary is not the unmodified released binary.

The following are **wall-clock sample** counts after all workers became ready; they exclude startup passes and cover 30.001–30.016 seconds. Each pass in these idle samples issued one logical BatchGet and one Scan, so each table entry is also the corresponding count for either operation.

| Worker processes | Namespaces | Polling | Events |
| --- | --- | --- | --- |
| 1 | 1 | 29 | 1 |
| 2 | 1 | 58 | 2 |
| 1 | 10 | 290 | 10 |
| 2 | 10 | 580 | 20 |

Across each entire process lifetime, including startup, the observed counts were 30 polling versus 2 events passes per target. These wall-clock results are not the owning virtual-clock 31/2 oracle, an ACK test, a fleet or latency claim, or evidence for other products. The check must be repeated with final released dependencies.

The same observer was then rebuilt with the tagged Direct v0.9.1 source and Server v0.10.2. The copied Direct source matched its module-cache contents; the receiver source SHA-256 was `2d5512b98cf2d1f8d92abd82fdd2cbf33a0079f5d80ee323254b228819c2111c`. All role and process-matrix cases passed again, with the same counts as the table in samples of 30.002–30.171 seconds. Executable SHA-256 `e3b6ef7ca2ea4511e1075a68c0abb9d28acfcdd9e68568cfaafd6e8aff84811c`, log `e269bf0b50a9940b46d4696045814ee4b98a682bf417355cd25f7f014bcc3574`, results `d16af980f11b82920bcca2949da9ab5d9f4de96f56710a1539f007d363b0e159`, and overlay diff `ed4b4434c2cf3c79fb81a9d8bc31a5e211981c855ad9a186ceea84ef3e3ce956` are retained in `files/searchlight-observation-published`. The analyzer checks that all tagged Steps and logical Store calls fall between pool entry and return and that every recorded start has a completion. Run the fixture with `GOTOOLCHAIN=go1.26.11 GOWORK=off CHECK_SUBNET=10.222.177.0/24 CARABINER_BINARY="$N/carabiner-observed" CARABINER_TEST_CLIENTS="$N/clients" OBSERVE_ONLY=1 bash integration/run.sh shared` from `$N/carabiner`, where `$N` is that session directory. This is still an instrumented binary and must be repeated at the final full dependency revision.

### Unreleased Flashlight candidate

The host was also prototyped in an isolated workspace against Flashlight source `eb82a8c01ddcaa64b881949ee15ca3caf24194a0`, not a released module. Its source archive SHA-256 is `0f0b228c8cd8416dc15f5f1f94d6e11bd7cfa9adb5cbb7b286d45d3d54a1e8b6`; the candidate host patch SHA-256 is `b6b2f33a9425a5008be1e69d373dbc09167186f107e30e49413038588b31ffb6`. The Linux candidate binary was `9175b48adc153ef0889a27d7cead475426604fd50d27175124b11d75913477d5`. Focused host role, scheduling, capacity and lifecycle tests passed; the isolated three-Store `TestFlashlightCandidate` passed a six-second serve-only TTL observation, worker-only TTL reclamation, and combined TTL plus static projection while foreground RPCs and both other products progressed. Log SHA-256 `599dc60693fe80a7cacc6391ce4b5e0e4753501955b0db500400b8a90fbf530a` and source/fixture patches are in `files/flashlight-eb82`. This does not qualify the publisher, managed projection, full reservation matrix, zero-work operation counts or release.

The owner reports that `eb82a8c` fixes and tests the previously red oversize-subdivision progress path. That revision had a publisher bug requiring a duplicate `WORKER_` output; the owner corrected it in unreleased `bb263d55a6ea93a7a0d478812d55a28633d83c50`. With that exact source, the host fixture passed the same TTL and projection checks and wrote a valid Apply-latency sample with serving output alone. It also rejected publisher output in serve-without-worker, worker-only and conflicting-output configurations before binding. Actual TTL-only registration with the Whistle and Searchlight Receivers accepted exactly 34,603,008 bytes and rejected 34,603,007 bytes, for all six product registration orders and 1/10 Searchlight Namespaces. This is a 33 MiB roster-fit check, not the separate concurrent-reservation boundary.

The `bb263d55` source archive SHA-256 is `9b6b475a571d5728f60526b7bdae727b45ef3c31accc7d144a40adad854aff56`; Linux candidate binary `c3fef6792f8a83bd96c14a700b90ef9017d0f4e99a652dc1550dc0ad0ddd9e8d`; host log `4f62e845130f7b3c696e6cd9fa012506694f8c69c8ac488ce7e1d01b717bccc7`; host patch `d0608df418b38907eab5b474b09f8aadbd98fc0954723a5025bd8ddb908bcb44`; and fixture patch `72bd46eaae33bad58df51636d5ff4038914ac6ed3ea7107dce5a84339ccafa3c`. These are stored in `files/flashlight-bb263`, with a temporary local Go workspace. The publisher, cost and TTL checks must be repeated with released dependencies. Gateway/scale and final integrated CI remain separate release gates.

An extended isolated fixture using the same binary and source rejected a single Receiver slot for Whistle plus Searchlight, across all six product registration orders and 1/10 Searchlight Namespaces. It again accepted the 33 MiB roster and rejected one byte less, checking the specific Receiver or roster-fit error before bind. A separate managed-projection fixture registered Whistle, Searchlight and Flashlight Receivers: the default limit of two failed with an unschedulable Receiver, and explicit limit three started and joined successfully. This confirms registration capacity, not managed projection delivery or recovery. The run used `GOTOOLCHAIN=go1.26.11 GOWORK="$C/go.work" CHECK_SUBNET=10.222.181.0/24 CARABINER_BINARY="$C/carabiner-candidate" CARABINER_TEST_CLIENTS="$C/clients" CARABINER_TEST_CASE=flashlight-candidate bash integration/run.sh shared` from `$C/carabiner`, with `$C` set to the session's `files/flashlight-bb263`. Log SHA-256 `cebc4ecd4d213097d4bfbfb7d184fcce59ab439be1aa3d6f0caacca4275991cb`; the exact test file SHA-256 is `cd53c27233c60e96f5d0eba96540fd0e5975b2d4a4e12eb064f38170c447a9ad`. Repeat at the final released revision.

For a narrower actual-operation check, a test-only source overlay wrapped valid Camp task Steps and recorded Flashlight TTL passes and logical Scan/BatchGetKeys, static projection Inspect/receive/reconciliation, managed watch, governor sample/refresh/file operations, publisher writes, and host pool entry/return. It used the same `bb263d55` source, a copied Camp v0.4.0, Go workspace and the same Searchlight releases; it did not alter repository manifests or the module cache. In separate approximately two-second serve, disabled and unselected-role samples, no Flashlight Step or instrumented product operation was recorded. Across 21 launched processes, the analyzer found matching starts and completions for every logged Camp task, all between pool entry and return. A positive combined-role process recorded five TTL Scans, one projection reconciliation and one publisher write. These are bounded wall-clock observations from an **instrumented candidate**, not proof of uninstrumented binary behavior, complete I/O or transport counts, or fleet performance.

The selected feedback-file worker performed one Stat, Open and Read in `governor.New` and a projection Inspect during synchronous startup **before** pool entry. These are startup validation, not autonomous pool Steps; an unconditional claim of zero pre-pool file reads would be false. The sample did not trigger a later governor refresh read. Assignment, probes, foreground I/O, retries and raw transport were not completely counted. A first observation run failed its combined projection check after a different projection consumer had run earlier; it also had two role-fixture TLS failures. Correcting TLS and moving the separate feedback consumer after the combined case yielded a passing run, but does not establish the projection failure's cause. Failed log SHA-256 `c8da09098dddc7cf0c0d224207b9f27a83b7d996f05c64a317c87c6bb41c33f4`; passing log `38c7502c28937359fcf22a2bdb24224493a00f78979cb4d9d3b86db32f57e41f`; results `fb68a002426fa9fd3e75fe1034d96ed8cb87e414435318539f04ce991f36f611`; instrumented binary `3e7e9c89fb50c9f95f7e2c7d6e4ef1a3f0e10d8add7ce9171f281b9306d978c3`; observer patch `b199863911cfa518c4f1d65fe27b7348c22a94d9ac098dafe37c29b231d8c789`; original source hash list `4c7df2472b4f2f82321c792f3526de034431e7c82d3ce39c26b1094f6403f3fd`. Observer, analyzer and logs are in `files/flashlight-bb263/observation`. Repeat and expand at final released source.

A subsequent instrumented run added a real foreground write after the feedback sample aged past one second. Projection reached the expected count; the worker recorded one initial and one pool-scheduled feedback Stat/Open/Read, one `governor_refresh_sample` and two reconciliation attempts, all refresh/reconciliation activity between pool entry and return. The serve/disabled/unselected checks and matching Step checks passed again across 23 launched processes. Log SHA-256 `293d2f6b93e23c2827220b1edba1c94cf914d7eb01a84b09a4bfd06b1b9cdcfc`, results `9127b4e2b457ad806b09deb75418f7ea4836267b8c77418c03743ac7ac19ab40`, final analyzer `6cb99a2c67aa3022c0ebb0204c6c2239744c7ef6e37a35e6049eca1262b0bc19`, and additional fixture patch `1b286ffc8af841418bcfc09e682567f04df72da10ee8f9cd042566244228a428`. This does not resolve the earlier projection failure or replace final-release qualification.

An additional instrumented TTL-only matrix used one or two real worker processes and one or ten initialized Flashlight Namespaces. Each process scanned every selected Namespace, and every recorded TTL pass, Scan and Camp Step started and completed between pool entry and return. In approximately three-second one-Namespace samples each process made three Scans; in approximately thirteen-second ten-Namespace samples each made thirteen Scans, distributed 2/2/2/1/1/1/1/1/1/1 across the ten Namespaces. These counts include process startup and are wall-clock observations, not the virtual Searchlight 30.001-second oracle or a throughput claim. The disposable fixture added only test Keyspace grants. Log SHA-256 `b72ba5a9a5129822807b2beacf94599ede300b375fe04218ba03972abcfc0210`, results `0575e36a1f446c4efbee0c4cc738b9f020c855d27a1a90d0e3a280e26774bc34`, analyzer `c7579a5cc2d2ebd9e5f2f8d78faa46b0daf4125814e3667fe437b896cfc55574`, binary `9bea4631b629e051e149a3c6e3df4f57593465fd26b4413801519ac3873bca38`, matrix test `6bce68695b91555cd5de9084a2025a7b4156d997a094c9486eacb49e706d1e2f`, and fixture script patch `ebf1971596cc7beb7799eac65fc5ca759eed06a9ef6aac0ebda05421bdf37ac4`. Repeat on final released dependencies; this does not cover ten-Namespace projection, transport or assignment traffic.

Repeating the earlier order with an additional diagnostic log reproduced the failure: a static projection Consumer `observer` ran for about two seconds and exited normally; after approximately ten seconds of other fixture work, Consumer `projector` started and foreground writes succeeded, but the projected count remained zero for the 12-second assertion window. The projection task retried with `document update time does not match`; a later same-Consumer fixture eventually progressed. Whether this is an expected lease fence or an incorrect handoff is not established, so this is a qualification blocker rather than a claimed product defect or pass. Diagnostic log SHA-256 `e88a7cab785cbb5fb0328b59dc1436f6370164834e9b8158d9d17b45c4e37a40`, binary `d3d92a17961644aa5e74184471610263eb1b83933f5aa222cf70c7be88cbc3a5`, modified observer source `35cb6be55b8735b0f17235fa49c131606196cb52f4b76b1b60f6f2d3737b43d1`, fixture patch `7f65d80df7fec10cc1dd7e05f902710b3ce9843498a2a93b6e607a276b681728`.

## Red by design

| Check | Reason |
| --- | --- |
| `TestAutonomousInventory` | Reports six Flashlight sites outside the worker pool: `governor.New`, `Gate.monitor`, `PublishApplyLatency`, `applyWindow.publish` and the `startTTL` goroutine and timer. A static audit cannot prove that nothing runs |
| `integration/run.sh shared`, case `serve-no-work` | A serve replica reclaims an expired Document |

Both turn green only after the Flashlight release moves these loops into the pool.

## Not run or not verified

* `go test -race -count=1 ./...` is red because of the inventory test above. Every other package passes.
* `bash integration/run.sh both` and a candidate image smoke have not run. The measured scale run above must be repeated at the final released dependency revision.
* Final-revision instrumented Searchlight observation; actual autonomous reads/tasks for other products; and separately measured probe, complete assignment, transport and physical stream traffic. The bounded Searchlight observations above do not establish these counts.
* Final-revision Searchlight requalification; the intermittent assignment-release failure is not dismissed solely by passing runs.
* Flashlight's unreleased candidate declares a governor refresh Task (1 Control, 1 MiB) and additional worker costs, but those vectors and their release integration remain unqualified. Two 8 MiB Receivers plus the TTL Task's 17 MiB need 33 MiB for the roster.
* Flint compatibility with a candidate runtime.

## Boundaries

**Proven** by Lean: role selection, Receiver slot count, roster fit and the concurrent byte boundary, chart mode selection and omissions. **Tested** by the rows above. **Assumed**: product Steps terminate and observe cancellation, Camp schedules fairly. **Unverified**: everything in the previous section.
