import Chart
open Chart

-- Replicas, initialize, upgrade, acceptance, Jobs, Store quorum and lower
-- bound on surviving Carabiner replicas. Counts apply to accepted rows.
def main : IO Unit := do
  IO.println s!"{probePath .startup} {probePath .liveness} {probePath .readiness}"
  for n in [0,1,2,3,2147483647,2147483648] do
    for i in [false,true] do
      for u in [false,true] do
        IO.println s!"{n} {i.toNat} {u.toNat} {(accepted n i u).toNat} {(jobs n i u).toNat} {quorum} {remaining n}"
