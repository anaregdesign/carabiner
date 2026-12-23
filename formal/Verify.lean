import Lean
import Host
import Chart

open Lean

-- Include private and generated proofs. Fail if a theorem gains a
-- dependency outside Lean's three standard logical assumptions.
run_cmd do
  let env ← getEnv
  let mods := #[`Host, `Chart]
  let allowed := #[`propext, `Classical.choice, `Quot.sound]
  for required in #[`Host.noOverlap, `Host.reuse_iff, `Host.freshCheck,
      `Host.hostReady_iff, `Host.poolLost, `Host.recovered, `Host.cachedDrain,
      `Host.irreversible, `Host.noLateProbe, `Host.exact, `Host.unique, `Host.bounded,
      `Host.denial, `Host.afterDrain, `Host.success, `Host.encode_exact, `Host.no_collision, `Host.exact_bytes,
      `Host.conflict, `Host.share, `Host.duplicate, `Host.staleActivation, `Host.separate, `Host.noOvercommit,
      `Host.workerExit, `Host.late, `Host.noMutation, `Host.positive, `Host.handoff_iff, `Host.afterFault, `Host.joinsCommute, `Host.normalHandoff, `Host.lossVisible, `Host.receiverFixed, `Host.serveNoConsumer, `Host.receiverHeadroom,
      `Host.receiverAccepted, `Host.receiverScale, `Host.combinedOrder, `Host.combinedBounds, `Host.startupStrict, `Host.noReset,
      `Chart.readinessOnly, `Chart.restartIndependent, `Chart.readinessRequired,
      `Chart.accepted_iff, `Chart.jobs_iff, `Chart.upgradeSafe, `Chart.boundaries, `Chart.quorum_iff,
      `Chart.survived, `Chart.singleLoss, `Chart.initial, `Chart.preserve, `Chart.serialLosses,
      `Chart.duplicateLoss, `Chart.recoveryExample, `Chart.twoLosses, `Chart.colocation,
      `Chart.parse_default, `Chart.parse_exact, `Chart.parse_unknown, `Chart.notifies_iff, `Chart.selected_iff,
      `Chart.disabledOmits, `Chart.pollingUnchanged, `Chart.eventsAdds, `Chart.receiversFit,
      `Chart.noJobsNoInitializers, `Chart.profileSelection,
      `Host.parseSubset, `Host.serveRejects, `Host.serveNoWork, `Host.workerNeedsList, `Host.workerNonempty,
      `Host.allWhistle, `Host.allSubset, `Host.allIdle, `Host.rosterOrder, `Host.rosterExact,
      `Host.rosterShortByte, `Host.rosterShortSlot, `Host.startsExact, `Host.rosterNotConcurrent,
      `Host.slotsBound, `Host.slotsFit, `Host.slotsIdle] do
    unless (env.find? required).any (·.isTheorem) do
      throwError "Missing theorem {required}"
    let some idx := env.getModuleIdxFor? required | throwError "Missing module for {required}"
    let source := env.allImportedModuleNames[idx.toNat]!
    unless mods.contains source && source == required.getPrefix do
      throwError "Unexpected module for {required}"
  let mut thms : Nat := 0
  for (name, info) in env.constants.toList do
    if let some index := env.getModuleIdxFor? name then
      if mods.contains env.allImportedModuleNames[index.toNat]! then
        if let .axiomInfo _ := info then
          throwError "Unexpected assumption {name}"
        for a in ← Lean.collectAxioms name do
          unless allowed.contains a do
            throwError "Declaration {name} depends on {a}"
        if info.isTheorem then thms := thms + 1
  logInfo m!"{mods.size} modules, {thms} checked theorem declarations."

-- Pin the handoff condition and the failure case independently of the
-- executable implementation used for the fixture.
example (s : Host.Stop) :
    Host.release s = true ↔ s.planned = true ∧ s.enabled = true ∧
      s.rpcDone = true ∧ s.poolDone = true ∧ s.failed = false ∧ s.expired = false :=
  Host.handoff_iff s

example (s : Host.Stop) (xs : List Host.Notice)
    (bad : s.failed = true ∨ s.expired = true) :
    Host.release (xs.foldl Host.record s) = false :=
  Host.afterFault s xs bad

-- Bind the model to the chart contract, independently of the trace runner.
example (n : Nat) (i u : Bool) :
    Chart.accepted n i u = true ↔ 2 ≤ n ∧ n ≤ 2147483647 ∧ (u = true → i = false) :=
  Chart.accepted_iff n i u

example (n : Nat) (i u : Bool) :
    Chart.jobs n i u = true ↔ 2 ≤ n ∧ n ≤ 2147483647 ∧ i = true ∧ u = false :=
  Chart.jobs_iff n i u

example (p : Chart.Placement) (n node : Nat)
    (h : p.stores.length = 3 ∧ p.stores.Nodup ∧ p.replicas.length = n ∧ p.replicas.Nodup)
    (size : 2 ≤ n) :
    (2 ≤ (Chart.lose p node).stores.length ∧ 1 ≤ (Chart.lose p node).replicas.length) ∧
      n - 1 ≤ (Chart.lose p node).replicas.length :=
  Chart.singleLoss p n node h size

example (p : Chart.Placement) (n : Nat) (i u : Bool) (events : List Chart.Event)
    (a : Chart.accepted n i u = true) (h : Chart.spread p n) (ok : Chart.serial n p events) :
    2 ≤ (events.foldl Chart.step p).stores.length ∧ 1 ≤ (events.foldl Chart.step p).replicas.length :=
  Chart.serialLosses p n i u events a h ok


example (p : Host.Phase) (checks : List Bool) (hasPool active timely : Bool) :
    Host.hostReady p checks hasPool active timely = true ↔
      p = .running ∧ (∀ result ∈ checks, result = true) ∧
      (hasPool = true → active = true) ∧ timely = true :=
  Host.hostReady_iff p checks hasPool active timely

-- CAR-WORK-04. Bind the mode decisions to the chart contract.
example : Chart.parseMode none = some .polling := Chart.parse_default

example (s : String) (a : s ≠ "polling") (b : s ≠ "events") (c : s ≠ "disabled") :
    Chart.parseMode (some s) = none :=
  Chart.parse_unknown s a b c

example (m : Chart.Mode) : Chart.notifies m = true ↔ m = .events := Chart.notifies_iff m

example (m : Chart.Mode) : 1 ≤ Chart.receivers m ∧ Chart.receivers m ≤ 2 := Chart.receiversFit m

-- CAR-WORK-01/05. Pin the role matrix and the capacity rules independently of the runners.
example (l selected : List Host.Name) : Host.selectWorkers .serve (some l) selected = none :=
  Host.serveRejects l selected

example (selected : List Host.Name) : Host.selectWorkers .worker none selected = none :=
  Host.workerNeedsList selected

example (limit : Nat) (a b : List Nat) (largest cap : Nat) (p : a.Perm b) :
    Host.roster limit a largest cap = Host.roster limit b largest cap :=
  Host.rosterOrder limit a b largest cap p
