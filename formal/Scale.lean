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
