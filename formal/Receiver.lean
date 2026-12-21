import Host
open Host

def main : IO Unit := do
  for (name,r) in [("serve",Role.serve),("worker",Role.worker),("all",Role.all)] do
    for n in [1,16,128] do
      for b in [0,2,4] do
        for o in [1,3] do
          for cap in [1,3,5,7] do
            for d in [false,true] do
              IO.println s!"{name} {n} {b} {o} {cap} {d} {receivers r n} {receiverFits r n b o cap d}"
