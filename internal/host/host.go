package host

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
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
	probes    *probes
	running   atomic.Bool
	admission sync.Mutex
	sealed    bool
	requests  sync.WaitGroup
	close     func() error
}

func phase(start time.Time, product, name string, err error) {
	slog.Info("host lifecycle", "product", product, "phase", name, "elapsed", time.Since(start), "success", err == nil)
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
			start := time.Now()
			closeErr := h.instances[i].resource.Close()
			phase(start, c.plans[i].product, "close", closeErr)
			err = errors.Join(err, closeErr)
		}
		return err
	})
	for _, p := range c.plans {
		if err := phaseError(ctx); err != nil {
			return nil, errors.Join(err, h.close())
		}
		start := time.Now()
		in, e := p.open(ctx)
		phase(start, p.product, "open", e)
		if e != nil {
			return nil, errors.Join(fmt.Errorf("open %s: %w", p.product, e), h.close())
		}
		h.instances = append(h.instances, in)
		if err := phaseError(ctx); err != nil {
			return nil, errors.Join(err, h.close())
		}
		// A serving runtime exposes its scrape handler before it registers work.
		// A product arms optional sampling only when it was asked for one, so a
		// worker without an RPC listener never obtains it.
		var metrics http.Handler
		if in.rpc != nil {
			metrics = in.rpc.Metrics()
		}
		if in.register != nil {
			if h.pool == nil {
				h.pool, e = workerpool.New(c.limits)
				if e != nil {
					return nil, errors.Join(e, h.close())
				}
			}
			start = time.Now()
			err := in.register(h.pool, c.limits.Workers)
			phase(start, p.product, "register", err)
			if err != nil {
				return nil, errors.Join(fmt.Errorf("register %s: %w", p.product, err), h.close())
			}
		}
		if in.rpc != nil {
			if err := h.mount(p, in.rpc, metrics); err != nil {
				return nil, errors.Join(err, h.close())
			}
		}
	}
	if err := phaseError(ctx); err != nil {
		return nil, errors.Join(err, h.close())
	}
	return h, nil
}
func (h *host) mount(p plan, r service, metrics http.Handler) error {
	routes := h.handlers
	prefix, handler := r.Handler()
	path := "/" + p.product + "/metrics"
	if handler == nil || len(prefix) < 3 || prefix[0] != '/' || !strings.HasSuffix(prefix, "/") || strings.Count(prefix, "/") != 2 || routes[prefix] != nil || routes[path] != nil {
		return errors.New("invalid or duplicate product registration")
	}
	routes[prefix] = handler
	if metrics != nil {
		routes[path] = http.StripPrefix("/"+p.product, metrics)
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
		if in.check != nil && (!in.check(ctx) || phaseError(ctx) != nil) {
			return false
		}
	}
	end, _ := ctx.Deadline()
	return ctx.Err() == nil && time.Now().Before(end) && h.active()
}

// HTTP/2 can retire a canceled stream before the handler returns. Count
// admitted handlers independently of the transport's idle connections.
func (h *host) admit() bool {
	h.admission.Lock()
	defer h.admission.Unlock()
	if h.sealed {
		return false
	}
	h.requests.Add(1)
	return true
}

func (h *host) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !h.admit() {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	defer h.requests.Done()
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
	at := time.Now()
	c, e := load(os.LookupEnv)
	if e != nil {
		return e
	}
	return run(ctx, c, at, (&net.ListenConfig{}).Listen)
}

func run(ctx context.Context, c config, at time.Time, listen binder) error {
	startup, cancel := context.WithDeadline(ctx, at.Add(c.startup))
	defer cancel()
	var p *probes
	if c.healthAddr != "" {
		ln, err := listen(startup, "tcp", c.healthAddr)
		if err != nil {
			return fmt.Errorf("bind health listener: %w", err)
		}
		p = newProbes(c.timeout)
		go p.serve(ln, cancel)
	}
	h, ln, e := startHost(startup, c, at, listen)
	cancel()
	phase(at, "carabiner", "startup", e)
	if e != nil {
		if p != nil {
			cleanup, stop := context.WithTimeout(context.Background(), c.grace)
			defer stop()
			e = errors.Join(e, p.shutdown(cleanup))
		}
		return e
	}
	if p != nil {
		h.probes = p
		p.target.Store(h)
	}
	return h.run(ctx, ln)
}

type binder func(context.Context, string, string) (net.Listener, error)

// Charge config reads, every runtime, registration and bind to one deadline.
// A late successful return still owns a resource and must unwind it.
func startHost(ctx context.Context, c config, at time.Time, listen binder) (*host, net.Listener, error) {
	startup, cancel := context.WithDeadline(ctx, at.Add(c.startup))
	defer cancel()
	h, err := open(startup, c)
	if err != nil {
		return nil, nil, err
	}
	var ln net.Listener
	if c.tls != nil {
		start := time.Now()
		ln, err = listen(startup, "tcp", c.addr)
		phase(start, "carabiner", "bind", err)
	}
	if e := errors.Join(err, phaseError(startup)); e != nil {
		if ln != nil {
			e = errors.Join(e, ln.Close())
		}
		return nil, nil, errors.Join(e, h.close())
	}
	return h, ln, nil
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
	var probeDone <-chan struct{}
	if h.probes != nil {
		probeDone = h.probes.done
	}
	var cause error
	select {
	case <-probeDone:
		h.running.Store(false)
		cause = h.probes.err
	case cause = <-failed:
	case <-ctx.Done():
		if !h.running.Swap(false) {
			cause = <-failed
		}
	}
	deadline, stop := context.WithTimeout(context.Background(), h.grace)
	if h.probes != nil {
		h.probes.drain()
	}
	// Seal before draining, so no Add can race the final Wait.
	h.admission.Lock()
	h.sealed = true
	h.admission.Unlock()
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
		for i, in := range h.instances {
			if in.rpc != nil {
				start := time.Now()
				in.rpc.Drain()
				phase(start, h.plans[i].product, "rpc-drain", nil)
			}
		}
		var shutdownErr error
		if ln != nil {
			shutdownErr = server.Shutdown(deadline)
		}
		joined := time.Now()
		h.requests.Wait()
		group.Wait()
		if h.probes != nil {
			shutdownErr = errors.Join(shutdownErr, h.probes.shutdown(deadline))
		}
		phase(joined, "carabiner", "join", poolErr)
		// Both exits are visible after the join, even when the shutdown
		// signal closed admission before the listener reported its error.
		reason := cause
		if reason == nil {
			reason = listenerErr
		}
		done <- h.finishShutdown(deadline, errors.Join(reason, shutdownErr), poolErr)
	}()
	select {
	case err := <-done:
		if phaseError(deadline) == nil {
			return err
		}
	case <-deadline.Done():
	}
	cancel()
	abort()
	_ = server.Close()
	if h.probes != nil {
		_ = h.probes.server.Close()
	}
	return errors.Join(cause, context.DeadlineExceeded, h.unconfirmed())
}

// A late timer callback must not extend the deadline.
func phaseError(ctx context.Context) error {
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
		// Independent products have the same deadline. A stalled handoff must
		// not consume the time available to a different product.
		failures := make([]error, len(h.instances))
		var wg sync.WaitGroup
		for i, in := range h.instances {
			if in.handoff == nil {
				continue
			}
			wg.Go(func() {
				if cause := phaseError(ctx); cause != nil {
					failures[i] = cause
					return
				}
				start := time.Now()
				e := in.handoff(ctx)
				name := "product"
				if i < len(h.plans) {
					name = h.plans[i].product
				}
				phase(start, name, "handoff", e)
				if e != nil {
					failures[i] = fmt.Errorf("release assignments for %s: %w", name, e)
				}
			})
		}
		wg.Wait()
		err = errors.Join(failures...)
	}
	if err != nil || phaseError(ctx) != nil {
		err = errors.Join(err, h.unconfirmed())
	}
	return errors.Join(err, h.close(), phaseError(ctx))
}

func (h *host) unconfirmed() error {
	for _, in := range h.instances {
		if in.handoff != nil {
			return errors.New("assignment release unconfirmed, recovery may require lease expiry")
		}
	}
	return nil
}
