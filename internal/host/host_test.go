package host

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anaregdesign/camp/workerpool"
)

type stub struct {
	prefix  string
	closed  func()
	drained atomic.Bool
}

func (s *stub) Handler() (string, http.Handler) {
	return s.prefix, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(202) })
}
func (s *stub) Metrics() http.Handler      { return nil }
func (s *stub) Drain()                     { s.drained.Store(true) }
func (s *stub) Ready(context.Context) bool { return !s.drained.Load() }
func (s *stub) Close() error               { s.closed(); return nil }
func fake(prefix string, close func()) plan {
	return plan{"test", func(context.Context) (instance, error) {
		s := &stub{prefix: prefix, closed: close}
		return instance{resource: s, rpc: s, check: s.Ready}, nil
	}}
}
func TestRollback(t *testing.T) {
	for _, duplicate := range []bool{true, false} {
		var order []int
		plans := []plan{fake("/s/", func() { order = append(order, 1) }), fake("/t/", func() { order = append(order, 2) })}
		want := []int{2, 1}
		if duplicate {
			plans = append(plans, fake("/s/", func() { order = append(order, 3) }))
			want = []int{3, 2, 1}
		} else {
			plans = append(plans, plan{"bad", func(context.Context) (instance, error) { return instance{}, errors.New("failed open") }})
		}
		if _, err := open(t.Context(), config{plans: plans}); err == nil || !slices.Equal(order, want) {
			t.Fatal(duplicate, err, order)
		}
	}
}
func request(h *host, uri string, verified bool) int {
	req := httptest.NewRequest("POST", "https://test/s/Get", nil)
	req.Header.Set("X-Forwarded-Client-Cert", "spiffe://fixture/client")
	req.Header.Set("Authorization", "Bearer ignored")
	leaf := &x509.Certificate{URIs: []*url.URL{{Scheme: "spiffe", Host: "fixture", Path: uri}}}
	req.TLS = &tls.ConnectionState{PeerCertificates: []*x509.Certificate{leaf}}
	if verified {
		req.TLS.VerifiedChains = [][]*x509.Certificate{{leaf}}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Code
}
func TestLeanTraces(t *testing.T) {
	f, e := os.Open("testdata/traces.txt")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	rows := bufio.NewScanner(f)
	seen := map[string]bool{}
	for rows.Scan() {
		var live, healthy, timely, verified, registered, failed, routed, ready bool
		if _, e := fmt.Sscan(rows.Text(), &live, &healthy, &timely, &verified, &registered, &failed, &routed, &ready); e != nil {
			t.Fatal(e)
		}
		key := fmt.Sprint(live, healthy, timely, verified, registered, failed)
		seen[key] = true
		c := config{timeout: time.Second, plans: []plan{fake("/s/", func() {})}}
		h, e := open(t.Context(), c)
		if e != nil {
			t.Fatal(e)
		}
		h.running.Store(live)
		ctx, cancel := context.WithCancel(t.Context())
		if !timely {
			cancel()
		}
		h.instances[0].check = func(context.Context) bool {
			if failed {
				h.running.Store(false)
			}
			return healthy
		}
		if h.ready(ctx) != ready {
			t.Fatal("ready", rows.Text())
		}
		cancel()
		id := "/client"
		if !registered {
			delete(h.handlers, "/s/")
		}
		if (request(h, id, verified) == 202) != routed {
			t.Fatal("route", rows.Text())
		}
		if e = h.close(); e != nil {
			t.Fatal(e)
		}
	}
	if len(seen) != 64 || rows.Err() != nil {
		t.Fatal(len(seen), rows.Err())
	}
}
func TestSupervision(t *testing.T) {
	for _, tc := range []string{"signal", "error", "deadline"} {
		t.Run(tc, func(t *testing.T) {
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			release := make(chan struct{})
			joined := make(chan struct{})
			closed := make(chan struct{})
			p := fake("/s/", func() {
				select {
				case <-joined:
				default:
					t.Error("closed before worker joined")
				}
				close(closed)
			})
			mk := p.open
			p.open = func(ctx context.Context) (instance, error) {
				in, err := mk(ctx)
				in.register = func(pool *workerpool.Pool, _ int) error {
					return pool.Register(workerpool.Task{ID: "job", Step: func(ctx context.Context) workerpool.Result {
						defer close(joined)
						if tc == "error" {
							return workerpool.Result{Err: errors.New("failure")}
						}
						stop()
						<-ctx.Done()
						if tc == "deadline" {
							<-release
						}
						return workerpool.Result{}
					}})
				}
				return in, err
			}
			h, e := open(ctx, config{plans: []plan{p}, grace: time.Second, limits: workerpool.DefaultLimits()})
			if e != nil {
				t.Fatal(e)
			}
			if tc == "deadline" {
				h.grace = 50 * time.Millisecond
			}
			err := h.run(ctx, nil)
			if (err == nil) != (tc == "signal") || errors.Is(err, context.DeadlineExceeded) != (tc == "deadline") || h.running.Load() {
				t.Fatal(err)
			}
			if tc == "deadline" {
				select {
				case <-closed:
					t.Fatal("early release")
				default:
				}
				close(release)
			}
			select {
			case <-closed:
			case <-time.After(time.Second):
				t.Fatal("leak")
			}
			if h.close() != nil || !h.instances[0].rpc.(*stub).drained.Load() {
				t.Fatal("drain or repeat Close")
			}
		})
	}
}
func TestDeadlineAndDrainDuringLastCheck(t *testing.T) {
	for _, stop := range []bool{true, false} {
		h := &host{config: config{timeout: 20 * time.Millisecond}}
		h.running.Store(true)
		h.instances = []instance{{check: func(ctx context.Context) bool {
			if stop {
				h.running.Store(false)
			} else {
				<-ctx.Done()
			}
			return true
		}}}
		if h.ready(t.Context()) {
			t.Fatal("stale readiness")
		}
	}
}
func TestInput(t *testing.T) {
	for _, id := range []string{"", "spiffe://:80/role", "spiffe://host/%2A", "spiffe://x/*", "spiffe://x/a?x", "spiffe://x/a#id", "spiffe://a@host/app", "/relative"} {
		if identity(id) {
			t.Error("URI", id)
		}
	}
	for _, raw := range []string{"shop,shop", "a,b_1", "b.A", ",", ""} {
		if _, err := names(raw, nil); err == nil {
			t.Fatal(raw)
		}
	}
	for _, addr := range []string{":bogus", ":0", ":99999", "127.0.0.1:", ":0080"} {
		var c config
		if err := c.listener(func(string, string) string { return addr }); err == nil || !strings.Contains(err.Error(), "LISTEN_ADDR") {
			t.Fatal(addr)
		}
	}
	for k, v := range map[string]string{"CARABINER_TLS_PROBE_CA_FILE": "ca", "CARABINER_TLS_PROBE_CLIENT_URIS": "[]", "CARABINER_HEALTH_ADDR": ":0", "FLASHLIGHT_HEALTH_ADDR": ":8081", "CARABINER_PRODUCTS": "flashlight,flashlight", "CARABINER_WORKERS": "", "CARABINER_LISTEN_ADDR": "", "CARABINER_MODE": "other", "CARABINER_STARTUP_TIMEOUT": "0s", "CARABINER_POOL_RECEIVERS": "-1", "CARABINER_POOL_STREAMS": "0", "CARABINER_POOL_BYTES": "-1", "CARABINER_SHUTDOWN_TIMEOUT": "0s", "CARABINER_PROBE_TIMEOUT": "-1s", "CARABINER_POOL_WORKERS": "bogus", "FLASHLIGHT_LISTEN_ADDR": ""} {
		m := map[string]string{"CARABINER_HEALTH_ADDR": ":8081", "CARABINER_PRODUCTS": "flashlight", "CARABINER_MODE": "worker", "CARABINER_WORKERS": "flashlight", "FLASHLIGHT_NAMESPACES": `["flint"]`, "FLASHLIGHT_HITCH_SEEDS": "1=https://h:8443,2=https://b:8443,3=https://d:8443", "FLASHLIGHT_HITCH_MODE": "direct", "FLASHLIGHT_HITCH_CERT_FILE": "cert", "FLASHLIGHT_HITCH_KEY_FILE": "key", "FLASHLIGHT_HITCH_CA_FILE": "ca", "FLASHLIGHT_PROJECTION_CONSUMER": "c", "FLASHLIGHT_PROJECTION_PARTITION": "0"}
		env := func(key string) (string, bool) { v, ok := m[key]; return v, ok }
		c, e := load(env)
		if e != nil || len(c.plans) != 1 || c.tls != nil || c.healthAddr != ":8081" || c.startup != 60*time.Second || c.limits.Receivers != 2 || c.timeout != 2*time.Second || c.grace != 10*time.Second {
			t.Fatal("valid worker", e)
		}
		m[k] = v
		if _, e := load(env); e == nil {
			t.Errorf("accepted %s", k)
		}
	}
}

func TestDeclarations(t *testing.T) {
	b, err := os.ReadFile("testdata/declarations.txt")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 360 {
		t.Fatal(len(lines))
	}
	for _, row := range lines {
		var prod, ns, owner string
		var dup, ok bool
		if _, err := fmt.Sscan(row, &prod, &ns, &owner, &dup, &ok); err != nil {
			t.Fatal(err)
		}
		if ns == "empty!" {
			ns = ""
		}
		key := prod + "." + ns
		owners := map[string]string{}
		if owner != "-" {
			owners[key] = owner
		}
		keys := []string{key}
		if dup {
			keys = append(keys, key)
		}
		if (declare(owners, prod, keys) == nil) != ok {
			t.Fatal(row)
		}
	}
}
func TestPoolOwnershipAndReadiness(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var pool *workerpool.Pool
	worker := func(id string) plan {
		s := fake("/"+id+"/", func() {})
		mk := s.open
		s.open = func(ctx context.Context) (instance, error) {
			in, err := mk(ctx)
			in.register = func(p *workerpool.Pool, _ int) error {
				if pool != nil && pool != p {
					t.Fatal("separate pools")
				}
				pool = p
				return p.Register(workerpool.Task{ID: id, Step: func(context.Context) workerpool.Result { return workerpool.Result{} }})
			}
			return in, err
		}
		return s
	}
	h, e := open(ctx, config{plans: []plan{worker("one"), worker("two")}, limits: workerpool.DefaultLimits(), timeout: time.Second})
	if e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() { done <- pool.Run(ctx) }()
	<-pool.Started()
	h.running.Store(true)
	if !h.ready(ctx) || pool.Stats().Registered != 2 {
		t.Fatal("missing registrations")
	}
	h.instances[1].check = func(context.Context) bool { pool.Drain(); return true }
	if h.ready(ctx) {
		t.Fatal("draining pool still ready")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := h.close(); err != nil {
		t.Fatal(err)
	}
}
