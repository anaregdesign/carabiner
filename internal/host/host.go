package host

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/anaregdesign/camp/workerpool"
)

type host struct {
	config
	instances []instance
	handlers  map[string]http.Handler
	pool      *workerpool.Pool
	running   atomic.Bool
	close     func() error
}

func open(ctx context.Context, c config) (*host, error) {
	h := &host{config: c, handlers: make(map[string]http.Handler)}
	h.close = sync.OnceValue(func() error {
		var err error
		if h.pool != nil {
			h.pool.Drain()
			<-h.pool.Done()
		}
		for i := len(h.instances) - 1; i >= 0; i-- {
			err = errors.Join(err, h.instances[i].resource.Close())
		}
		return err
	})
	for _, p := range c.plans {
		in, e := p.open(ctx)
		if e != nil {
			return nil, errors.Join(fmt.Errorf("open %s: %w", p.product, e), h.close())
		}
		h.instances = append(h.instances, in)
		if in.register != nil {
			if h.pool == nil {
				h.pool, e = workerpool.New(c.limits)
				if e != nil {
					return nil, errors.Join(e, h.close())
				}
			}
			if err := in.register(h.pool); err != nil {
				return nil, errors.Join(fmt.Errorf("register %s: %w", p.product, err), h.close())
			}
		}
		if in.rpc != nil {
			if err := h.mount(p, in.rpc); err != nil {
				return nil, errors.Join(err, h.close())
			}
		}
	}
	return h, nil
}
func (h *host) mount(p plan, r service) error {
	routes := h.handlers
	prefix, handler := r.Handler()
	path := "/" + p.product + "/metrics"
	if handler == nil || len(prefix) < 3 || prefix[0] != '/' || !strings.HasSuffix(prefix, "/") || strings.Count(prefix, "/") != 2 || routes[prefix] != nil || routes[path] != nil {
		return errors.New("invalid or duplicate product registration")
	}
	routes[prefix] = handler
	if m := r.Metrics(); m != nil {
		routes[path] = http.StripPrefix("/"+p.product, m)
	}
	return nil
}
func (h *host) active() bool {
	return h.running.Load() && (h.pool == nil || h.pool.Ready())
}
func (h *host) ready(parent context.Context) bool {
	if !h.active() {
		return false
	}
	ctx, cancel := context.WithTimeout(parent, h.timeout)
	defer cancel()
	for _, in := range h.instances {
		if in.check != nil && !in.check(ctx) {
			return false
		}
	}
	end, _ := ctx.Deadline()
	return ctx.Err() == nil && time.Now().Before(end) && h.active()
}
func (h *host) probe(w http.ResponseWriter, r *http.Request, id string) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.WriteHeader(405)
		return
	}
	if !h.probes[id] {
		w.WriteHeader(403)
		return
	}
	opts := x509.VerifyOptions{Roots: h.probeCA, Intermediates: x509.NewCertPool(), KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	for _, cert := range r.TLS.PeerCertificates[1:] {
		opts.Intermediates.AddCert(cert)
	}
	if _, err := r.TLS.PeerCertificates[0].Verify(opts); err != nil {
		w.WriteHeader(403)
		return
	}
	if r.URL.Path == "/readyz" && !h.ready(r.Context()) {
		w.WriteHeader(503)
		return
	}
	w.WriteHeader(204)
}
func (h *host) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.TLS == nil || len(r.TLS.VerifiedChains) == 0 || len(r.TLS.PeerCertificates) == 0 || len(r.TLS.PeerCertificates[0].URIs) != 1 || r.TLS.PeerCertificates[0].URIs[0] == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	id := r.TLS.PeerCertificates[0].URIs[0].String()
	if !identity(id) {
		w.WriteHeader(401)
		return
	}
	path := r.URL.Path
	if path != r.URL.EscapedPath() {
		http.NotFound(w, r)
		return
	}
	if path == "/livez" || path == "/readyz" {
		h.probe(w, r, id)
		return
	}
	if !h.active() {
		w.WriteHeader(503)
		return
	}
	routes := h.handlers
	if m := routes[path]; m != nil && strings.HasSuffix(path, "/metrics") {
		if r.Method != "GET" && r.Method != "HEAD" {
			w.WriteHeader(405)
			return
		}
		m.ServeHTTP(w, r)
		return
	}
	service, method, ok := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	handler := routes["/"+service+"/"]
	if !ok || method == "" || strings.Contains(method, "/") || handler == nil {
		http.NotFound(w, r)
		return
	}
	handler.ServeHTTP(w, r)
}

// Run owns one process lifetime. If shutdown expires, the caller must exit.
// Unfinished users keep their clients until the process exits.
func Run(ctx context.Context) error {
	c, e := load(os.LookupEnv)
	if e != nil {
		return e
	}
	startup, cancel := context.WithTimeout(ctx, 60*time.Second)
	h, e := open(startup, c)
	cancel()
	if e != nil {
		return e
	}
	var ln net.Listener
	if c.tls != nil {
		ln, e = net.Listen("tcp", c.addr)
		if e != nil {
			return errors.Join(e, h.close())
		}
	}
	return h.run(ctx, ln)
}
func (h *host) run(ctx context.Context, ln net.Listener) error {
	workers, cancel := context.WithCancel(context.Background())
	defer cancel()
	var group sync.WaitGroup
	failed := make(chan error, 1)
	fail := func(e error) {
		if h.running.Swap(false) {
			failed <- e
		}
	}
	h.running.Store(true)
	var poolErr error
	if h.pool != nil {
		group.Go(func() {
			poolErr = h.pool.Run(workers)
			fail(errors.New("worker pool exited"))
		})
		<-h.pool.Started()
	}
	requests, abort := context.WithCancel(context.Background())
	defer abort()
	server := &http.Server{Handler: h, TLSConfig: h.tls,
		BaseContext:       func(net.Listener) context.Context { return requests },
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 35 * time.Second, IdleTimeout: time.Minute, MaxHeaderBytes: 16 << 10,
	}
	var listenerErr error
	if ln != nil {
		group.Go(func() {
			err := server.ServeTLS(ln, "", "")
			if !errors.Is(err, http.ErrServerClosed) {
				listenerErr = err
			}
			fail(err)
		})
	}
	var cause error
	select {
	case cause = <-failed:
	case <-ctx.Done():
		if !h.running.Swap(false) {
			cause = <-failed
		}
	}
	deadline, stop := context.WithTimeout(context.Background(), h.grace)
	defer stop()
	if h.pool != nil {
		if cause != nil {
			h.pool.Drain()
		} else {
			h.pool.Quiesce()
			// Reserve part of the one shutdown budget for cancellation,
			// final assignment release and closing the runtime.
			end, _ := deadline.Deadline()
			timer := time.AfterFunc(time.Until(end)-min(time.Second, h.grace/5), h.pool.Drain)
			defer timer.Stop()
		}
	}
	done := make(chan error, 1)
	go func() {
		for _, in := range h.instances {
			if in.rpc != nil {
				in.rpc.Drain()
			}
		}
		if ln != nil {
			if err := server.Shutdown(deadline); err != nil {
				done <- errors.Join(cause, err)
				return
			}
		}
		group.Wait()
		// Both exits are visible after the join, even when the shutdown
		// signal closed admission before the listener reported its error.
		reason := cause
		if reason == nil {
			reason = listenerErr
		}
		done <- h.finishShutdown(deadline, reason, poolErr)
	}()
	select {
	case err := <-done:
		if shutdownError(deadline) == nil {
			return err
		}
	case <-deadline.Done():
	}
	cancel()
	abort()
	_ = server.Close()
	return errors.Join(cause, context.DeadlineExceeded)
}

// A late timer callback must not extend the deadline.
func shutdownError(ctx context.Context) error {
	if end, ok := ctx.Deadline(); ok && !time.Now().Before(end) {
		return context.DeadlineExceeded
	}
	return ctx.Err()
}

// Called only after HTTP shutdown and the worker join. A failed or late
// shutdown falls back to lease expiry. Never retry an ambiguous handoff.
func (h *host) finishShutdown(ctx context.Context, cause, poolErr error) error {
	err := errors.Join(cause, poolErr)
	if err == nil {
		for _, in := range h.instances {
			if in.handoff == nil {
				continue
			}
			if shutdownError(ctx) != nil {
				break
			}
			if e := in.handoff(ctx); e != nil {
				err = fmt.Errorf("release assignments: %w", e)
				break
			}
		}
	}
	return errors.Join(err, h.close(), shutdownError(ctx))
}
