package host

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/anaregdesign/camp/workerpool"
)

func vectors(t *testing.T, prefix string, want int) []string {
	t.Helper()
	f, err := os.Open("testdata/scale.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if row, ok := strings.CutPrefix(scanner.Text(), prefix+" "); ok {
			rows = append(rows, row)
		}
	}
	if err := scanner.Err(); err != nil || len(rows) != want {
		t.Fatal(err, len(rows))
	}
	return rows
}

// Check real registrations and cleanup for every permutation of two
// independent Receivers and one ordinary task.
func TestCombinedBudget(t *testing.T) {
	for _, row := range vectors(t, "budget", 360) {
		var slots int
		var a, b, ordinary, capacity int64
		var want bool
		if _, err := fmt.Sscan(row, &slots, &a, &b, &ordinary, &capacity, &want); err != nil {
			t.Fatal(err)
		}
		costs := []workerpool.Cost{{Receivers: 1, Bytes: a}, {Receivers: 1, Bytes: b}, {Workers: 1, Bytes: ordinary}}
		for _, order := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
			limits := workerpool.DefaultLimits()
			limits.Receivers, limits.Workers, limits.Bytes = slots, 1, capacity
			c := config{limits: limits}
			opened, closed := 0, 0
			for _, i := range order {
				c.plans = append(c.plans, plan{product: products[i], open: func(context.Context) (instance, error) {
					opened++
					return instance{resource: &stub{closed: func() { closed++ }}, register: func(pool *workerpool.Pool, _ int) error {
						return pool.Register(workerpool.Task{ID: products[i], Cost: costs[i], Step: noopStep})
					}}, nil
				}})
			}
			h, err := open(t.Context(), c)
			if (err == nil) != want {
				t.Fatalf("case %s order %v: %v", row, order, err)
			}
			if h != nil {
				if h.active() || h.pool.Stats().Registered != 3 {
					t.Fatal("premature admission or missing task")
				}
				if err := h.close(); err != nil {
					t.Fatal(err)
				}
			}
			if opened != closed {
				t.Fatal("leaked resource", row, order)
			}
		}
	}
}

func TestStartupBoundary(t *testing.T) {
	for _, row := range vectors(t, "start", 60) {
		synctest.Test(t, func(t *testing.T) {
			var first, last, limit int
			var cancelled, failed, want bool
			if _, err := fmt.Sscan(row, &first, &last, &limit, &cancelled, &failed, &want); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			at := time.Now()
			var closes []int
			cfg := config{startup: time.Duration(limit) * time.Second}
			for i, delay := range []int{first, last} {
				cfg.plans = append(cfg.plans, plan{product: products[i], open: func(ctx context.Context) (instance, error) {
					if d, _ := ctx.Deadline(); !d.Equal(at.Add(cfg.startup)) {
						t.Fatal("deadline reset")
					}
					time.Sleep(time.Duration(delay) * time.Second)
					if i == 1 {
						if cancelled {
							cancel()
						}
						if failed {
							return instance{}, errors.New("partial startup failure")
						}
					}
					return instance{resource: &stub{closed: func() { closes = append(closes, i) }}}, nil
				}})
			}
			h, ln, err := startHost(ctx, cfg, at, nil)
			if ln != nil || (err == nil) != want || (h != nil) != want {
				t.Fatalf("row %s: %v", row, err)
			}
			if h != nil {
				if h.active() {
					t.Fatal("early readiness")
				}
				_ = h.close()
			}
			expected := []int{1, 0}
			if failed {
				expected = []int{0}
			}
			if !slices.Equal(closes, expected) {
				t.Fatal(row, closes)
			}
		})
	}
}

func TestStartupRollback(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var closed int
		cfg := config{tls: &tls.Config{}, startup: time.Second, plans: []plan{fake("/service/", func() { closed++ })}}
		listener := &failingListener{closed: make(chan struct{})}
		at := time.Now()
		time.Sleep(400 * time.Millisecond)
		h, ln, err := startHost(t.Context(), cfg, at, func(context.Context, string, string) (net.Listener, error) {
			time.Sleep(600 * time.Millisecond)
			return listener, nil
		})
		if h != nil || ln != nil || !errors.Is(err, context.DeadlineExceeded) || closed != 1 {
			t.Fatal(h, ln, err, closed)
		}
		select {
		case <-listener.closed:
		default:
			t.Fatal("leaked late listener")
		}
	})
}

func TestProductHandoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		ready := make(chan struct{})
		closed := false
		h := host{close: func() error { closed = true; return nil }}
		h.instances = []instance{
			{handoff: func(c context.Context) error {
				if c != ctx {
					return errors.New("unexpected budget")
				}
				<-ready
				<-c.Done()
				return c.Err()
			}},
			{handoff: func(c context.Context) error {
				if c != ctx || closed || c.Err() != nil {
					t.Error("late or replaced deadline")
				}
				close(ready)
				return nil
			}},
		}
		err := h.finishShutdown(ctx, nil, nil)
		if !closed || !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "release unconfirmed") {
			t.Fatal(closed, err)
		}
	})
}

// Lost routes are joined before replacement planning. An ACK is not a
// connection barrier; require a live witness within the original case deadline.
func observeStreamFootprint(ctx context.Context, done <-chan error, sample func() (int, int, error)) (int, int, error) {
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	for {
		logical, physical, err := sample()
		if err != nil {
			return logical, physical, err
		}
		if err := ctx.Err(); err != nil {
			return logical, physical, err
		}
		if logical != 1 || physical < 0 || physical > 9 {
			return logical, physical, fmt.Errorf("unexpected stream usage: logical=%d physical=%d", logical, physical)
		}
		select {
		case err := <-done:
			return logical, physical, fmt.Errorf("host exited during stream observation: %v", err)
		default:
		}
		if physical != 0 {
			return logical, physical, nil
		}
		select {
		case <-ctx.Done():
			return logical, physical, ctx.Err()
		case err := <-done:
			return logical, physical, fmt.Errorf("host exited during stream observation: %v", err)
		case <-tick.C:
		}
	}
}

func TestStreamFootprint(t *testing.T) {
	for _, q := range []struct {
		name    string
		samples [][2]int
		wantErr bool
	}{
		{"rebind", [][2]int{{1, 0}, {1, 0}, {1, 9}}, false},
		{"physical-overbound", [][2]int{{1, 0}, {1, 10}}, true},
		{"logical-overbound", [][2]int{{2, 1}}, true},
		{"missing-logical", [][2]int{{0, 1}}, true},
	} {
		t.Run(q.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				at := 0
				logical, physical, err := observeStreamFootprint(t.Context(), nil, func() (int, int, error) {
					if at == len(q.samples) {
						t.Fatal("discarded an invalid stream observation")
					}
					s := q.samples[at]
					at++
					return s[0], s[1], nil
				})
				if (err != nil) != q.wantErr || at != len(q.samples) {
					t.Fatal(logical, physical, err, at)
				}
			})
		})
	}
	t.Run("never-live", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			_, _, err := observeStreamFootprint(ctx, nil, func() (int, int, error) { return 1, 0, nil })
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal(err)
			}
		})
	})
	t.Run("late-live", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		_, _, err := observeStreamFootprint(ctx, nil, func() (int, int, error) {
			cancel()
			return 1, 1, nil
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	})
	t.Run("host-exit", func(t *testing.T) {
		for _, physical := range []int{0, 1} {
			for _, closed := range []bool{false, true} {
				done := make(chan error, 1)
				if closed {
					close(done)
				} else {
					done <- nil
				}
				_, _, err := observeStreamFootprint(t.Context(), done, func() (int, int, error) { return 1, physical, nil })
				if err == nil || !strings.Contains(err.Error(), "host exited") {
					t.Fatal(physical, closed, err)
				}
			}
		}
	})
}
