// Package host composes public product runtimes without changing their requests.
package host

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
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

	fh "github.com/anaregdesign/flashlight/server/hosting"
	sh "github.com/anaregdesign/searchlight/server/hosting"
	wh "github.com/anaregdesign/whistle/server/hosting"
)

type lookup func(string) (string, bool)
type closer interface{ Close() error }
type service interface {
	closer
	Handler() (string, http.Handler)
	Metrics() http.Handler
	Ready(context.Context) bool
	Drain()
}
type job func(context.Context) error
type instance struct {
	resource closer
	rpc      service
	run      job
	check    func(context.Context) bool
}
type plan struct {
	app, product string
	open         func(context.Context) (instance, error)
}
type config struct {
	addr           string
	tls            *tls.Config
	probeCA        *x509.CertPool
	probes         map[string]bool
	routes         map[string]string
	single         string
	grace, timeout time.Duration
	plans          []plan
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
func identity(v string) bool {
	u, e := url.Parse(v)
	return e == nil && u.IsAbs() && u.Hostname() != "" && u.User == nil && u.String() == v && !strings.ContainsAny(v, "*?#") && !strings.Contains(u.Path, "*")
}
func identities(raw string) (map[string]bool, error) {
	var list []string
	if json.Unmarshal([]byte(raw), &list) != nil || len(list) == 0 {
		return nil, errors.New("missing URI list")
	}
	ids := map[string]bool{}
	for _, v := range list {
		if !identity(v) || ids[v] {
			return nil, errors.New("invalid or duplicate URI")
		}
		ids[v] = true
	}
	return ids, nil
}
func addCA(pool *x509.CertPool, path string) error {
	pem, e := os.ReadFile(path)
	if e != nil || !pool.AppendCertsFromPEM(pem) {
		return errors.New("cannot read client trust roots")
	}
	return nil
}
func (c *config) listener(get func(string, string) string) error {
	c.addr = get("LISTEN_ADDR", ":8443")
	_, port, err := net.SplitHostPort(c.addr)
	n, e := strconv.ParseUint(port, 10, 16)
	if err != nil || e != nil || n == 0 || strconv.FormatUint(n, 10) != port {
		return errors.New("invalid CARABINER_LISTEN_ADDR")
	}
	cert, e := tls.LoadX509KeyPair(get("TLS_CERT_FILE", ""), get("TLS_KEY_FILE", ""))
	if e != nil {
		return errors.New("invalid Carabiner server certificate or key")
	}
	c.probes, e = identities(get("TLS_PROBE_CLIENT_URIS", ""))
	if e != nil {
		return fmt.Errorf("probe policy: %w", e)
	}
	c.probeCA = x509.NewCertPool()
	if e = addCA(c.probeCA, get("TLS_PROBE_CA_FILE", "")); e != nil {
		return e
	}
	c.tls = &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: c.probeCA.Clone()}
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
	apps, e := names(get("APPLICATIONS", ""), nil)
	if e != nil {
		return c, fmt.Errorf("CARABINER_APPLICATIONS: %w", e)
	}
	selected, e := names(get("PRODUCTS", strings.Join(products, ",")), products)
	if e != nil {
		return c, fmt.Errorf("CARABINER_PRODUCTS: %w", e)
	}
	mode := get("MODE", "all")
	if !slices.Contains([]string{"serve", "worker", "all"}, mode) {
		return c, errors.New("invalid CARABINER_MODE")
	}
	var workers []string
	if _, set := env("CARABINER_WORKERS"); set || mode == "worker" {
		workers, e = names(get("WORKERS", ""), selected)
		if e != nil || mode == "serve" {
			return c, errors.New("invalid CARABINER_WORKERS")
		}
	} else if mode == "all" && slices.Contains(selected, "whistle") {
		workers = []string{"whistle"}
	}
	if mode == "all" && slices.Contains(selected, "whistle") && !slices.Contains(workers, "whistle") {
		return c, errors.New("all mode requires Whistle workers")
	}
	c.grace, e = time.ParseDuration(get("SHUTDOWN_TIMEOUT", "10s"))
	if e != nil || c.grace <= 0 {
		return c, errors.New("invalid CARABINER_SHUTDOWN_TIMEOUT")
	}
	c.timeout, e = time.ParseDuration(get("PROBE_TIMEOUT", "2s"))
	if e != nil || c.timeout <= 0 {
		return c, errors.New("invalid CARABINER_PROBE_TIMEOUT")
	}
	environment := get("ENVIRONMENT", "")
	keyMode := get("KEYSPACE_MODE", "scoped")
	if (keyMode != "scoped" && (keyMode != "existing" || len(apps) != 1)) || !slug.MatchString(environment) {
		return c, errors.New("invalid environment or Keyspace mode")
	}
	if mode != "worker" {
		if e = c.listener(get); e != nil {
			return c, e
		}
	} else {
		for _, key := range []string{"LISTEN_ADDR", "TLS_CERT_FILE", "TLS_KEY_FILE", "TLS_PROBE_CLIENT_URIS", "TLS_PROBE_CA_FILE"} {
			if _, ok := env("CARABINER_" + key); ok {
				return c, errors.New("worker cannot bind a listener")
			}
		}
	}
	c.routes = map[string]string{}
	owners := map[string]string{}
	for _, app := range apps {
		prefix := ""
		if len(apps) > 1 {
			prefix = "APP_" + strings.ToUpper(strings.ReplaceAll(app, "-", "_")) + "_"
			if mode != "worker" {
				raw, _ := env(prefix + "CLIENT_URIS")
				ids, e := identities(raw)
				if e != nil {
					return c, fmt.Errorf("%sCLIENT_URIS: %w", prefix, e)
				}
				for id := range ids {
					if c.routes[id] != "" {
						return c, errors.New("ambiguous application identity")
					}
					c.routes[id] = app
				}
			}
		} else {
			c.single = app
		}
		read := func(k string) (string, bool) { return env(prefix + k) }
		for _, p := range selected {
			serve, work := mode != "worker", slices.Contains(workers, p)
			if !serve && !work {
				continue
			}
			for _, key := range []string{"LISTEN_ADDR", "METRICS_LISTEN_ADDR", "TLS_CERT_FILE", "TLS_KEY_FILE"} {
				k := strings.ToUpper(p) + "_" + key
				_, set := read(k)
				_, workerSet := read("WORKER_" + k)
				if set || workerSet {
					return c, fmt.Errorf("%s is owned by the host", k)
				}
			}
			scope := environment + "." + app + "." + p + "."
			register := func(keys []string, ca string, open func(context.Context) (instance, error)) error {
				if len(keys) == 0 {
					return errors.New("missing Keyspace")
				}
				for i, k := range keys {
					if k == "" || slices.Contains(keys[:i], k) || (owners[k] != "" && owners[k] != scope) {
						return errors.New("duplicate or missing Keyspace")
					}
					if keyMode == "scoped" && (!strings.HasPrefix(k, scope) || !slug.MatchString(strings.TrimPrefix(k, scope)) || len(k) > 64) {
						return fmt.Errorf("expected Keyspace under %s", scope)
					}
					owners[k] = scope
				}
				if ca != "" {
					if err := addCA(c.tls.ClientCAs, ca); err != nil {
						return err
					}
				}
				c.plans = append(c.plans, plan{app, p, open})
				return nil
			}
			if e = configure(p, serve, work, read, register); e != nil {
				return c, fmt.Errorf("%s/%s: %w", app, p, e)
			}
		}
	}
	return c, nil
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
			in := instance{resource: r}
			if serve {
				in.rpc = r
				in.check = r.StorageReady
			}
			if work {
				in.run = r.RunWorkers
				if serve {
					in.check = r.Ready
				}
			}
			return in, nil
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
				return instance{resource: r, run: r.RunWorkers}, nil
			})
		}
	case "flashlight":
		if serve {
			cfg, e := fh.Load(read)
			if e != nil {
				return e
			}
			if e = add(cfg.Keyspaces(), cfg.ClientCAFile(), func(ctx context.Context) (instance, error) {
				r, e := fh.Open(ctx, cfg)
				if e != nil {
					return instance{}, e
				}
				return instance{resource: r, rpc: r, check: r.Ready}, nil
			}); e != nil {
				return e
			}
		}
		if work {
			worker := read
			if serve {
				worker = func(k string) (string, bool) { return read("WORKER_" + k) }
			}
			cfg, e := fh.LoadProjection(worker)
			if e != nil {
				return e
			}
			return add(cfg.Keyspaces(), "", func(ctx context.Context) (instance, error) {
				r, e := fh.OpenProjection(ctx, cfg)
				if e != nil {
					return instance{}, e
				}
				return instance{resource: r, run: r.RunWorkers}, nil
			})
		}
	}
	return nil
}
