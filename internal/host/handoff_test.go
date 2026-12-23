package host

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/anaregdesign/camp/workerpool"
)

func TestHandoffOracle(t *testing.T) {
	file, err := os.Open("testdata/handoff.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	n := 0
	for lines.Scan() {
		var bits int
		var release, clean bool
		if _, e := fmt.Sscan(lines.Text(), &bits, &release, &clean); e != nil || bits != n {
			t.Fatal(lines.Text(), e)
		}
		n++
		fault := func(bit int) error {
			if bits&(1<<bit) != 0 {
				return fmt.Errorf("fault %d", bit)
			}
			return nil
		}
		var released, closed int
		h := &host{instances: make([]instance, 1), close: func() error { closed++; return fault(5) }}
		if bits&2 != 0 {
			h.instances[0].handoff = func(ctx context.Context) error {
				if closed != 0 || ctx.Err() != nil {
					t.Error("invalid handoff", bits)
				}
				released++
				return fault(4)
			}
		}
		budget := time.Minute
		if bits&8 != 0 {
			budget = 0
		}
		ctx, cancel := context.WithTimeout(t.Context(), budget)
		err := h.finishShutdown(ctx, fault(0), fault(2))
		cancel()
		if closed != 1 || released > 1 || (released == 1) != release || (err == nil) != clean {
			t.Errorf("%s got %d handoffs, %d closes and %v", lines.Text(), released, closed, err)
		}
	}
	if lines.Err() != nil || n != 64 {
		t.Fatal(n, lines.Err())
	}
}

// Exercise the real host, including the interval after admission stops and
// before an already-running task returns. No wall-clock sleeps are needed.
func TestJoinedHandoff(t *testing.T) {
	for _, kind := range []string{"signal", "worker", "failure", "timeout", "handoff-timeout", "handoff-error"} {
		t.Run(kind, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, stop := context.WithCancel(t.Context())
				defer stop()
				var finished, returned bool
				var closed atomic.Bool
				failure := errors.New("failure")
				cfg := config{limits: workerpool.DefaultLimits(), grace: time.Second}
				s := &stub{prefix: "/rpc/", closed: func() {
					if !finished || closed.Load() {
						t.Error("client closed early or twice")
					}
					closed.Store(true)
				}}
				var p *workerpool.Pool
				cfg.plans = []plan{{product: "whistle", open: func(context.Context) (instance, error) {
					in := instance{resource: s}
					if kind != "worker" {
						in.rpc = s
					}
					in.register = func(pool *workerpool.Pool, _ int) error {
						p = pool
						return pool.Register(workerpool.Task{ID: "task", Step: func(ctx context.Context) workerpool.Result {
							defer func() { finished = true }()
							stop()
							<-pool.Quiescing()
							if pool.Ready() || pool.Wake("task") != workerpool.ErrStopped || ctx.Err() != nil {
								t.Error("invalid barrier")
							}
							if kind == "failure" {
								return workerpool.Result{Err: failure}
							}
							if kind == "timeout" {
								<-ctx.Done()
								time.Sleep(time.Second)
							}
							return workerpool.Result{}
						}})
					}
					in.handoff = func(ctx context.Context) error {
						if !finished || returned || closed.Load() || (in.rpc != nil && !s.drained.Load()) || ctx.Err() != nil {
							t.Error("invalid order")
						}
						select {
						case <-p.Done():
						default:
							t.Error("early handoff")
						}
						returned = true
						if kind == "handoff-timeout" {
							<-ctx.Done()
							return ctx.Err()
						}
						if kind == "handoff-error" {
							return failure
						}
						return nil
					}
					return in, nil
				}}}
				h, err := open(ctx, cfg)
				if err != nil {
					t.Fatal(err)
				}
				err = h.run(ctx, nil)
				if kind == "timeout" {
					if closed.Load() || !errors.Is(err, context.DeadlineExceeded) {
						t.Fatal("forced stop", err)
					}
					<-p.Done()
				}
				if kind == "handoff-timeout" && !errors.Is(err, context.DeadlineExceeded) {
					t.Fatal(err)
				}
				if (kind == "failure" || kind == "handoff-error") && !errors.Is(err, failure) {
					t.Fatal(err)
				}
				if (kind == "signal" || kind == "worker") && err != nil {
					t.Fatal(err)
				}
				synctest.Wait()
				if !closed.Load() || returned != (kind != "failure" && kind != "timeout") {
					t.Fatal("closed", closed.Load(), "released", returned)
				}
			})
		})
	}
}
