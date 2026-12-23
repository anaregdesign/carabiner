import Std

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

-- CAR-NS-01/02. Products declare a fixed name and an explicit Namespace.
-- Certificates authenticate calls but never enter the declaration.
structure Scope where
  product : List Char
  namespaceName : List Char
  deriving DecidableEq

def lower := "abcdefghijklmnopqrstuvwxyz".toList
def alphabet := lower ++ "0123456789-".toList
def products := ["flashlight".toList, "searchlight".toList, "whistle".toList]

def slug : List Char → Bool
  | [] => false
  | c :: cs => lower.contains c && cs.all alphabet.contains

def component (s : List Char) : Prop :=
  ∃ c cs, s = c :: cs ∧ c ∈ lower ∧ ∀ d ∈ cs, d ∈ alphabet

theorem slug_exact (s : List Char) : slug s = true ↔ component s := by
  cases s <;> simp [slug, component, List.all_eq_true, and_assoc]

def raw (s : Scope) : List Char :=
  s.product ++ ('.' :: s.namespaceName)

def width (s : Scope) : Nat :=
  s.product.length + s.namespaceName.length + 1

def legal (s : Scope) : Prop :=
  component s.product ∧
  component s.namespaceName ∧ s.product ∈ products ∧ width s ≤ 64

def encode (s : Scope) : Option String :=
  if slug s.product && slug s.namespaceName &&
     products.contains s.product && decide ((raw s).length ≤ 64)
  then some (String.ofList (raw s))
  else none

theorem raw_length (s : Scope) : (raw s).length = width s := by
  simp [raw, width]
  omega

theorem encode_exact (s : Scope) (k : String) :
    encode s = some k ↔ legal s ∧ String.ofList (raw s) = k := by
  simp [encode, legal, raw_length, slug_exact, and_assoc]

theorem component_chars {s : List Char} (h : component s) (c : Char) (hc : c ∈ s) :
    c ∈ alphabet := by
  obtain ⟨a, t, rfl, ha, ht⟩ := h
  rcases List.mem_cons.mp hc with rfl | hmem
  · exact List.mem_append.mpr (Or.inl ha)
  · exact ht c hmem

theorem dot_free {s : List Char} (h : component s) : '.' ∉ s := by
  intro hd
  exact (by decide : '.' ∉ alphabet) (component_chars h '.' hd)

/-- Read up to one separator. Only the left inverse on legal inputs is used. -/
def cut : List Char → List Char × List Char
  | [] => ([], [])
  | c :: cs =>
    if c = '.' then ([], cs) else (c :: (cut cs).1, (cut cs).2)

theorem cut_append (x y : List Char) (h : '.' ∉ x) :
    cut (x ++ ('.' :: y)) = (x, y) := by
  induction x with
  | nil => simp [cut]
  | cons c cs ih =>
    simp only [List.mem_cons, not_or] at h
    simp [cut, Ne.symm h.1, ih h.2]

def unpack (k : String) : Scope :=
  let (prod, ns) := cut k.toList
  ⟨prod, ns⟩

theorem left_inverse {s : Scope} {k : String} (h : encode s = some k) : unpack k = s := by
  obtain ⟨⟨hp, _⟩, rfl⟩ := (encode_exact s k).mp h
  simp only [unpack, String.toList_ofList, raw, cut_append _ _ (dot_free hp)]

theorem no_collision {s t : Scope} {k : String}
    (hs : encode s = some k) (ht : encode t = some k) : s = t :=
  (left_inverse hs).symm.trans (left_inverse ht)

theorem component_bytes {s : List Char} (h : component s) :
    (String.ofList s).utf8ByteSize = s.length := by
  have ascii : alphabet.all (fun c => decide (c.utf8Size = 1)) = true := by decide
  have all : ∀ c ∈ s, c.utf8Size = 1 :=
    fun c hc => of_decide_eq_true (List.all_eq_true.mp ascii c (component_chars h c hc))
  clear h
  induction s with
  | nil => simp
  | cons c cs ih =>
    simp only [String.ofList_cons, String.utf8ByteSize_append, String.utf8ByteSize_singleton,
      all c (by simp), ih (fun d hd => all d (by simp [hd])), List.length_cons, Nat.add_comm]

theorem exact_bytes {s : Scope} {k : String} (h : encode s = some k) :
    k.utf8ByteSize = width s ∧ k.utf8ByteSize ≤ 64 := by
  obtain ⟨⟨hp, hn, _, limit⟩, rfl⟩ := (encode_exact s k).mp h
  have dot : '.'.utf8Size = 1 := by decide
  simp only [raw, String.ofList_append, String.ofList_cons, String.utf8ByteSize_append,
    String.utf8ByteSize_singleton, dot, component_bytes hp, component_bytes hn]
  unfold width at *
  omega


theorem separate {a b : Scope} (distinct : a.namespaceName ≠ b.namespaceName)
    {k : String} (ha : encode a = some k) (hb : encode b = some k) : False :=
  distinct (congrArg Scope.namespaceName (no_collision ha hb))

def canDeclare (owned : Option String) (product : String) (duplicate : Bool) : Bool :=
  !duplicate && (owned.isNone || owned == some product)

theorem conflict (a b : String) (h : a ≠ b) (d : Bool) :
    canDeclare (some a) b d = false := by simp [canDeclare, h]

theorem share (p : String) : canDeclare (some p) p false = true := by simp [canDeclare]

theorem duplicate (owner : Option String) (p : String) :
    canDeclare owner p true = false := by simp [canDeclare]

def poolReady (enabled startedBefore startedAfter : Bool) : Bool :=
  !enabled || (startedBefore && startedAfter)

theorem staleActivation (early : Bool) : poolReady true early false = false := by
  simp [poolReady]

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

namespace Host

-- CAR-08 / CAR-11. Observe progress at the shutdown barrier. Joining each
-- side is independent. A fault or timeout must remain visible to the host.
structure Stop where
  planned : Bool
  enabled : Bool
  rpcDone : Bool := false
  poolDone : Bool := false
  failed : Bool := false
  expired : Bool := false
  deriving DecidableEq, Repr

inductive Notice where
  | rpc | pool | error | timeout

def record (s : Stop) : Notice → Stop
  | .rpc => {s with rpcDone := true}
  | .pool => {s with poolDone := true}
  | .error => {s with failed := true}
  | .timeout => {s with expired := true}

def release (s : Stop) : Bool :=
  s.planned && s.enabled && s.rpcDone && s.poolDone && !s.failed && !s.expired

theorem handoff_iff (s : Stop) :
    release s = true ↔ s.planned = true ∧ s.enabled = true ∧ s.rpcDone = true ∧
      s.poolDone = true ∧ s.failed = false ∧ s.expired = false := by
  simp [release, and_assoc]

theorem afterFault (s : Stop) (ns : List Notice)
    (bad : s.failed = true ∨ s.expired = true) :
    release (ns.foldl record s) = false := by
  induction ns generalizing s with
  | nil => cases bad with
    | inl h => simp [release,h]
    | inr h => simp [release,h]
  | cons n tail ih =>
    apply ih
    cases n <;> simp [record,bad]

theorem joinsCommute (s : Stop) :
    record (record s .rpc) .pool = record (record s .pool) .rpc := rfl

theorem normalHandoff :
    release ([.pool,.rpc].foldl record ⟨true,true,false,false,false,false⟩) = true := by decide

def cleanExit (s : Stop) (handoffFailed closeFailed : Bool) : Bool :=
  s.planned && s.rpcDone && s.poolDone && !s.failed && !s.expired &&
  !(release s && handoffFailed) && !closeFailed

theorem lossVisible (s : Stop) (c : Bool) (h : release s = true) :
    cleanExit s true c = false := by simp [cleanExit,h]

end Host

namespace Host

-- CAR-12. A serving replica shares storage without opening a receiver.
-- The Whistle runtime supplies one aggregate registration. An unrelated
-- task and the receiver must fit at the same time in either order.
inductive Role where
  | serve | worker | all
  deriving DecidableEq, Repr

def receivers : Role → Nat → Nat
  | .serve, _ => 0
  | .worker, _ | .all, _ => 1

def receiverFits (r : Role) (members bytes other budget : Nat) (duplicate : Bool) : Bool :=
  decide (receivers r members = 0) ||
    (!duplicate && decide (0 < bytes) && decide (bytes + other ≤ budget))

theorem receiverFixed (r : Role) (a b : Nat) :
    receivers r a = receivers r b ∧ receivers r a ≤ 1 := by
  cases r <;> simp [receivers]

theorem serveNoConsumer (a : Nat) : receivers .serve a = 0 := rfl

theorem receiverHeadroom (r : Role) (n b o cap : Nat) (dup : Bool)
    (active : receivers r n = 1) (ok : receiverFits r n b o cap dup = true) :
    dup = false ∧ 0 < b ∧ b + o ≤ cap := by
  simp [receiverFits,active] at ok
  exact ⟨ok.1.1,ok.1.2,ok.2⟩

theorem receiverAccepted (r : Role) (n b o cap : Nat)
    (positive : 0 < b) (room : b + o ≤ cap) :
    receiverFits r n b o cap false = true := by
  simp [receiverFits,positive,room]

theorem receiverScale (r : Role) (m n b o cap : Nat) (d : Bool) :
    receiverFits r m b o cap d = receiverFits r n b o cap d := by
  simp [receiverFits,(receiverFixed r m n).1]

end Host

namespace Host

-- The two selected readers are additive and independent of ordinary work.
def combined (slots a b ordinary capacity : Nat) : Bool :=
  decide (2 ≤ slots ∧ 0 < a ∧ 0 < b ∧ a + b + ordinary ≤ capacity)

theorem combinedBounds (slots a b ordinary cap : Nat)
    (ok : combined slots a b ordinary cap = true) :
    2 ≤ slots ∧ a + b ≤ cap ∧ ordinary ≤ cap - (a + b) := by
  simp [combined] at ok
  omega

theorem combinedOrder (slots a b ordinary cap : Nat) :
    combined slots a b ordinary cap = combined slots b a ordinary cap := by
  unfold combined
  apply Bool.eq_iff_iff.mpr
  simp only [decide_eq_true_eq]
  omega

def startup (spent phase limit : Nat) (cancelled failed : Bool) : Bool :=
  !cancelled && !failed && decide (spent + phase < limit)

theorem startupStrict (spent phase limit : Nat) (c f : Bool) :
    startup spent phase limit c f = true ↔
    c = false ∧ f = false ∧ spent + phase < limit := by
  simp [startup, and_assoc]

theorem noReset (spent phase limit extra : Nat) (c f : Bool)
    (late : limit ≤ spent + phase) :
    startup (spent + phase) extra limit c f = false := by
  have h : ¬ spent + phase + extra < limit := by omega
  simp [startup, h]

end Host

namespace Host

-- HP-02. Each entry represents a configured runtime's bounded check.
-- Pool state is observed locally on every response, even on a cache hit.
def hostReady (p : Phase) (checks : List Bool) (hasPool active timely : Bool) : Bool :=
  ready p (checks.all id) (!hasPool || active) timely

theorem hostReady_iff (p : Phase) (checks : List Bool) (hasPool active timely : Bool) :
    hostReady p checks hasPool active timely = true ↔
      p = .running ∧ (∀ result ∈ checks, result = true) ∧
      (hasPool = true → active = true) ∧ timely = true := by
  cases hasPool <;> simp [hostReady, ready, List.all_eq_true, and_assoc]

theorem cachedDrain (p : Phase) (checks : List Bool) (pool active timely : Bool)
    (stopping : stopped p) :
    hostReady p checks pool active timely = false :=
  noLateProbe p _ _ _ stopping

theorem poolLost (p : Phase) (checks : List Bool) (timely : Bool) :
    hostReady p checks true false timely = false := by
  simp [hostReady, ready]

theorem recovered :
    hostReady .opening [] false false true = false ∧
    hostReady .running [true, false] true true true = false ∧
    hostReady .running [true, true] true true true = true ∧
    hostReady .running [true] false false true = true := by decide

end Host

namespace Host

-- HP-03. Elapsed time starts when the previous check returned. A timed
-- out check that has yet to return still occupies the in-flight slot.
inductive ProbeAction where
  | reject | waitForCheck | reuse | start
  deriving DecidableEq

def acquire (draining busy : Bool) (ageNanos : Option Nat) : ProbeAction :=
  if draining then .reject
  else if busy then .waitForCheck
  else if ageNanos.any (· < 1000000000) then .reuse
  else .start

theorem noOverlap (draining : Bool) (age : Option Nat) :
    acquire draining true age ≠ .start := by
  cases draining <;> simp [acquire]

theorem reuse_iff (age : Nat) :
    acquire false false (some age) = .reuse ↔ age < 1000000000 := by
  simp [acquire, Option.any]

theorem freshCheck :
    acquire false false none = .start ∧
    acquire false false (some 1000000000) = .start ∧
    acquire true false (some 0) = .reject := by decide

end Host

namespace Host

-- CAR-WORK-01. The role and the explicit worker list decide which selected
-- products run autonomous work. A product named in the list must also be
-- selected. Only a nonempty result in a worker-capable role creates a pool.
inductive Name where
  | whistle | searchlight | flashlight | other
  deriving DecidableEq, Repr

def parseList (l selected : List Name) : Option (List Name) :=
  if l = [] ∨ ¬ l.Nodup ∨ ¬ ∀ x ∈ l, x ∈ selected then none else some l

def selectWorkers (r : Role) (e : Option (List Name)) (selected : List Name) : Option (List Name) :=
  match r, e with
  | .serve, some _ => none
  | .serve, none => some []
  | .worker, none => none
  | .worker, some l => parseList l selected
  | .all, some l =>
      match parseList l selected with
      | none => none
      | some w => if Name.whistle ∈ selected ∧ Name.whistle ∉ w then none else some w
  | .all, none => some (if Name.whistle ∈ selected then [Name.whistle] else [])

def pool (r : Role) (w : List Name) : Bool := r != .serve && !w.isEmpty

theorem parseSubset (l selected w : List Name) (h : parseList l selected = some w) :
    w ≠ [] ∧ w.Nodup ∧ ∀ x ∈ w, x ∈ selected := by
  unfold parseList at h
  split at h
  · cases h
  · rename_i c
    cases h
    exact ⟨fun e => c (Or.inl e), Classical.byContradiction fun n => c (Or.inr (Or.inl n)),
      Classical.byContradiction fun n => c (Or.inr (Or.inr n))⟩

theorem serveRejects (l selected : List Name) :
    selectWorkers .serve (some l) selected = none := rfl

theorem serveNoWork (selected w : List Name) (h : selectWorkers .serve none selected = some w) :
    w = [] ∧ pool .serve w = false := by
  simp only [selectWorkers, Option.some.injEq] at h
  subst h
  simp [pool]

theorem workerNeedsList (selected : List Name) : selectWorkers .worker none selected = none := rfl

theorem workerNonempty (e : Option (List Name)) (selected w : List Name)
    (h : selectWorkers .worker e selected = some w) :
    w ≠ [] ∧ w.Nodup ∧ (∀ x ∈ w, x ∈ selected) ∧ pool .worker w = true := by
  cases e with
  | none => simp [selectWorkers] at h
  | some l =>
    simp only [selectWorkers] at h
    have p := parseSubset l selected w h
    refine ⟨p.1, p.2.1, p.2.2, ?_⟩
    cases w with
    | nil => exact absurd rfl p.1
    | cons a t => simp [pool]

theorem allWhistle (e : Option (List Name)) (selected w : List Name)
    (h : selectWorkers .all e selected = some w) (s : Name.whistle ∈ selected) :
    Name.whistle ∈ w := by
  cases e with
  | none =>
    simp only [selectWorkers, s, ite_true, Option.some.injEq] at h
    subst h
    simp
  | some l =>
    simp only [selectWorkers] at h
    cases hp : parseList l selected with
    | none => simp [hp] at h
    | some v =>
      simp only [hp] at h
      by_cases c : Name.whistle ∈ selected ∧ Name.whistle ∉ v
      · simp [c] at h
      · simp only [c, ite_false] at h
        cases h
        exact Classical.byContradiction fun miss => c ⟨s, miss⟩

theorem allSubset (e : Option (List Name)) (selected w : List Name)
    (h : selectWorkers .all e selected = some w) : ∀ x ∈ w, x ∈ selected := by
  cases e with
  | none =>
    simp only [selectWorkers] at h
    by_cases s : Name.whistle ∈ selected
    · simp only [s, ite_true, Option.some.injEq] at h
      subst h
      simp [s]
    · simp only [s, ite_false, Option.some.injEq] at h
      subst h
      simp
  | some l =>
    simp only [selectWorkers] at h
    cases hp : parseList l selected with
    | none => simp [hp] at h
    | some v =>
      simp only [hp] at h
      by_cases c : Name.whistle ∈ selected ∧ Name.whistle ∉ v
      · simp [c] at h
      · simp only [c, ite_false] at h
        cases h
        exact (parseSubset l selected _ hp).2.2

theorem allIdle (selected : List Name) (h : Name.whistle ∉ selected) :
    selectWorkers .all none selected = some [] ∧ pool .all [] = false := by
  simp [selectWorkers, h, pool]

end Host

namespace Host

-- CAR-WORK-05. Each selected Receiver holds one slot and its own bytes for the
-- whole run. Whistle and notification-enabled Searchlight add one slot each.
-- Managed Flashlight projection adds one. Static projection and TTL add none.
-- The count is independent of the number of Namespaces.
structure Work where
  whistle : Bool
  notified : Bool
  managed : Bool
  deriving DecidableEq, Repr

def slots (w : Work) : Nat := w.whistle.toNat + w.notified.toNat + w.managed.toNat

-- Registration needs every Receiver slot, all Receiver bytes and the largest
-- ordinary Task. The order of registration is irrelevant.
def roster (limit : Nat) (receivers : List Nat) (largest cap : Nat) : Bool :=
  decide (receivers.length ≤ limit ∧ (∀ b ∈ receivers, 0 < b) ∧ receivers.sum + largest ≤ cap)

theorem rosterOrder (limit : Nat) (a b : List Nat) (largest cap : Nat) (p : a.Perm b) :
    roster limit a largest cap = roster limit b largest cap := by
  unfold roster
  apply Bool.eq_iff_iff.mpr
  simp only [decide_eq_true_eq]
  rw [p.length_eq, p.sum_nat]
  constructor
  · rintro ⟨h1, h2, h3⟩
    exact ⟨h1, fun x hx => h2 x (p.mem_iff.mpr hx), h3⟩
  · rintro ⟨h1, h2, h3⟩
    exact ⟨h1, fun x hx => h2 x (p.mem_iff.mp hx), h3⟩

theorem rosterExact (limit : Nat) (l : List Nat) (largest : Nat)
    (n : l.length ≤ limit) (pos : ∀ b ∈ l, 0 < b) :
    roster limit l largest (l.sum + largest) = true := by
  simp only [roster, decide_eq_true_eq]
  exact ⟨n, pos, Nat.le_refl _⟩

theorem rosterShortByte (limit : Nat) (l : List Nat) (largest : Nat) (h : 0 < l.sum + largest) :
    roster limit l largest (l.sum + largest - 1) = false := by
  simp only [roster, decide_eq_false_iff_not, not_and]
  intro _ _
  omega

theorem rosterShortSlot (limit : Nat) (l : List Nat) (largest cap : Nat) (h : limit < l.length) :
    roster limit l largest cap = false := by
  simp only [roster, decide_eq_false_iff_not, not_and]
  intro n
  omega

-- A reserved Receiver and a running Task share capacity at the same time.
def concurrent (receivers ordinaries : List Nat) : Nat := receivers.sum + ordinaries.sum
def starts (cap : Nat) (receivers ordinaries : List Nat) : Bool :=
  decide (concurrent receivers ordinaries ≤ cap)

theorem startsExact (cap : Nat) (r o : List Nat) :
    starts cap r o = true ↔ concurrent r o ≤ cap := by
  simp [starts]

-- Two 8 MiB Receivers, one blocked 2 MiB Push and one 16 MiB index Task.
-- 32 MiB admits the roster but the index waits until 34 MiB is available.
theorem rosterNotConcurrent :
    roster 2 [8388608, 8388608] 16777216 33554432 = true ∧
    concurrent [8388608, 8388608] [2097152, 16777216] = 35651584 ∧
    starts 35651583 [8388608, 8388608] [2097152, 16777216] = false ∧
    starts 35651584 [8388608, 8388608] [2097152, 16777216] = true := by decide

theorem slotsBound (w : Work) : slots w ≤ 3 := by
  cases w with | mk a b c => cases a <;> cases b <;> cases c <;> decide

theorem slotsFit :
    slots ⟨true, true, false⟩ = 2 ∧ slots ⟨true, true, true⟩ = 3 ∧
    slots ⟨false, false, false⟩ = 0 := by decide

-- Serving alone and unselected work register no Receiver.
theorem slotsIdle : slots ⟨false, false, false⟩ = 0 := rfl

end Host
