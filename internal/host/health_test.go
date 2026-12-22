package host

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/anaregdesign/camp/workerpool"
)

func status(t *testing.T, h http.Handler, method, path string) int {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
	if w.Body.Len() != 0 || w.Header().Get("Cache-Control") != "no-store" || w.Code == 405 && w.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("unexpected probe response: %d %q %q", w.Code, w.Body.String(), w.Header())
	}
	return w.Code
}

type delivery struct {
	*receiverRuntime
	storage, workers bool
}

func (d *delivery) Ready(context.Context) bool        { return d.storage && d.workers }
func (d *delivery) StorageReady(context.Context) bool { return d.storage }

func TestProbeOracle(t *testing.T) {
	f, err := os.Open("testdata/probes.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewScanner(f)
	seen := map[string]bool{}
	for rows.Scan() {
		var role string
		var storage, healthy, active, drain, want bool
		if _, err := fmt.Sscan(rows.Text(), &role, &storage, &healthy, &active, &drain, &want); err != nil {
			t.Fatal(err)
		}
		seen[rows.Text()] = true
		runtime := &delivery{receiverRuntime: &receiverRuntime{stub: &stub{prefix: "/whistle/", closed: func() {}}, bytes: 1, run: noopStep}, storage: storage, workers: healthy}
		cfg := config{timeout: time.Second, limits: workerpool.DefaultLimits(), plans: []plan{{product: "whistle", open: func(context.Context) (instance, error) {
			return whistleInstance(runtime, role != "worker", role != "serve"), nil
		}}}}
		h, err := open(t.Context(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		p := newProbes(cfg.timeout)
		p.target.Store(h)
		h.running.Store(true)
		if (h.pool != nil) != (role != "serve") || (len(h.handlers) != 0) != (role != "worker") {
			t.Fatal("role", rows.Text())
		}
		var done chan error
		if h.pool != nil && active {
			done = make(chan error, 1)
			go func() { done <- h.pool.Run(t.Context()) }()
			<-h.pool.Started()
		}
		if drain {
			p.drain()
		}
		for _, m := range []string{"GET", "HEAD"} {
			got := status(t, p, m, "/readyz")
			if got != 503 && got != 204 || (got == 204) != want || status(t, p, m, "/livez") != 204 {
				t.Fatalf("%s: %s -> %d", rows.Text(), m, got)
			}
		}
		if h.pool != nil {
			h.pool.Drain()
			if done != nil {
				if err := <-done; err != nil {
					t.Fatal(err)
				}
			}
			if status(t, p, "GET", "/readyz") != 503 {
				t.Fatal("cached pool exit")
			}
		}
		if err := h.close(); err != nil {
			t.Fatal(err)
		}
	}
	if rows.Err() != nil || len(seen) != 48 {
		t.Fatal(rows.Err(), len(seen))
	}
}

func TestProbeBudgetAndRecovery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := &host{config: config{timeout: 2 * time.Second}}
		p := newProbes(h.timeout)
		first := time.Now()
		calls := 0
		h.instances = []instance{{check: func(ctx context.Context) bool {
			calls++
			if calls == 1 {
				time.Sleep(time.Second)
			}
			return true
		}}, {check: func(ctx context.Context) bool {
			if calls == 1 {
				if end, _ := ctx.Deadline(); end != first.Add(2*time.Second) {
					t.Error("budget reset")
				}
				<-ctx.Done()
				time.Sleep(300 * time.Millisecond)
			}
			return true
		}}}
		ready := func() int { return status(t, p, "GET", "/readyz") }
		if ready() != 503 || status(t, p, "HEAD", "/livez") != 204 {
			t.Fatal("startup")
		}
		p.target.Store(h)
		h.running.Store(true)
		for _, path := range []string{"/metrics", "/whistle/metrics", "/whistle/Publish", "/readyz/", "/%72eadyz", "/healthz"} {
			if status(t, p, "GET", path) != 404 {
				t.Fatal(path)
			}
		}
		if status(t, p, "POST", "/livez") != 405 || status(t, p, "PUT", "/readyz") != 405 || status(t, p, "GET", "/livez") != 204 || calls != 0 {
			t.Fatal("unexpected check")
		}
		var wg sync.WaitGroup
		for range 32 {
			wg.Go(func() {
				if ready() != 503 {
					t.Error("timeout accepted")
				}
			})
		}
		wg.Wait()
		if time.Since(first) != 2*time.Second || ready() != 503 {
			t.Fatal("unbounded check")
		}
		time.Sleep(300 * time.Millisecond)
		synctest.Wait()
		time.Sleep(time.Second - time.Nanosecond)
		if ready() != 503 || calls != 1 {
			t.Fatal("uncached failure", calls)
		}
		time.Sleep(time.Nanosecond)
		if ready() != 204 || ready() != 204 || calls != 2 {
			t.Fatal("recovery", calls)
		}
		p.drain()
		if ready() != 503 || status(t, p, "GET", "/livez") != 204 || calls != 2 {
			t.Fatal("cached drain")
		}
	})
}

func TestProbeLifecycle(t *testing.T) {
	for _, failure := range []bool{false, true} {
		ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
		defer stop()
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		allow := make(chan struct{})
		var closed atomic.Bool
		cfg := config{healthAddr: ln.Addr().String(), startup: time.Second * 3, timeout: time.Second, grace: time.Second,
			plans: []plan{{product: "test", open: func(ctx context.Context) (instance, error) {
				select {
				case <-allow:
				case <-ctx.Done():
					return instance{}, ctx.Err()
				}
				return instance{resource: &stub{closed: func() { closed.Store(true) }}, check: func(context.Context) bool { return true }}, nil
			}}}}
		done := make(chan error, 1)
		go func() {
			done <- run(ctx, cfg, time.Now(), func(context.Context, string, string) (net.Listener, error) { return ln, nil })
		}()
		check := func(path string, want int) {
			t.Helper()
			for {
				req, err := http.NewRequestWithContext(ctx, "GET", "http://"+ln.Addr().String()+path, nil)
				if err != nil {
					t.Fatal(err)
				}
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				body, err := io.ReadAll(resp.Body)
				resp.Body.Close()
				if err != nil || len(body) != 0 {
					t.Fatal("probe payload", err, string(body))
				}
				if resp.StatusCode == want {
					return
				}
				if want != 204 || resp.StatusCode != 503 {
					t.Fatal(resp.StatusCode, path)
				}
				time.Sleep(time.Millisecond)
			}
		}
		check("/livez", 204)
		check("/readyz", 503)
		close(allow)
		check("/readyz", 204)
		if failure {
			ln.Close()
		} else {
			stop()
		}
		if err := <-done; !closed.Load() || failure != errors.Is(err, net.ErrClosed) || !failure && err != nil {
			t.Fatal("listener lifecycle", failure, err)
		}
	}
}

func TestProbeCancellationAndJoin(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := &host{config: config{timeout: 2 * time.Second}}
		h.running.Store(true)
		p := newProbes(h.timeout)
		p.target.Store(h)
		// Use a completed listener to isolate the check join from HTTP shutdown.
		close(p.done)
		started := make(chan struct{})
		canceled := make(chan struct{})
		resume := make(chan struct{})
		h.instances = []instance{{check: func(ctx context.Context) bool {
			close(started)
			<-ctx.Done()
			close(canceled)
			<-resume
			return true
		}}}
		ctx, disconnect := context.WithCancel(t.Context())
		first, second := make(chan bool, 1), make(chan bool, 1)
		go func() { first <- p.ready(ctx) }()
		<-started
		go func() { second <- p.ready(t.Context()) }()
		synctest.Wait()
		disconnect()
		if <-first {
			t.Fatal("accepted disconnected request")
		}
		synctest.Wait()
		select {
		case <-canceled:
			t.Fatal("disconnect canceled a shared probe")
		default:
		}
		joined := make(chan error, 1)
		go func() { joined <- p.shutdown(t.Context()) }()
		<-canceled
		if <-second {
			t.Fatal("accepted draining request")
		}
		synctest.Wait()
		select {
		case <-joined:
			t.Fatal("shutdown returned before check")
		default:
		}
		close(resume)
		if err := <-joined; err != nil {
			t.Fatal(err)
		}
	})
}
