import Host
open Host

-- CAR-WORK-01. Every role, explicit worker list and product selection.
def nameStr : Name → String
  | .whistle => "whistle" | .searchlight => "searchlight"
  | .flashlight => "flashlight" | .other => "bogus"

def csv (l : List Name) : String :=
  if l.isEmpty then "-" else ",".intercalate (l.map nameStr)

def roleStr : Role → String
  | .serve => "serve" | .worker => "worker" | .all => "all"

def explicitCases : List (String × Option (List Name)) :=
  [("unset", none), ("empty", some []),
   ("whistle", some [.whistle]), ("searchlight", some [.searchlight]), ("flashlight", some [.flashlight]),
   ("whistle,searchlight", some [.whistle, .searchlight]),
   ("searchlight,flashlight", some [.searchlight, .flashlight]),
   ("whistle,flashlight", some [.whistle, .flashlight]),
   ("whistle,searchlight,flashlight", some [.whistle, .searchlight, .flashlight]),
   ("whistle,whistle", some [.whistle, .whistle]),
   ("bogus", some [.other]), ("searchlight,bogus", some [.searchlight, .other])]

def selections : List (List Name) :=
  [[.whistle], [.searchlight], [.flashlight], [.whistle, .searchlight],
   [.whistle, .flashlight], [.searchlight, .flashlight], [.whistle, .searchlight, .flashlight]]

def main : IO Unit := do
  for r in [Role.serve, .worker, .all] do
    for (token, explicit) in explicitCases do
      for selected in selections do
        let result := selectWorkers r explicit selected
        let accepted := result.isSome
        let workers := result.getD []
        IO.println s!"{roleStr r} {token} {csv selected} {accepted.toNat} {csv workers} {(accepted && pool r workers).toNat}"
