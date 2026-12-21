import Host
open Host

-- Each row starts after joining the server and pool. A simulated late
-- join retains the expired flag. A disabled hook cannot return an error.
def main : IO Unit := do
  for bits in List.range 64 do
    let s : Stop := {planned := !(bits.testBit 0), enabled := bits.testBit 1,
                     rpcDone := true, poolDone := true, failed := bits.testBit 2, expired := bits.testBit 3}
    IO.println s!"{bits} {release s} {cleanExit s (bits.testBit 4) (bits.testBit 5)}"
