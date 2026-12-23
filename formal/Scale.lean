import Host
open Host

def main : IO Unit := do
  for slots in [0,1,2,3] do
    for a in [0,2,4] do
      for b in [0,1,3] do
        for other in [1,3] do
          for room in [1,4,6,8,10] do
            IO.println s!"budget {slots} {a} {b} {other} {room} {combined slots a b other room}"
  for first in [0,1,2] do
    for last in [0,1,2,3,4] do
      for c in [false,true] do
        for f in [false,true] do
          IO.println s!"start {first} {last} 3 {c} {f} {startup first last 3 c f}"
  -- CAR-WORK-05. Receiver slots by selected work and the explicit limit.
  for w in [false,true] do
    for n in [false,true] do
      for m in [false,true] do
        for limit in [0,1,2,3] do
          let work : Work := ⟨w, n, m⟩
          IO.println s!"slots {w.toNat} {n.toNat} {m.toNat} {limit} {slots work} {decide (slots work ≤ limit) |>.toNat}"
  -- Two Receivers, one blocked Push and one index Task. Bytes are exact.
  let mib := 1048576
  for (a, b) in [(8, 8), (2, 4)] do
    for push in [2, 3] do
      for index in [16, 5] do
        let need := (a + b + push + index) * mib
        let fit := (a + b + max push index) * mib
        for cap in [fit - 1, fit, need - 1, need, need + 1] do
          let rs := [a * mib, b * mib]
          let os := [push * mib, index * mib]
          IO.println s!"concurrent {a * mib} {b * mib} {push * mib} {index * mib} {cap} {(roster 2 rs (max push index * mib) cap).toNat} {(starts cap rs os).toNat}"
