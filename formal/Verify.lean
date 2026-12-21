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
      `Host.workerExit, `Host.late, `Host.noMutation, `Host.positive] do
    unless (env.find? required).any (·.isTheorem) do
      throwError "Missing host theorem {required}"
  let mut thms : Nat := 0
  for (name, info) in env.constants.toList do
    if let some index := env.getModuleIdxFor? name then
      if mods.contains env.allImportedModuleNames[index.toNat]! then
        if let .axiomInfo _ := info then
          throwError "Unexpected assumption {name}"
        if let .thmInfo _ := info then
          for a in ← Lean.collectAxioms name do
            unless allowed.contains a do
              throwError "Theorem {name} depends on {a}"
          thms := thms + 1
  logInfo m!"{mods.size} modules, {thms} checked theorem declarations."
