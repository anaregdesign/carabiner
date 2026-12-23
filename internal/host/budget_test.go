package host

import (
	"context"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/anaregdesign/camp/workerpool"
)

// All three registrations borrow the host pool. Compare an idle and a
// saturated process as only the number of registered destinations changes.
func TestSharedBudget(t *testing.T) {
	for _, count := range []int{1, 10} {
		t.Run(fmt.Sprintf("%d", count), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				limits := workerpool.Limits{Workers: 8, Streams: 4, Controls: 4, Queue: 1, Registrations: 200, Bytes: 256 << 20}
				c := config{limits: limits, timeout: time.Second}
				unblock := make(chan struct{})
				var ids []string
				var calls int
				gate := make(chan string, 200)
				for i, product := range products {
					cost := []workerpool.Cost{{Workers: 1}, {Streams: 1}, {Controls: 1}}[i]
					cost.Bytes = 1024
					c.plans = append(c.plans, plan{product, func(context.Context) (instance, error) {
						return instance{resource: &stub{closed: func() {}}, register: func(pool *workerpool.Pool, _ int) error {
							for j := range count {
								for k := range 4 {
									name := fmt.Sprintf("n%d", j)
									id := fmt.Sprintf("%s.%s.%d", product, name, k)
									ids = append(ids, id)
									if err := pool.Register(workerpool.Task{ID: id, Path: []string{product, name}, Cost: cost, Step: func(ctx context.Context) workerpool.Result {
										gate <- id
										select {
										case <-unblock:
										case <-ctx.Done():
										}
										return workerpool.Result{}
									}}); err != nil {
										return err
									}
								}
							}
							return nil
						}}, nil
					}})
				}
				h, err := open(ctx, c)
				if err != nil {
					t.Fatal(err)
				}
				defer h.close()
				go func() {
					if err := h.pool.Run(ctx); err != nil {
						t.Error(err)
					}
				}()
				<-h.pool.Started()
				synctest.Wait()
				busy := h.pool.Stats()
				workers := min(4*count, 8)
				expected := workerpool.Cost{Workers: workers, Streams: 4, Controls: 4, Bytes: int64((workers + 8) * 1024)}
				if busy.Registered != 12*count || busy.Used != expected || busy.Queued > limits.Queue || busy.Running != workers+8 {
					t.Fatalf("shared capacity %+v", busy)
				}
				close(unblock)
				synctest.Wait()
				seen := make(map[string]int)
				checkIdle := func() {
					t.Helper()
					s := h.pool.Stats()
					if s.Used != (workerpool.Cost{}) || s.Running != 0 || s.Pending != 0 || s.Queued > limits.Queue || !s.Ready {
						t.Fatalf("idle capacity %+v", s)
					}
					for len(gate) > 0 {
						seen[<-gate]++
					}
					calls++
					for _, id := range ids {
						if seen[id] != calls {
							t.Fatalf("unserved or repeated task %s: %d", id, seen[id])
						}
					}
				}
				checkIdle()
				for _, id := range ids {
					if err := h.pool.Wake(id); err != nil {
						t.Fatal(err)
					}
				}
				synctest.Wait()
				checkIdle()
				t.Logf("saturated: %+v, idle: %+v", busy, h.pool.Stats())
			})
		})
	}
}
