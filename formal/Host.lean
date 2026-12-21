namespace Host

inductive Phase where
  | opening | running | draining | closed
  deriving DecidableEq, Repr
inductive Event where
  | start | stop | failed | finish
  deriving DecidableEq, Repr

def step : Phase → Event → Phase
  | .closed, _ => .closed
  | .draining, .finish => .closed
  | .draining, _ => .draining
  | .opening, .start => .running
  | p, .start => p
  | _, _ => .draining

def stopped (p : Phase) := p = .draining ∨ p = .closed

theorem irreversible (p : Phase) (xs : List Event) (h : stopped p) :
    stopped (xs.foldl step p) := by
  induction xs generalizing p with
  | nil => exact h
  | cons e tail ih =>
    apply ih
    rcases h with rfl|rfl <;> cases e <;> simp [step, stopped]

def ready (p : Phase) (healthy live timely : Bool) : Bool :=
  p == .running && healthy && live && timely

theorem noLateProbe (p : Phase) (a b c : Bool) (h : stopped p) :
    ready p a b c = false := by
  rcases h with rfl|rfl <;> rfl

def route (p : Phase) (verified : Bool) (targets : List Nat) : Option Nat :=
  match targets with
  | [r] => if p == .running && verified then some r else none
  | _ => none

theorem exact (p : Phase) (v : Bool) (xs : List Nat) (r : Nat) :
    route p v xs = some r ↔ p = .running ∧ v = true ∧ xs = [r] := by
  cases xs with
  | nil => simp [route]
  | cons x xs =>
    cases xs <;> cases p <;> cases v <;> simp [route]

theorem unique (p : Phase) (v : Bool) (xs : List Nat) (r s : Nat)
    (a : route p v xs = some r) (b : route p v xs = some s) : r = s :=
  Option.some.inj (a.symm.trans b)

def accepts (p : Phase) (verified : Bool) (targets : List Nat) (grant : Bool) (used cap : Nat) :=
  (route p verified targets).isSome && grant && decide (used < cap)

def count (p : Phase) (v : Bool) (xs : List Nat) (g : Bool) (n c : Nat) :=
  if accepts p v xs g n c then n+1 else n

theorem bounded (p : Phase) (v : Bool) (xs : List Nat) (g : Bool) (n c : Nat)
    (ok : n ≤ c) : count p v xs g n c ≤ c := by
  unfold count
  split
  next h => simp [accepts] at h; omega
  next => exact ok

theorem denial (p : Phase) (v : Bool) (xs : List Nat) (g : Bool) (n c : Nat)
    (h : route p v xs = none ∨ g = false) : count p v xs g n c = n := by
  rcases h with h|h <;> simp [count, accepts, h]

theorem afterDrain (p : Phase) (v : Bool) (xs : List Nat) (h : stopped p) :
    route p v xs = none := by
  rcases h with rfl|rfl <;> cases xs with
    | nil => rfl
    | cons x xs => cases xs <;> rfl

theorem success : ready (step .opening .start) true true true = true ∧
    count .running true [1] true 0 1 = 1 := by decide

-- The namespace comes from the verified route. A request cannot supply it.
structure Resource where
  environment : String
  app : String
  product : String
  name : String
  deriving DecidableEq

def namespaceOf (env app product name : String) : Resource :=
  ⟨env, app, product, name⟩

theorem separate (e a b p i : String) (h : a ≠ b) :
    namespaceOf e a p i ≠ namespaceOf e b p i := by
  intro eq
  exact h (congrArg Resource.app eq)

theorem noOvercommit (p : Phase) (v : Bool) (xs : List Nat) (g : Bool) (c : Nat) :
    accepts p v xs g c c = false := by simp [accepts]

theorem workerExit (p : Phase) (a b c : Bool) :
    ready (step p .failed) a b c = false := by cases p <;> rfl

theorem late (p : Phase) (a b : Bool) :
    ready p a b false = false := by simp [ready]

-- Model product effects as an opaque state transition available only after grant.
def update (p : Phase) (v : Bool) (xs : List Nat) (g : Bool) (n c : Nat)
    (f : Nat → Nat) (stored : Nat) :=
  if accepts p v xs g n c then f stored else stored

theorem noMutation (p : Phase) (v : Bool) (xs : List Nat) (g : Bool) (n c : Nat)
    (f : Nat → Nat) (stored : Nat) (h : route p v xs = none ∨ g = false ∨ c ≤ n) :
    update p v xs g n c f stored = stored := by
  rcases h with h|h|h
  · simp [update, accepts, h]
  · simp [update, accepts, h]
  · simp [update, accepts, Nat.not_lt.mpr h]

theorem positive : update .running true [1] true 0 1 Nat.succ 5 = 6 := by decide

end Host
