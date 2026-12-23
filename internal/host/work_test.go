package host

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/anaregdesign/camp/workerpool"
)

const mib = 1 << 20

// rows reads the generated rows that start with an optional prefix.
func rows(t *testing.T, file, prefix string, want int) [][]string {
	t.Helper()
	f, err := os.Open("testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var result [][]string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if prefix == "" || len(fields) > 0 && fields[0] == prefix {
			result = append(result, fields[min(len(fields), btoi(prefix != "")):])
		}
	}
	if scanner.Err() != nil || len(result) != want {
		t.Fatal(scanner.Err(), len(result))
	}
	return result
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func csv(raw string) []string {
	if raw == "-" {
		return nil
	}
	return strings.Split(raw, ",")
}

// CAR-WORK-01. Compare the role matrix with the Lean enumeration and check
// that exactly the accepted work with a worker-capable role creates a pool.
func TestWorkerSelection(t *testing.T) {
	for _, row := range rows(t, "roles.txt", "", 252) {
		role, token, selected, accepted, workers, pool := row[0], row[1], csv(row[2]), row[3] == "1", csv(row[4]), row[5] == "1"
		raw, set := token, true
		switch token {
		case "unset":
			raw, set = "", false
		case "empty":
			raw = ""
		}
		got, err := selectWorkers(role, selected, raw, set)
		if (err == nil) != accepted || accepted && !slices.Equal(got, workers) {
			t.Fatalf("%v: %v %v", row, got, err)
		}
		if !accepted {
			continue
		}
		var plans []plan
		for _, name := range selected {
			work := slices.Contains(got, name)
			plans = append(plans, plan{name, func(context.Context) (instance, error) {
				in := instance{resource: &stub{closed: func() {}}}
				if work {
					in.register = func(p *workerpool.Pool, _ int) error {
						return p.Register(workerpool.Task{ID: name, Step: noopStep})
					}
				}
				return in, nil
			}})
		}
		h, err := open(t.Context(), config{plans: plans, limits: workerpool.DefaultLimits()})
		if err != nil {
			t.Fatal(row, err)
		}
		if (h.pool != nil) != pool || pool && h.pool.Stats().Registered != len(got) {
			t.Fatalf("%v: pool %v", row, h.pool != nil)
		}
		if err := h.close(); err != nil {
			t.Fatal(err)
		}
	}
}

// CAR-WORK-01. Count every product call and Task step across a virtual hour.
// A serving role, an unselected product, an unstarted pool and a joined pool
// run nothing. Each selected Worker runs its registered step once, and once
// more per wake while the pool is live.
func TestNoWorkOutsideSelection(t *testing.T) {
	for _, row := range rows(t, "roles.txt", "", 252) {
		role, token, selected, accepted, workers := row[0], row[1], csv(row[2]), row[3] == "1", csv(row[4])
		if !accepted {
			continue
		}
		raw, set := token, true
		switch token {
		case "unset":
			raw, set = "", false
		case "empty":
			raw = ""
		}
		synctest.Test(t, func(t *testing.T) {
			got, err := selectWorkers(role, selected, raw, set)
			if err != nil || !slices.Equal(got, workers) {
				t.Fatal(row, got, err)
			}
			var mu sync.Mutex
			steps := map[string]int{}
			registered := 0
			total := func() (n int) {
				mu.Lock()
				defer mu.Unlock()
				for _, v := range steps {
					n += v
				}
				return n
			}
			var plans []plan
			for _, name := range selected {
				work := slices.Contains(got, name)
				plans = append(plans, plan{name, func(context.Context) (instance, error) {
					in := instance{resource: &stub{closed: func() {}}}
					if work {
						in.register = func(p *workerpool.Pool, _ int) error {
							registered++
							return p.Register(workerpool.Task{ID: name, Step: func(context.Context) workerpool.Result {
								mu.Lock()
								steps[name]++
								mu.Unlock()
								return workerpool.Result{}
							}})
						}
					}
					return in, nil
				}})
			}
			h, err := open(t.Context(), config{plans: plans, limits: workerpool.DefaultLimits()})
			if err != nil {
				t.Fatal(row, err)
			}
			time.Sleep(time.Hour)
			if registered != len(got) || total() != 0 {
				t.Fatalf("%v: %d registered, %d steps before the pool starts", row, registered, total())
			}
			if h.pool == nil {
				if len(got) != 0 {
					t.Fatal(row, "missing pool")
				}
				if err := h.close(); err != nil {
					t.Fatal(err)
				}
				return
			}
			done := make(chan error, 1)
			go func() { done <- h.pool.Run(t.Context()) }()
			<-h.pool.Started()
			synctest.Wait()
			time.Sleep(time.Hour)
			if total() != len(got) {
				t.Fatalf("%v: %d steps, want one per selected Worker", row, total())
			}
			for _, name := range got {
				if steps[name] != 1 || h.pool.Wake(name) != nil {
					t.Fatalf("%v: %s ran %d times", row, name, steps[name])
				}
			}
			synctest.Wait()
			if total() != 2*len(got) {
				t.Fatalf("%v: wakes ran %d steps", row, total())
			}
			h.pool.Quiesce()
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			time.Sleep(time.Hour)
			for _, name := range got {
				if !errors.Is(h.pool.Wake(name), workerpool.ErrStopped) {
					t.Fatalf("%v: admission after join", row)
				}
			}
			synctest.Wait()
			if total() != 2*len(got) {
				t.Fatalf("%v: work after join", row)
			}
			if err := h.close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// The host reads worker settings only through selectWorkers and the public
// hosting packages. Product parsing, timers and queues stay in the products.
func TestProductionImports(t *testing.T) {
	out, err := exec.Command("go", "list", "-f", `{{join .Imports "\n"}}`, "../../cmd/carabiner", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	allowed := []string{
		"github.com/anaregdesign/camp/workerpool",
		"github.com/anaregdesign/flashlight/server/hosting",
		"github.com/anaregdesign/searchlight/server/hosting",
		"github.com/anaregdesign/whistle/server/hosting",
	}
	for _, path := range strings.Fields(string(out)) {
		if strings.HasPrefix(path, "github.com/anaregdesign/") && !strings.HasPrefix(path, "github.com/anaregdesign/carabiner/") && !slices.Contains(allowed, path) {
			t.Errorf("production import %s is not a public hosting API", path)
		}
	}
}

type recording struct {
	*stub
	mu     *sync.Mutex
	events *[]string
}

func (r recording) note(event string) {
	r.mu.Lock()
	*r.events = append(*r.events, event)
	r.mu.Unlock()
}
func (r recording) Metrics() http.Handler {
	r.note("metrics")
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
}

// A product arms optional sampling only if the host asked for its scrape
// handler before registration. Without an RPC listener it never asks.
func TestMetricsBeforeRegistration(t *testing.T) {
	for _, serving := range []bool{true, false} {
		var mu sync.Mutex
		var events []string
		r := recording{&stub{prefix: "/whistle/", closed: func() {}}, &mu, &events}
		in := instance{resource: r, register: func(p *workerpool.Pool, _ int) error {
			r.note("register")
			return p.Register(workerpool.Task{ID: "work", Step: noopStep})
		}}
		if serving {
			in.rpc = r
		}
		h, err := open(t.Context(), config{plans: []plan{{"whistle", func(context.Context) (instance, error) { return in, nil }}}, limits: workerpool.DefaultLimits()})
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"register"}
		if serving {
			want = []string{"metrics", "register"}
			if h.handlers["/whistle/metrics"] == nil {
				t.Fatal("metrics endpoint not mounted")
			}
		} else if len(h.handlers) != 0 {
			t.Fatal("worker mounted a handler")
		}
		if !slices.Equal(events, want) {
			t.Fatalf("serving %v: %v", serving, events)
		}
		if err := h.close(); err != nil {
			t.Fatal(err)
		}
	}
}

// product builds a runtime whose Receiver, index Task and per-Namespace tasks
// carry synthetic costs.
func product(name string, receiver bool, bytes, ordinary int64, namespaces int) plan {
	return plan{name, func(context.Context) (instance, error) {
		return instance{resource: &stub{closed: func() {}}, register: func(p *workerpool.Pool, _ int) error {
			if receiver {
				if err := p.Register(workerpool.Task{ID: name + "/receiver", Path: []string{name}, Cost: workerpool.Cost{Receivers: 1, Bytes: bytes}, Step: noopStep}); err != nil {
					return err
				}
			}
			for i := range namespaces {
				for j := range 4 {
					id := fmt.Sprintf("%s/ns%d/%d", name, i, j)
					if err := p.Register(workerpool.Task{ID: id, Path: []string{name, fmt.Sprintf("ns%d", i)}, Cost: workerpool.Cost{Workers: 1, Bytes: ordinary}, Step: noopStep}); err != nil {
						return err
					}
				}
			}
			return nil
		}}, nil
	}}
}

// CAR-WORK-05. Check exact Receiver slots and bytes for each combination of
// selected work, each explicit limit, all registration orders and one or ten
// Namespaces. Receivers need the slots and all their bytes plus the largest
// ordinary Task. One slot or one byte short must reject.
func TestReceiverSlots(t *testing.T) {
	for _, row := range rows(t, "scale.txt", "slots", 32) {
		var w, n, m, limit, count, fits int
		if _, err := fmt.Sscan(strings.Join(row, " "), &w, &n, &m, &limit, &count, &fits); err != nil {
			t.Fatal(err)
		}
		// Whistle 8 MiB, notification Searchlight 8 MiB, managed Flashlight 2 MiB.
		selected := []struct {
			on       bool
			bytes    int64
			ordinary int64
		}{{w == 1, 8 * mib, 1 * mib}, {n == 1, 8 * mib, 16 * mib}, {m == 1, 2 * mib, 4 * mib}}
		var receivers int64
		largest := int64(mib)
		for _, s := range selected {
			if s.on {
				receivers += s.bytes
				largest = max(largest, s.ordinary)
			}
		}
		for _, namespaces := range []int{1, 10} {
			for _, order := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
				for _, delta := range []int64{0, -1} {
					limits := workerpool.DefaultLimits()
					limits.Receivers, limits.Workers, limits.Bytes = limit, 1, receivers+largest+delta
					if limits.Bytes <= 0 {
						continue
					}
					c := config{limits: limits}
					for _, i := range order {
						s := selected[i]
						if s.on {
							c.plans = append(c.plans, product(products[i], true, s.bytes, s.ordinary, namespaces))
						}
					}
					h, err := open(t.Context(), c)
					want := fits == 1 && delta == 0 || count == 0
					if (err == nil) != want {
						t.Fatalf("row %v namespaces %d order %v delta %d: %v", row, namespaces, order, delta, err)
					}
					if h != nil {
						// Receivers are counted once, regardless of Namespaces.
						if h.pool != nil && h.pool.Stats().Registered != count+4*namespaces*count || h.pool == nil && count != 0 {
							t.Fatalf("row %v: wrong registrations", row)
						}
						if err := h.close(); err != nil {
							t.Fatal(err)
						}
					}
				}
			}
		}
	}
	if workerpool.DefaultLimits().Receivers != 2 {
		t.Fatal("default Receiver limit changed")
	}
}

// CAR-WORK-05. Registration only checks that the roster fits. Concurrent
// reservations decide when an Task starts. The generated rows give the exact
// boundary for two Receivers, a blocked Push and an index Task.
func TestConcurrentCapacity(t *testing.T) {
	for _, row := range rows(t, "scale.txt", "concurrent", 40) {
		var a, b, push, index, capacity int64
		var roster, started bool
		if _, err := fmt.Sscan(strings.Join(row, " "), &a, &b, &push, &index, &capacity, &roster, &started); err != nil {
			t.Fatal(err)
		}
		synctest.Test(t, func(t *testing.T) {
			var mu sync.Mutex
			runs := map[string]int{}
			release := make(chan struct{})
			var pool *workerpool.Pool
			count := func(id string) int { mu.Lock(); defer mu.Unlock(); runs[id]++; return runs[id] }
			reader := func(id string) workerpool.Task {
				return workerpool.Task{ID: id, Path: []string{id}, Cost: workerpool.Cost{Receivers: 1, Bytes: a}, Step: func(context.Context) workerpool.Result {
					<-pool.Quiescing()
					return workerpool.Result{}
				}}
			}
			limits := workerpool.Limits{Workers: 2, Receivers: 2, Streams: 1, Controls: 1, Queue: 8, Registrations: 8, Bytes: capacity}
			first, second := reader("receiver-a"), reader("receiver-b")
			second.Cost.Bytes = b
			c := config{limits: limits, plans: []plan{{"whistle", func(context.Context) (instance, error) {
				return instance{resource: &stub{closed: func() {}}, register: func(p *workerpool.Pool, _ int) error {
					pool = p
					for _, task := range []workerpool.Task{first, second,
						{ID: "push", Path: []string{"push"}, Cost: workerpool.Cost{Workers: 1, Bytes: push}, Step: func(context.Context) workerpool.Result {
							if count("push") > 1 {
								<-release
							}
							return workerpool.Result{}
						}},
						{ID: "index", Path: []string{"index"}, Cost: workerpool.Cost{Workers: 1, Bytes: index}, Step: func(context.Context) workerpool.Result {
							count("index")
							return workerpool.Result{}
						}}} {
						if err := p.Register(task); err != nil {
							return err
						}
					}
					return nil
				}}, nil
			}}}}
			h, err := open(t.Context(), c)
			if (err == nil) != roster {
				t.Fatalf("row %v: roster %v", row, err)
			}
			if err != nil {
				return
			}
			done := make(chan error, 1)
			go func() { done <- h.pool.Run(t.Context()) }()
			<-h.pool.Started()
			synctest.Wait()
			// Block the Push first so the index sees its reservation.
			if err := pool.Wake("push"); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
			before := runs["index"]
			if err := pool.Wake("index"); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
			if got := runs["index"] > before; got != started {
				t.Fatalf("row %v: index started %v", row, got)
			}
			close(release)
			synctest.Wait()
			if runs["index"] <= before {
				t.Fatalf("row %v: index never ran after release", row)
			}
			h.pool.Quiesce()
			if err := <-done; err != nil || h.pool.Stats().Used != (workerpool.Cost{}) {
				t.Fatal(err, h.pool.Stats())
			}
			if err := h.close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// With one Worker, idle readers hold their own slots and bytes. Runnable work
// still progresses after repeated wakes.
func TestOneWorkerIdleReaders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var pool *workerpool.Pool
		runs := 0
		wait := func(context.Context) workerpool.Result { <-pool.Quiescing(); return workerpool.Result{} }
		limits := workerpool.Limits{Workers: 1, Receivers: 1, Streams: 1, Controls: 1, Queue: 4, Registrations: 8, Bytes: 16 * mib}
		h, err := open(t.Context(), config{limits: limits, plans: []plan{{"whistle", func(context.Context) (instance, error) {
			return instance{resource: &stub{closed: func() {}}, register: func(p *workerpool.Pool, _ int) error {
				pool = p
				for _, task := range []workerpool.Task{
					{ID: "receiver", Cost: workerpool.Cost{Receivers: 1, Bytes: 4 * mib}, Step: wait},
					{ID: "stream", Cost: workerpool.Cost{Streams: 1, Bytes: mib}, Step: wait},
					{ID: "work", Cost: workerpool.Cost{Workers: 1, Bytes: mib}, Step: func(context.Context) workerpool.Result { runs++; return workerpool.Result{} }},
				} {
					if err := p.Register(task); err != nil {
						return err
					}
				}
				return nil
			}}, nil
		}}}})
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- pool.Run(t.Context()) }()
		<-pool.Started()
		for want := 1; want <= 3; want++ {
			if want > 1 {
				if err := pool.Wake("work"); err != nil {
					t.Fatal(err)
				}
			}
			synctest.Wait()
			stats := pool.Stats()
			if runs != want || stats.Running != 2 || stats.Used != (workerpool.Cost{Streams: 1, Receivers: 1, Bytes: 5 * mib}) {
				t.Fatalf("run %d: %d %+v", want, runs, stats)
			}
		}
		pool.Quiesce()
		if err := <-done; err != nil || pool.Stats().Used != (workerpool.Cost{}) {
			t.Fatal(err)
		}
		if err := h.close(); err != nil {
			t.Fatal(err)
		}
	})
}

// With the only Worker held and a queue of one, repeated wakes of ten idle
// Tasks leave each pending exactly once. Each runs once after the release.
func TestQueueOverflowRunsOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		runs := map[string]int{}
		release := make(chan struct{})
		var holder int
		limits := workerpool.Limits{Workers: 1, Receivers: 0, Streams: 1, Controls: 1, Queue: 1, Registrations: 16, Bytes: mib}
		pool, err := workerpool.New(limits)
		if err != nil {
			t.Fatal(err)
		}
		if err := pool.Register(workerpool.Task{ID: "holder", Step: func(context.Context) workerpool.Result {
			mu.Lock()
			holder++
			hold := holder > 1
			mu.Unlock()
			if hold {
				<-release
			}
			return workerpool.Result{}
		}}); err != nil {
			t.Fatal(err)
		}
		ids := make([]string, 10)
		for i := range ids {
			ids[i] = fmt.Sprintf("idle-%d", i)
			if err := pool.Register(workerpool.Task{ID: ids[i], Step: func(context.Context) workerpool.Result {
				mu.Lock()
				runs[ids[i]]++
				mu.Unlock()
				return workerpool.Result{}
			}}); err != nil {
				t.Fatal(err)
			}
		}
		done := make(chan error, 1)
		go func() { done <- pool.Run(t.Context()) }()
		<-pool.Started()
		synctest.Wait()
		if err := pool.Wake("holder"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		for range 2 {
			for _, id := range ids {
				if err := pool.Wake(id); err != nil {
					t.Fatal(err)
				}
			}
		}
		synctest.Wait()
		if s := pool.Stats(); s.Pending != 10 || s.Running != 1 || s.Queued > 1 {
			t.Fatalf("overflow lost work: %+v", s)
		}
		close(release)
		synctest.Wait()
		for _, id := range ids {
			if runs[id] != 2 {
				t.Fatalf("%s ran %d times, want the initial step and one wake", id, runs[id])
			}
		}
		if s := pool.Stats(); s.Pending != 0 || s.Running != 0 {
			t.Fatalf("work left behind: %+v", s)
		}
		pool.Quiesce()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	})
}

// A transient fault retries later and leaves other work running. A terminal
// Result.Err stops admission and the join returns every reservation. RPC
// admission is independent of the background limits throughout.
func TestFailuresAndForeground(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		attempts, steady := 0, 0
		fatal := false
		terminal := errors.New("terminal")
		limits := workerpool.Limits{Workers: 1, Receivers: 0, Streams: 1, Controls: 1, Queue: 4, Registrations: 8, Bytes: mib}
		h, err := open(t.Context(), config{limits: limits, timeout: time.Second, plans: []plan{{"test", func(context.Context) (instance, error) {
			s := &stub{prefix: "/s/", closed: func() {}}
			return instance{resource: s, rpc: s, check: s.Ready, register: func(p *workerpool.Pool, _ int) error {
				for _, task := range []workerpool.Task{
					{ID: "flaky", Step: func(context.Context) workerpool.Result {
						mu.Lock()
						defer mu.Unlock()
						attempts++
						if attempts == 2 {
							return workerpool.Result{More: true, RetryAt: time.Now().Add(time.Second)}
						}
						if fatal {
							return workerpool.Result{Err: terminal}
						}
						return workerpool.Result{}
					}},
					{ID: "steady", Step: func(context.Context) workerpool.Result { mu.Lock(); steady++; mu.Unlock(); return workerpool.Result{} }},
				} {
					if err := p.Register(task); err != nil {
						return err
					}
				}
				return nil
			}}, nil
		}}}})
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- h.pool.Run(t.Context()) }()
		<-h.pool.Started()
		h.running.Store(true)
		synctest.Wait()
		if err := h.pool.Wake("flaky"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		// The transient failure waits for its retry while other work runs.
		before := steady
		for range 3 {
			if err := h.pool.Wake("steady"); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
		}
		if steady != before+3 || attempts != 2 || request(h, "/client", true) != 202 {
			t.Fatalf("transient failure blocked work: %d %d", steady, attempts)
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if attempts != 3 {
			t.Fatalf("retry ran %d times", attempts)
		}
		mu.Lock()
		fatal = true
		mu.Unlock()
		if err := h.pool.Wake("flaky"); err != nil {
			t.Fatal(err)
		}
		if err := <-done; !errors.Is(err, terminal) {
			t.Fatal(err)
		}
		if h.pool.Ready() || h.pool.Wake("steady") == nil || h.pool.Stats().Used != (workerpool.Cost{}) {
			t.Fatal("admission continued after a terminal failure")
		}
		h.running.Store(false)
		if err := h.close(); err != nil {
			t.Fatal(err)
		}
	})
}
