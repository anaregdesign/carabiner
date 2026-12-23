import Std

namespace Chart

-- CAR-HA-01/03. Other Helm inputs are held valid. An install can target
-- retained disks. Deciding that the disks are fresh belongs to the operator.
def accepted (n : Nat) (initializeJobs upgrade : Bool) : Bool :=
  decide (2 ≤ n) && decide (n ≤ 2147483647) && !(initializeJobs && upgrade)

def jobs (n : Nat) (initializeJobs upgrade : Bool) : Bool :=
  accepted n initializeJobs upgrade && initializeJobs

theorem accepted_iff (n : Nat) (i u : Bool) :
    accepted n i u = true ↔ 2 ≤ n ∧ n ≤ 2147483647 ∧ (u = true → i = false) := by
  cases i <;> cases u <;> simp [accepted]

theorem jobs_iff (n : Nat) (i u : Bool) :
    jobs n i u = true ↔ 2 ≤ n ∧ n ≤ 2147483647 ∧ i = true ∧ u = false := by
  cases i <;> cases u <;> simp [jobs, accepted]

theorem upgradeSafe (n : Nat) (i : Bool) :
    jobs n i true = false ∧ accepted n true true = false := by
  cases i <;> simp [jobs, accepted]

theorem boundaries :
    accepted 1 false false = false ∧ jobs 2 true false = true ∧
    accepted 2147483647 false true = true ∧ accepted 2147483648 false false = false := by decide

-- Each entry is the node of a running Pod. Anti-affinity is required
-- within each list. A node can host one Pod from each list.
structure Placement where
  stores : List Nat
  replicas : List Nat
  deriving DecidableEq

def spread (p : Placement) (n : Nat) : Prop :=
  p.stores.length = 3 ∧ p.stores.Nodup ∧
  p.replicas.length = n ∧ p.replicas.Nodup

def quorum : Nat := 3 / 2 + 1
def remaining (n : Nat) := n - 1

def available (p : Placement) : Prop :=
  quorum ≤ p.stores.length ∧ 1 ≤ p.replicas.length

def survive (node : Nat) (xs : List Nat) : List Nat := xs.filter (· != node)

def lose (p : Placement) (node : Nat) : Placement :=
  ⟨survive node p.stores, survive node p.replicas⟩

theorem quorum_iff (votes : Nat) : quorum ≤ votes ↔ 3 < 2 * votes := by
  unfold quorum
  omega

theorem survived (xs : List Nat) (node : Nat) (h : xs.Nodup) :
    remaining xs.length ≤ (survive node xs).length := by
  unfold remaining survive
  induction xs with
  | nil => simp
  | cons a t ih =>
    obtain ⟨absent, distinct⟩ := List.nodup_cons.mp h
    by_cases same : a = node
    · subst a
      have untouched : t.filter (· != node) = t := by
        apply List.filter_eq_self.mpr
        exact fun x hx => bne_iff_ne.mpr (fun eq => absent (eq ▸ hx))
      simp [untouched]
    · have := ih distinct
      simp [same]
      omega

theorem singleLoss (p : Placement) (n node : Nat) (h : spread p n) (size : 2 ≤ n) :
    available (lose p node) ∧ remaining n ≤ (lose p node).replicas.length := by
  obtain ⟨ns, ds, nr, dr⟩ := h
  have s := survived p.stores node ds
  have r := survived p.replicas node dr
  rw [ns] at s
  rw [nr] at r
  exact ⟨⟨s, Nat.le_trans (by unfold remaining; omega) r⟩, r⟩

-- Recovery can change node identities. It is an external observation of
-- repaired placement. Neither recovery nor a bound on its duration is forced.
inductive Event where
  | down (node : Nat)
  | restored (placement : Placement)

def step (live : Placement) : Event → Placement
  | .down node => lose live node
  | .restored p => p

-- Require full placement before each new failure. The transition itself
-- also models overlapping failures, whose outcome need not be available.
def serial (n : Nat) (live : Placement) : List Event → Prop
  | [] => True
  | .down node :: tail => spread live n ∧ serial n (lose live node) tail
  | .restored p :: tail => spread p n ∧ serial n p tail

theorem initial (p : Placement) (n : Nat) (h : spread p n) (size : 2 ≤ n) :
    available p := by
  unfold available
  rw [h.1, h.2.2.1]
  exact ⟨by decide, by omega⟩

theorem preserve (live : Placement) (n : Nat) (size : 2 ≤ n) (events : List Event)
    (ok : serial n live events) (now : available live) :
    available (events.foldl step live) := by
  induction events generalizing live with
  | nil => exact now
  | cons e tail ih =>
    cases e with
    | down node => exact ih _ ok.2 (singleLoss _ n node ok.1 size).1
    | restored p => exact ih p ok.2 (initial p n ok.1 size)

theorem serialLosses (p : Placement) (n : Nat) (i u : Bool) (events : List Event)
    (a : accepted n i u = true) (h : spread p n) (ok : serial n p events) :
    available (events.foldl step p) := by
  have size := ((accepted_iff n i u).mp a).1
  exact preserve p n size events ok (initial p n h size)

theorem duplicateLoss (p : Placement) (node : Nat) :
    lose (lose p node) node = lose p node := by
  simp [lose, survive, List.filter_filter]

def examplePlacement : Placement := ⟨[0,1,2], [0,1]⟩

theorem recoveryExample :
    let p := examplePlacement
    let events := [Event.down 0, .restored ⟨[3,1,2], [3,1]⟩, .down 1]
    spread p 2 ∧ serial 2 p events ∧ events.foldl step p = ⟨[3,2], [3]⟩ := by
  simp [examplePlacement, spread, serial, step, lose, survive]

theorem twoLosses : (lose (lose examplePlacement 0) 1).stores.length < quorum := by decide

theorem colocation :
    let p : Placement := ⟨[0,0,1], [0,0]⟩
    (lose p 0).stores.length < quorum ∧ (lose p 0).replicas.length = 0 := by decide

end Chart

namespace Chart

-- CAR-WORK-04. searchlight.mode names one of three behaviors. Omitting it keeps
-- the compatibility default and any other name is rejected. Only events adds a
-- notification Receiver and a replay Topic. disabled removes every Searchlight
-- registration, Job, grant and credential while the shared Hitch roots remain.
inductive Mode where
  | polling | events | disabled
  deriving DecidableEq, Repr

def parseMode : Option String → Option Mode
  | none => some .polling
  | some "polling" => some .polling
  | some "events" => some .events
  | some "disabled" => some .disabled
  | some _ => none

def selected (m : Mode) : Bool := m != .disabled
def notifies (m : Mode) : Bool := m == .events

-- Whistle delivery needs one Receiver. Notification-enabled Searchlight adds one.
def receivers (m : Mode) : Nat := if notifies m then 2 else 1

-- Product settings, Store grants and replay Topics for one Namespace.
def grants (m : Mode) : Nat := if selected m then 3 else 2
def replayTopics (m : Mode) : Nat := if notifies m then 1 else 0
def initializers (m : Mode) (jobs : Bool) : Nat :=
  if jobs then (if selected m then 2 else 1) else 0

def profileWorkers (m : Mode) (flint : Bool) : List String :=
  ["whistle"] ++ (if selected m then ["searchlight"] else []) ++
    (if flint then ["flashlight"] else [])

theorem profileSelection (m : Mode) (flint : Bool) :
    "whistle" ∈ profileWorkers m flint ∧
      ("searchlight" ∈ profileWorkers m flint ↔ selected m = true) ∧
      ("flashlight" ∈ profileWorkers m flint ↔ flint = true) := by
  cases m <;> cases flint <;> decide

theorem parse_default : parseMode none = some .polling := rfl

theorem parse_exact (s : String) (m : Mode) :
    parseMode (some s) = some m ↔
      (s = "polling" ∧ m = .polling) ∨ (s = "events" ∧ m = .events) ∨
      (s = "disabled" ∧ m = .disabled) := by
  unfold parseMode
  split <;> simp_all <;> grind

theorem parse_unknown (s : String) (a : s ≠ "polling") (b : s ≠ "events") (c : s ≠ "disabled") :
    parseMode (some s) = none := by
  unfold parseMode
  split <;> simp_all

theorem notifies_iff (m : Mode) : notifies m = true ↔ m = .events := by
  cases m <;> simp [notifies]

theorem selected_iff (m : Mode) : selected m = false ↔ m = .disabled := by
  cases m <;> simp [selected]

theorem disabledOmits :
    selected .disabled = false ∧ notifies .disabled = false ∧ grants .disabled = 2 ∧
      replayTopics .disabled = 0 ∧ initializers .disabled true = 1 ∧ receivers .disabled = 1 := by
  decide

theorem pollingUnchanged :
    selected .polling = true ∧ notifies .polling = false ∧ grants .polling = 3 ∧
      replayTopics .polling = 0 ∧ initializers .polling true = 2 ∧ receivers .polling = 1 := by
  decide

theorem eventsAdds :
    selected .events = true ∧ grants .events = 3 ∧ replayTopics .events = 1 ∧
      initializers .events true = 2 ∧ receivers .events = 2 := by
  decide

-- Two Receivers fit the default process limit of two.
theorem receiversFit (m : Mode) : 1 ≤ receivers m ∧ receivers m ≤ 2 := by
  cases m <;> decide

theorem noJobsNoInitializers (m : Mode) : initializers m false = 0 := by
  cases m <;> rfl

end Chart

namespace Chart

-- CAR-HA-02. Only the readiness probe can consult the workload gate.
-- The chart trace is compared to both Pod templates in the packaged chart.
inductive Probe where
  | startup | liveness | readiness
  deriving DecidableEq

def probePath : Probe → String
  | .startup | .liveness => "/livez"
  | .readiness => "/readyz"

def healthy (probe : Probe) (live accepting : Bool) : Bool :=
  live && (probePath probe == "/livez" || accepting)

theorem readinessOnly (probe : Probe) :
    probePath probe = "/readyz" ↔ probe = .readiness := by
  cases probe <;> decide

theorem restartIndependent (probe : Probe) (live accepting : Bool)
    (restart : probe ≠ .readiness) :
    healthy probe live accepting = live := by
  cases probe <;> simp_all [healthy, probePath]

theorem readinessRequired (live accepting : Bool) :
    healthy .readiness live accepting = true ↔ live = true ∧ accepting = true := by
  cases live <;> cases accepting <;> decide

end Chart
