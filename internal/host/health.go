package host

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// The health listener can answer while runtimes open. Publishing the host
// only after registration keeps checks away from partially opened products.
type probes struct {
	target   atomic.Pointer[host]
	server   *http.Server
	done     chan struct{}
	err      error // published by closing done
	mu       sync.Mutex
	draining bool
	last     *probeResult
}

type probeResult struct {
	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
	ok     bool
	until  time.Time
}

func newProbes(timeout time.Duration) *probes {
	p := &probes{done: make(chan struct{})}
	p.server = &http.Server{Handler: p, DisableGeneralOptionsHandler: true, ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 2 * time.Second,
		WriteTimeout: timeout + time.Second, IdleTimeout: 5 * time.Second, MaxHeaderBytes: 4096}
	return p
}

func (p *probes) serve(ln net.Listener, stopStartup context.CancelFunc) {
	if err := p.server.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		p.err = err
	}
	close(p.done)
	stopStartup()
}

func (p *probes) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	path := r.URL.EscapedPath()
	switch {
	case path != "/readyz" && path != "/livez":
		w.WriteHeader(http.StatusNotFound)
	case r.Method != http.MethodGet && r.Method != http.MethodHead:
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
	case path == "/readyz" && !p.ready(r.Context()):
		w.WriteHeader(http.StatusServiceUnavailable)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (p *probes) ready(ctx context.Context) bool {
	h := p.target.Load()
	if h == nil || !h.active() || ctx.Err() != nil {
		return false
	}
	result := p.acquire(h)
	if result == nil {
		return false
	}
	select {
	case <-ctx.Done():
		return false
	case <-result.done:
	case <-result.ctx.Done():
		// Completion also releases the timer. Only published results count.
		select {
		case <-result.done:
		default:
			return false
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return !p.draining && result.ok && h.active()
}

func (p *probes) acquire(h *host) *probeResult {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.draining {
		return nil
	}
	if last := p.last; last != nil {
		select {
		case <-last.done:
			if time.Now().Before(last.until) {
				return last
			}
		default:
			return last
		}
	}
	// A disconnected caller cannot cancel a check shared with other callers.
	ctx, cancel := context.WithTimeout(context.Background(), h.timeout)
	r := &probeResult{ctx: ctx, cancel: cancel, done: make(chan struct{})}
	p.last = r
	go func() {
		defer cancel()
		ok := h.ready(ctx)
		now := time.Now()
		deadline, _ := ctx.Deadline()
		r.ok = ok && ctx.Err() == nil && now.Before(deadline)
		r.until = now.Add(time.Second)
		close(r.done)
	}()
	return r
}

func (p *probes) drain() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.draining = true
	if p.last != nil {
		p.last.cancel()
	}
}

// Join even a canceled check before handoff or Close. The process supervisor
// enforces the hard shutdown deadline without freeing a borrowed client.
func (p *probes) shutdown(ctx context.Context) error {
	p.drain()
	err := p.server.Shutdown(ctx)
	<-p.done
	if p.last != nil {
		<-p.last.done
	}
	return errors.Join(err, p.err)
}
