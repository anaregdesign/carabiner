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
  -- Mode, initialize, upgrade, acceptance at two replicas, selected,
  -- notifications, Receivers, grants, replay Topics and initializers.
  for m in [Mode.polling, .events, .disabled] do
    for i in [false,true] do
      for u in [false,true] do
        let name := match m with | .polling => "polling" | .events => "events" | .disabled => "disabled"
        IO.println s!"mode {name} {i.toNat} {u.toNat} {(accepted 2 i u).toNat} {(selected m).toNat} {(notifies m).toNat} {receivers m} {grants m} {replayTopics m} {initializers m (jobs 2 i u)}"
  for m in [Mode.polling, .events, .disabled] do
    for flint in [false, true] do
      let name := match m with | .polling => "polling" | .events => "events" | .disabled => "disabled"
      IO.println s!"profile {name} {flint.toNat} {String.intercalate "," (profileWorkers m flint)}"
