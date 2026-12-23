// Package host composes public product runtimes without changing their requests.
package host

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/anaregdesign/camp/workerpool"
	fh "github.com/anaregdesign/flashlight/server/hosting"
	sh "github.com/anaregdesign/searchlight/server/hosting"
	wh "github.com/anaregdesign/whistle/server/hosting"
)

type lookup func(string) (string, bool)
type closer interface{ Close() error }
type closeFunc func() error

func (f closeFunc) Close() error { return f() }

type service interface {
	closer
	Handler() (string, http.Handler)
	Metrics() http.Handler
	Ready(context.Context) bool
	Drain()
}
type registration func(*workerpool.Pool, int) error
type instance struct {
	resource closer
	rpc      service
	register registration
	handoff  func(context.Context) error
	check    func(context.Context) bool
}
type plan struct {
	product string
	open    func(context.Context) (instance, error)
}
type config struct {
	addr                    string
	tls                     *tls.Config
	healthAddr              string
	limits                  workerpool.Limits
	grace, timeout, startup time.Duration
	plans                   []plan
}

var slug = regexp.MustCompile("^[a-z][a-z0-9-]*$")
var products = []string{"whistle", "searchlight", "flashlight"}

func names(raw string, allowed []string) ([]string, error) {
	var result []string
	for _, v := range strings.Split(raw, ",") {
		if !slug.MatchString(v) || slices.Contains(result, v) || (allowed != nil && !slices.Contains(allowed, v)) {
			return nil, errors.New("invalid or duplicate selection")
		}
		result = append(result, v)
	}
	return result, nil
}

// selectWorkers applies the role matrix. Serve accepts no worker list and runs
// no work. Worker requires a nonempty subset of the selected products. All
// defaults to Whistle when it is selected, requires it in an explicit list and
// otherwise runs nothing. An empty result creates no pool.
func selectWorkers(mode string, selected []string, raw string, set bool) ([]string, error) {
	whistle := slices.Contains(selected, "whistle")
	switch {
	case mode == "serve" && set:
		return nil, errors.New("invalid CARABINER_WORKERS")
	case mode == "serve" || mode == "all" && !set && !whistle:
		return nil, nil
	case mode == "all" && !set:
		return []string{"whistle"}, nil
	}
	workers, err := names(raw, selected)
	if err != nil || !set {
		return nil, errors.New("invalid CARABINER_WORKERS")
	}
	if mode == "all" && whistle && !slices.Contains(workers, "whistle") {
		return nil, errors.New("all mode requires Whistle workers")
	}
	return workers, nil
}
func identity(v string) bool {
	u, e := url.Parse(v)
	return e == nil && u.IsAbs() && u.Hostname() != "" && u.User == nil && u.String() == v && !strings.ContainsAny(v, "*?#") && !strings.Contains(u.Path, "*")
}
func addCA(pool *x509.CertPool, path string) error {
	pem, e := os.ReadFile(path)
	if e != nil || !pool.AppendCertsFromPEM(pem) {
		return errors.New("cannot read client trust roots")
	}
	return nil
}
func validAddress(addr string) bool {
	_, port, err := net.SplitHostPort(addr)
	n, e := strconv.ParseUint(port, 10, 16)
	return err == nil && e == nil && n != 0 && strconv.FormatUint(n, 10) == port
}
func (c *config) listener(get func(string, string) string) error {
	c.addr = get("LISTEN_ADDR", ":8443")
	if !validAddress(c.addr) {
		return errors.New("invalid CARABINER_LISTEN_ADDR")
	}
	cert, e := tls.LoadX509KeyPair(get("TLS_CERT_FILE", ""), get("TLS_KEY_FILE", ""))
	if e != nil {
		return errors.New("invalid Carabiner server certificate or key")
	}
	c.tls = &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: x509.NewCertPool()}
	return nil
}
func load(env lookup) (config, error) {
	var c config
	get := func(k, d string) string {
		if v, ok := env("CARABINER_" + k); ok {
			return v
		}
		return d
	}
	for _, key := range []string{"CARABINER_TLS_PROBE_CA_FILE", "CARABINER_TLS_PROBE_CLIENT_URIS"} {
		if _, set := env(key); set {
			return c, fmt.Errorf("remove %s and configure CARABINER_HEALTH_ADDR", key)
		}
	}
	if addr, set := env("CARABINER_HEALTH_ADDR"); set {
		if !validAddress(addr) {
			return c, errors.New("invalid CARABINER_HEALTH_ADDR")
		}
		c.healthAddr = addr
	}
	selected, e := names(get("PRODUCTS", strings.Join(products, ",")), products)
	if e != nil {
		return c, fmt.Errorf("CARABINER_PRODUCTS: %w", e)
	}
	mode := get("MODE", "all")
	if !slices.Contains([]string{"serve", "worker", "all"}, mode) {
		return c, errors.New("invalid CARABINER_MODE")
	}
	raw, set := env("CARABINER_WORKERS")
	workers, e := selectWorkers(mode, selected, raw, set)
	if e != nil {
		return c, e
	}
	c.startup, e = time.ParseDuration(get("STARTUP_TIMEOUT", "60s"))
	if e != nil || c.startup <= 0 {
		return c, errors.New("invalid CARABINER_STARTUP_TIMEOUT")
	}
	c.grace, e = time.ParseDuration(get("SHUTDOWN_TIMEOUT", "10s"))
	if e != nil || c.grace <= 0 {
		return c, errors.New("invalid CARABINER_SHUTDOWN_TIMEOUT")
	}
	c.timeout, e = time.ParseDuration(get("PROBE_TIMEOUT", "2s"))
	if e != nil || c.timeout <= 0 {
		return c, errors.New("invalid CARABINER_PROBE_TIMEOUT")
	}
	if len(workers) > 0 {
		c.limits = workerpool.DefaultLimits()
		for _, setting := range []struct {
			name   string
			target *int
		}{
			{"WORKERS", &c.limits.Workers},
			{"STREAMS", &c.limits.Streams},
			{"RECEIVERS", &c.limits.Receivers},
			{"CONTROLS", &c.limits.Controls},
			{"QUEUE", &c.limits.Queue},
			{"REGISTRATIONS", &c.limits.Registrations},
		} {
			name := "POOL_" + setting.name
			n, err := strconv.Atoi(get(name, strconv.Itoa(*setting.target)))
			if err != nil || n < 0 || n == 0 && setting.name != "RECEIVERS" {
				return c, fmt.Errorf("invalid CARABINER_%s", name)
			}
			*setting.target = n
		}
		size, err := strconv.ParseInt(get("POOL_BYTES", strconv.FormatInt(c.limits.Bytes, 10)), 10, 64)
		if err != nil || size <= 0 {
			return c, errors.New("invalid CARABINER_POOL_BYTES")
		}
		c.limits.Bytes = size
	}
	if mode != "worker" {
		if c.healthAddr != "" && c.healthAddr == get("LISTEN_ADDR", ":8443") {
			return c, errors.New("CARABINER_HEALTH_ADDR conflicts with CARABINER_LISTEN_ADDR")
		}
		if e = c.listener(get); e != nil {
			return c, e
		}
	} else {
		for _, key := range []string{"LISTEN_ADDR", "TLS_CERT_FILE", "TLS_KEY_FILE"} {
			if _, ok := env("CARABINER_" + key); ok {
				return c, errors.New("worker cannot bind an RPC listener")
			}
		}
	}
	owners := make(map[string]string)
	for _, p := range selected {
		serve, work := mode != "worker", slices.Contains(workers, p)
		if !serve && !work {
			continue
		}
		for _, key := range []string{"LISTEN_ADDR", "HEALTH_ADDR", "METRICS_LISTEN_ADDR", "TLS_CERT_FILE", "TLS_KEY_FILE"} {
			k := strings.ToUpper(p) + "_" + key
			_, set := env(k)
			_, workerSet := env("WORKER_" + k)
			if set || workerSet {
				return c, fmt.Errorf("%s is owned by the host", k)
			}
		}
		register := func(keys []string, ca string, open func(context.Context) (instance, error)) error {
			if err := declare(owners, p, keys); err != nil {
				return err
			}
			if ca != "" {
				if err := addCA(c.tls.ClientCAs, ca); err != nil {
					return err
				}
			}
			c.plans = append(c.plans, plan{p, open})
			return nil
		}
		if e = configure(p, serve, work, env, register); e != nil {
			return c, fmt.Errorf("%s: %w", p, e)
		}
	}
	return c, nil
}

// declare checks product declarations without constructing a destination.
// Serving and background work may share the same product declaration.
func declare(owners map[string]string, product string, keys []string) error {
	if !slices.Contains(products, product) || len(keys) == 0 {
		return errors.New("unknown product or missing Keyspace")
	}
	seen := make(map[string]bool, len(keys))
	for _, key := range keys {
		prefix, name, ok := strings.Cut(key, ".")
		if !ok || prefix != product || len(key) > 64 || !slug.MatchString(name) || seen[key] || (owners[key] != "" && owners[key] != product) {
			return fmt.Errorf("invalid or conflicting %s Keyspace %q", product, key)
		}
		seen[key] = true
	}
	for _, key := range keys {
		owners[key] = product
	}
	return nil
}

type register func([]string, string, func(context.Context) (instance, error)) error

func configure(product string, serve, work bool, read lookup, add register) error {
	switch product {
	case "whistle":
		cfg, e := wh.Load(read)
		if e != nil {
			return e
		}
		ca := ""
		if serve {
			ca = cfg.ClientCAFile()
		}
		return add(cfg.Keyspaces(), ca, func(ctx context.Context) (instance, error) {
			r, e := wh.Open(ctx, cfg)
			if e != nil {
				return instance{}, e
			}
			return whistleInstance(r, serve, work), nil
		})
	case "searchlight":
		if serve {
			cfg, e := sh.Load(read)
			if e != nil {
				return e
			}
			if e = add(cfg.Keyspaces(), cfg.ClientCAFile(), func(ctx context.Context) (instance, error) {
				r, e := sh.Open(ctx, cfg)
				if e != nil {
					return instance{}, e
				}
				return instance{resource: r, rpc: r, check: r.Ready}, nil
			}); e != nil {
				return e
			}
		}
		if work {
			cfg, e := sh.LoadMaintenance(read)
			if e != nil {
				return e
			}
			return add(cfg.Keyspaces(), "", func(ctx context.Context) (instance, error) {
				r, e := sh.OpenMaintenance(ctx, cfg)
				if e != nil {
					return instance{}, e
				}
				return instance{resource: r, register: func(p *workerpool.Pool, _ int) error {
					return r.RegisterWorkers(p)
				}, handoff: r.ReleaseAssignments}, nil
			})
		}
	case "flashlight":
		var serving fh.Config
		var worker fh.WorkersConfig
		var keys []string
		var ca string
		if serve {
			cfg, e := fh.Load(read)
			if e != nil {
				return e
			}
			serving, keys, ca = fh.WithWorkers(cfg, fh.WorkersConfig{}), cfg.Keyspaces(), cfg.ClientCAFile()
		}
		if work {
			lookup := read
			if serve {
				lookup = func(k string) (string, bool) { return read("WORKER_" + k) }
			}
			cfg, e := fh.LoadWorkers(lookup)
			if e != nil {
				return e
			}
			worker = cfg
			for _, key := range cfg.Keyspaces() {
				if !slices.Contains(keys, key) {
					keys = append(keys, key)
				}
			}
			if serve {
				serving = fh.WithWorkers(serving, worker)
			}
		}
		return add(keys, ca, func(ctx context.Context) (instance, error) {
			var rpc *fh.Runtime
			if serve {
				r, e := fh.Open(ctx, serving)
				if e != nil {
					return instance{}, e
				}
				rpc = r
			}
			in := instance{}
			if rpc != nil {
				in.resource, in.rpc, in.check = rpc, rpc, rpc.Ready
			}
			if work {
				w, e := fh.OpenWorkers(ctx, rpc, worker)
				if e != nil {
					if rpc != nil {
						e = errors.Join(e, rpc.Close())
					}
					return instance{}, e
				}
				in.resource = closeFunc(func() error {
					e := w.Close()
					if rpc != nil {
						e = errors.Join(e, rpc.Close())
					}
					return e
				})
				in.register = func(p *workerpool.Pool, _ int) error { return w.RegisterWorkers(p) }
			}
			return in, nil
		})
	}
	return nil
}

// Whistle owns the complete membership list. Register once per runtime,
// regardless of the number of Namespaces, Topics or partitions.
type whistleRuntime interface {
	service
	StorageReady(context.Context) bool
	RegisterWorkers(*workerpool.Pool, int) error
	ReleaseAssignments(context.Context) error
}

func whistleInstance(r whistleRuntime, serve, work bool) instance {
	in := instance{resource: r}
	if serve {
		in.rpc = r
		in.check = r.StorageReady
	}
	if work {
		in.register = r.RegisterWorkers
		in.handoff = r.ReleaseAssignments
		in.check = r.Ready
	}
	return in
}
