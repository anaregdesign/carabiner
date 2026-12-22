import Lean
import Host

open Lean

-- Include private and generated proofs. Fail if a theorem gains a
-- dependency outside Lean's three standard logical assumptions.
run_cmd do
  let env ← getEnv
  let mods := #[`Host]
  let allowed := #[`propext, `Classical.choice, `Quot.sound]
  for required in #[`Host.irreversible, `Host.noLateProbe, `Host.exact, `Host.unique, `Host.bounded,
      `Host.denial, `Host.afterDrain, `Host.success, `Host.encode_exact, `Host.no_collision, `Host.exact_bytes,
      `Host.conflict, `Host.share, `Host.duplicate, `Host.staleActivation, `Host.separate, `Host.noOvercommit,
      `Host.workerExit, `Host.late, `Host.noMutation, `Host.positive, `Host.handoff_iff, `Host.afterFault, `Host.joinsCommute, `Host.normalHandoff, `Host.lossVisible, `Host.receiverFixed, `Host.serveNoConsumer, `Host.receiverHeadroom,
      `Host.receiverAccepted, `Host.receiverScale, `Host.combinedOrder, `Host.combinedBounds, `Host.startupStrict, `Host.noReset] do
    unless (env.find? required).any (·.isTheorem) do
      throwError "Missing host theorem {required}"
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
