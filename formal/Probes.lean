import Host
open Host

-- A Whistle fixture always selects delivery in worker and all roles.
-- The serve role has only the storage check. A delivery runtime also
-- requires product worker health and the shared pool.
def main : IO Unit := do
  let bits := [false, true]
  for (role, name) in [(Role.serve, "serve"), (.worker, "worker"), (.all, "all")] do
    for storage in bits do
      for delivery in bits do
        for active in bits do
          for drain in bits do
            let workers := role != .serve
            let checks := if workers then [storage, delivery] else [storage]
            let phase := if drain then step .running .stop else Phase.running
            let ok := hostReady phase checks workers active true
            IO.println s!"{name} {storage} {delivery} {active} {drain} {ok}"
