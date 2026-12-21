import Host
open Host
def main : IO Unit := do
  for prod in ["flashlight","searchlight","whistle","other"] do
    for ns in ["flint","a-b","1","Flint","a.b","a_b","aé","empty!"] ++
        ((List.range 7).map fun n => String.ofList (List.replicate (n+51) 'a')) do
      let name := if ns == "empty!" then "" else ns
      let key := encode ⟨prod.toList,name.toList⟩
      for owner in [none,some prod,some "conflict"] do
        for dup in [false,true] do
          let ok := key.isSome && canDeclare owner prod dup
          IO.println s!"{prod} {ns} {owner.getD "-"} {dup} {ok}"
