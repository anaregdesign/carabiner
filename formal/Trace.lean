import Host
open Host

def main : IO Unit := do
  let bits := [false, true]
  for live in bits do
    for healthy in bits do
      for timely in bits do
        for verified in bits do
          for registered in bits do
            for failure in bits do
              let phase := if live then step .opening .start else Phase.opening
              let final := if failure then step phase .failed else phase
              let ids := if registered then [1] else []
              let routed := (route final verified ids).isSome
              let ok := ready final healthy (!failure) timely
              IO.println s!"{live} {healthy} {timely} {verified} {registered} {failure} {routed} {ok}"
