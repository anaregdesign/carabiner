package host

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"testing"
	"testing/synctest"

	"github.com/anaregdesign/camp/workerpool"
)

type receiverRuntime struct {
	*stub
	members   int
	bytes     int64
	duplicate bool
	calls     int
	workers   int
	run       func(context.Context) workerpool.Result
}

func (r *receiverRuntime) StorageReady(context.Context) bool        { return true }
func (r *receiverRuntime) ReleaseAssignments(context.Context) error { return nil }
func (r *receiverRuntime) RegisterWorkers(p *workerpool.Pool, workers int) error {
	r.calls++
	r.workers = workers
	task := workerpool.Task{ID: "whistle/receiver", Path: []string{"whistle", "receiver"}, Step: r.run, Cost: workerpool.Cost{Receivers: 1, Bytes: r.bytes}}
	if err := p.Register(task); err != nil {
		return err
	}
	if r.duplicate {
		task.ID = "whistle/duplicate"
		return p.Register(task)
	}
	for i := range r.members {
		name := fmt.Sprintf("ns%d", i/4)
		if err := p.Register(workerpool.Task{ID: fmt.Sprintf("whistle/%s/%d", name, i), Path: []string{"whistle", name}, Cost: workerpool.Cost{Workers: 1}, Step: noopStep}); err != nil {
			return err
		}
	}
	return nil
}
func noopStep(context.Context) workerpool.Result { return workerpool.Result{} }

func receiverConfig(r *receiverRuntime, mode string, other, budget int64, reverse bool, step func(context.Context) workerpool.Result) config {
	limits := workerpool.Limits{Receivers: 1, Workers: 1, Streams: 1, Controls: 1, Registrations: 256, Queue: 1, Bytes: budget}
	plans := []plan{
		{"whistle", func(context.Context) (instance, error) {
			return whistleInstance(r, mode != "worker", mode != "serve"), nil
		}},
		{"searchlight", func(context.Context) (instance, error) {
			return instance{resource: &stub{closed: func() {}}, register: func(p *workerpool.Pool, _ int) error {
				return p.Register(workerpool.Task{ID: "searchlight/update", Path: []string{"searchlight"}, Cost: workerpool.Cost{Workers: 1, Bytes: other}, Step: step})
			}}, nil
		}},
	}
	if mode == "serve" {
		return config{limits: limits, plans: plans[:1]}
	}
	if reverse {
		plans[0], plans[1] = plans[1], plans[0]
	}
	return config{limits: limits, plans: plans}
}

func TestWhistleWorkersForwarded(t *testing.T) {
	for _, mode := range []string{"serve", "worker", "all"} {
		for _, workers := range []int{1, 2, 7} {
			t.Run(fmt.Sprintf("%s/%d", mode, workers), func(t *testing.T) {
				r := &receiverRuntime{stub: &stub{prefix: "/whistle/", closed: func() {}}, bytes: 1, run: noopStep}
				limits := workerpool.DefaultLimits()
				limits.Workers = workers
				c := config{limits: limits, plans: []plan{{"whistle", func(context.Context) (instance, error) {
					return whistleInstance(r, mode != "worker", mode != "serve"), nil
				}}}}
				h, err := open(t.Context(), c)
				if err != nil {
					t.Fatal(err)
				}
				wantCalls, wantWorkers := 1, workers
				if mode == "serve" {
					wantCalls, wantWorkers = 0, 0
				}
				if r.calls != wantCalls || r.workers != wantWorkers {
					t.Fatalf("calls=%d workers=%d; want %d, %d", r.calls, r.workers, wantCalls, wantWorkers)
				}
				if err := h.close(); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestReceiverOracle(t *testing.T) {
	f, err := os.Open("testdata/receiver.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewScanner(f)
	seen := map[string]bool{}
	for rows.Scan() {
		var mode string
		var n, receivers int
		var b, other, budget int64
		var dup, accept bool
		if _, err := fmt.Sscan(rows.Text(), &mode, &n, &b, &other, &budget, &dup, &receivers, &accept); err != nil {
			t.Fatal(err)
		}
		seen[rows.Text()] = true
		for _, reverse := range []bool{false, true} {
			closed := 0
			r := &receiverRuntime{stub: &stub{prefix: "/whistle/", closed: func() { closed++ }}, members: n, bytes: b, duplicate: dup, run: noopStep}
			c := receiverConfig(r, mode, other, budget, reverse, noopStep)
			h, e := open(t.Context(), c)
			if (e == nil) != accept {
				t.Fatalf("case %s reverse %v: %v", rows.Text(), reverse, e)
			}
			if e == nil {
				hooks := 0
				for _, in := range h.instances {
					if in.handoff != nil {
						hooks++
					}
				}
				if r.calls != receivers || hooks != receivers || (h.pool == nil) != (mode == "serve") || r.workers != receivers*c.limits.Workers {
					t.Fatalf("case %s: calls %d, workers %d", rows.Text(), r.calls, r.workers)
				}
				if err := h.close(); err != nil {
					t.Fatal(err)
				}
			}
			if closed > 1 || (accept && closed != 1) {
				t.Fatalf("cleanup count %d", closed)
			}
		}
	}
	if rows.Err() != nil || len(seen) != 432 {
		t.Fatal(len(seen), rows.Err())
	}
}

// A receiver keeps its byte reservation until quiesce. Every other slot
// remains available and the same task can make progress after a wake.
func TestWaitingReceiver(t *testing.T) {
	for _, n := range []int{1, 16, 128} {
		synctest.Test(t, func(t *testing.T) {
			progress := 0
			finished := false
			var pool *workerpool.Pool
			r := &receiverRuntime{stub: &stub{prefix: "/whistle/", closed: func() {
				if !finished {
					t.Error("unjoined receiver")
				}
			}}, members: n, bytes: 8 << 20,
				run: func(ctx context.Context) workerpool.Result {
					select {
					case <-pool.Quiescing():
					case <-ctx.Done():
					}
					finished = true
					return workerpool.Result{}
				}}
			c := receiverConfig(r, "all", 1024, r.bytes+1024, false, func(context.Context) workerpool.Result { progress++; return workerpool.Result{} })
			h, err := open(t.Context(), c)
			if err != nil {
				t.Fatal(err)
			}
			pool = h.pool
			done := make(chan error, 1)
			go func() { done <- pool.Run(t.Context()) }()
			<-pool.Started()
			for want := 1; want <= 2; want++ {
				if want == 2 {
					if err := pool.Wake("searchlight/update"); err != nil {
						t.Fatal(err)
					}
				}
				synctest.Wait()
				stats := pool.Stats()
				if progress != want || !stats.Ready || stats.Running != 1 || stats.Used != (workerpool.Cost{Receivers: 1, Bytes: r.bytes}) || stats.Registered != n+2 {
					t.Fatalf("%d members, progress %d: %+v", n, progress, stats)
				}
			}
			pool.Quiesce()
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if !finished || pool.Stats().Used != (workerpool.Cost{}) {
				t.Fatal("receiver retained")
			}
			if err := h.close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
