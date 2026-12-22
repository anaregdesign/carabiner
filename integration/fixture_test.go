package integration

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	doc "github.com/anaregdesign/flashlight/sdks/go/direct/document"
	fs "github.com/anaregdesign/flashlight/sdks/go/direct/hitchstore"
	hitch "github.com/anaregdesign/hitch/sdk"
	sd "github.com/anaregdesign/searchlight/sdks/go/direct"
)

var products = []string{"whistle", "searchlight", "flashlight"}

const indexes = `[{"name":"articles","namespace":"flint","maintenance_events":true,"partitions":1,"fields":["body"],"readers":["spiffe://searchlight.test/reader"],"writers":["spiffe://searchlight.test/app"]}]`

const pullTopic = `{
  "name":"jobs","publish_client_uri":"spiffe://whistle.test/app",
  "subscriptions":[{
    "name":"pull","redrive_topic":"retry-pull","pull_client_uri":"spiffe://whistle.test/pull",
    "history_client_uri":"spiffe://whistle.test/reader",
    "operators":[{"name":"admin","client_uri":"spiffe://whistle.test/ops","read_payload":true,"discard":true}]
  }]
}`

const batchTopic = `{
  "name":"batch","publish_client_uri":"spiffe://whistle.test/app",
  "subscriptions":[{
    "name":"dispatch","redrive_topic":"retry-dispatch","max_continuations":65535,
    "retry":{"max_attempts":2},"push":{"endpoint":"http://127.0.0.1:18733/dispatch"},
    "operators":[{"name":"admin","client_uri":"spiffe://whistle.test/ops"}]
  }]
}`

const whistleNamespaces = `[
  {"name":"flint","topics":[` + pullTopic + `,` + batchTopic + `]},
  {"name":"shop","topics":[` + pullTopic + `]}
]`

func settings() map[string]string {
	m := map[string]string{
		"WHISTLE_HITCH_POLICY_FILE": "/test/policy.json",
		"WHISTLE_NAMESPACES":        whistleNamespaces,
		"SEARCHLIGHT_INDEXES":       indexes, "SEARCHLIGHT_CURSOR_KEY_FILE": "/test/cursor",
		"FLASHLIGHT_NAMESPACES":               `["flint"]`,
		"FLASHLIGHT_HTTP_MAX_IN_FLIGHT":       "1",
		"FLASHLIGHT_TLS_DOCUMENT_CLIENT_URIS": `["spiffe://flashlight.test/app","spiffe://flashlight.test/reader"]`,
		"FLASHLIGHT_TLS_CHANGE_GROUPS":        `[{"uri":"spiffe://flashlight.test/app","group":"external"}]`,
	}
	for _, p := range products {
		prefix := strings.ToUpper(p) + "_"
		m[prefix+"HITCH_SEEDS"] = "1=https://store-1:8443,2=https://store-2:8443,3=https://store-3:8443"
		m[prefix+"HITCH_MODE"] = "direct"
		for _, k := range []string{"CA", "CERT", "KEY"} {
			m[prefix+"HITCH_"+k+"_FILE"] = "/test/" + p + "-store/" + strings.ToLower(k) + ".pem"
		}
		m[prefix+"TLS_CLIENT_CA_FILE"] = "/test/" + p + "/ca.pem"
		m[prefix+"TLS_METRICS_CLIENT_URIS"] = fmt.Sprintf(`["spiffe://%s.test/metrics"]`, p)
	}
	return m
}
func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func roots(t *testing.T, paths ...string) *x509.CertPool {
	t.Helper()
	pool := x509.NewCertPool()
	for _, path := range paths {
		cert, e := os.ReadFile(path)
		check(t, e)
		if !pool.AppendCertsFromPEM(cert) {
			t.Fatal("empty roots", path)
		}
	}
	return pool
}
func pair(t *testing.T, name string) tls.Certificate {
	t.Helper()
	p := "/test/" + name + "/"
	c, e := tls.LoadX509KeyPair(p+"cert.pem", p+"key.pem")
	check(t, e)
	return c
}
func client(t *testing.T, name string) *http.Client {
	t.Helper()
	tc := &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: roots(t, "/test/server/ca.pem")}
	if name != "" {
		tc.Certificates = []tls.Certificate{pair(t, name)}
	}
	c := &http.Client{Transport: &http.Transport{TLSClientConfig: tc, ForceAttemptHTTP2: true}, Timeout: 60 * time.Second}
	t.Cleanup(c.CloseIdleConnections)
	return c
}
func store(t *testing.T, name string) *hitch.Client {
	cfg := hitch.DirectConfig{Credentials: hitch.Credentials{Certificate: pair(t, name+"-store"), RootCAs: roots(t, "/test/"+name+"-store/ca.pem")}}
	for i := 1; i <= 3; i++ {
		cfg.SeedStores = append(cfg.SeedStores, hitch.SeedStore{StoreID: uint64(i), Origin: fmt.Sprintf("https://store-%d:8443", i)})
	}
	c, e := hitch.NewDirectClient(cfg)
	check(t, e)
	for end := time.Now().Add(40 * time.Second); ; {
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		e = c.Ping(ctx)
		cancel()
		if e == nil {
			break
		}
		if time.Now().After(end) {
			t.Fatal(e)
		}
		time.Sleep(250 * time.Millisecond)
	}
	return c
}
func prepare(t *testing.T) {
	ctx := t.Context()
	s := store(t, "searchlight")
	defer s.Close()
	var defs []sd.Index
	check(t, json.Unmarshal([]byte(indexes), &defs))
	check(t, sd.Initialize(ctx, s, defs))
	f := store(t, "flashlight")
	t.Cleanup(f.Close)
	space, err := f.Keyspace("flashlight.flint")
	check(t, err)
	di := []doc.IndexDefinition{{Collection: "tickets", Name: "by_status", Fields: []doc.IndexField{{Path: []string{"status"}, Type: doc.StringField}}, Async: true, Count: true}}
	feed := &doc.ChangeFeed{Topic: "changes", Partitions: 1, Collections: []string{"tickets"}}
	check(t, fs.Initialize(ctx, space, di, feed, "transient"))
}

// Set all three roles on one pool. The projection partition is statically
// bound. Its event path must progress alongside both aggregate Receivers.
func mixed(m map[string]string, mode string) {
	m["CARABINER_MODE"] = mode
	m["CARABINER_WORKERS"] = "whistle,searchlight,flashlight"
	m["CARABINER_POOL_WORKERS"] = "1"
	m["CARABINER_POOL_STREAMS"] = "1"
	m["CARABINER_POOL_RECEIVERS"] = "2"
	m["FLASHLIGHT_PROJECTION_CONSUMER"] = "projector"
	m["FLASHLIGHT_PROJECTION_PARTITION"] = "0"
	m["SEARCHLIGHT_MAINTENANCE_CONSUMER"] = "maintenance-" + mode
	if mode == "all" {
		for key, value := range m {
			if strings.HasPrefix(key, "FLASHLIGHT_HITCH_") || strings.HasPrefix(key, "FLASHLIGHT_PROJECTION_") || key == "FLASHLIGHT_NAMESPACES" {
				m["WORKER_"+key] = value
			}
		}
	}
}

func independent(t *testing.T) {
	m := settings()
	mixed(m, "worker")
	m["CARABINER_WORKERS"] = "flashlight,searchlight"
	launch(t, m)
}

type target struct {
	url    map[string]string
	shared bool
	stop   func()
}

func standalone(t *testing.T) target {
	servers := target{url: map[string]string{}}
	var stops []func()
	stop := func() {
		for _, f := range stops {
			f()
		}
		stops = nil
	}
	t.Cleanup(stop)
	servers.stop = stop
	for i, p := range products {
		addr := fmt.Sprintf("127.0.0.1:%d", 18010+i)
		servers.url[p] = "https://" + addr
		cmd := exec.Command("/tools/" + p)
		cmd.Stderr = os.Stderr
		cmd.Stdout = os.Stdout
		prefix := strings.ToUpper(p) + "_"
		m := settings()
		m[prefix+"LISTEN_ADDR"] = addr
		m[prefix+"TLS_CERT_FILE"] = "/test/server/cert.pem"
		m[prefix+"TLS_KEY_FILE"] = "/test/server/key.pem"
		for k, v := range m {
			if strings.HasPrefix(k, prefix) {
				cmd.Env = append(cmd.Env, k+"="+v)
			}
		}
		check(t, cmd.Start())
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		stops = append(stops, func() {
			_ = cmd.Process.Signal(syscall.SIGTERM)
			select {
			case e := <-done:
				if e != nil {
					t.Error(p, "shutdown", e)
				}
			case <-time.After(14 * time.Second):
				_ = cmd.Process.Kill()
				t.Error(p, "stop timeout")
			}
		})
		c := client(t, p)
		for end := time.Now().Add(25 * time.Second); ; {
			select {
			case e := <-done:
				done <- e
				t.Fatalf("%s exited: %v", p, e)
			default:
			}
			res, e := c.Get(servers.url[p] + "/readyz")
			if e == nil {
				res.Body.Close()
				if res.StatusCode == 204 {
					break
				}
			}
			if time.Now().After(end) {
				t.Fatalf("%s not ready: %v %v", p, e, res)
			}
			time.Sleep(150 * time.Millisecond)
		}
	}
	return servers
}

// Confirm an independent maintenance process settled the actual notification.
// The fixture has one writer and one changed head per Write.
func maintenance(t *testing.T, want uint64, owner string) {
	cli := store(t, "searchlight")
	defer cli.Close()
	space, e := cli.Keyspace("searchlight.flint")
	check(t, e)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	for {
		state, e := space.Inspect(ctx, hitch.Subscription{TopicID: "searchlight-maintenance", Group: "searchlight-maintain"})
		check(t, e)
		if state.NextOffset == want && state.EndOffset == want && state.Owner == owner {
			t.Log("assigned maintenance worker", owner, "acknowledged through offset", want)
			return
		}
		if state.EndOffset > want {
			t.Fatalf("notification count %d, expected %d", state.EndOffset, want)
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(100 * time.Millisecond):
		}
	}
}
