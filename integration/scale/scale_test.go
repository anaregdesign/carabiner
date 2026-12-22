//go:build scale

package scale

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	hitch "github.com/anaregdesign/hitch/sdk"
	w "github.com/anaregdesign/whistle/sdks/go"
)

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func roots(t *testing.T, name string) *x509.CertPool {
	b, e := os.ReadFile("/test/" + name + "/ca.pem")
	must(t, e)
	r := x509.NewCertPool()
	if !r.AppendCertsFromPEM(b) {
		t.Fatal("invalid issuer")
	}
	return r
}
func pair(t *testing.T, name string) tls.Certificate {
	p := "/test/" + name + "/"
	cert, e := tls.LoadX509KeyPair(p+"cert.pem", p+"key.pem")
	must(t, e)
	return cert
}
func client(t *testing.T, name string) *http.Client {
	cfg := &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: roots(t, "server"), Certificates: []tls.Certificate{pair(t, name)}}
	c := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{TLSClientConfig: cfg, ForceAttemptHTTP2: true}}
	t.Cleanup(c.CloseIdleConnections)
	return c
}

const namespaces = 9

func launch(t *testing.T, id string, port int) (string, func()) {
	t.Helper()
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	healthAddr := fmt.Sprintf("127.0.0.1:%d", port+1000)
	var declarations []string
	for i := range namespaces {
		declarations = append(declarations, fmt.Sprintf(`{"name":"t%d","topics":[{"name":"jobs","publish_client_uri":"spiffe://whistle.test/app","subscriptions":[{"name":"pull","redrive_topic":"retry-pull","pull_client_uri":"spiffe://whistle.test/pull","operators":[{"name":"ops","client_uri":"spiffe://whistle.test/ops"}]}]}]}`, i))
	}
	p := exec.Command("/tools/carabiner")
	p.Stdout, p.Stderr = os.Stdout, os.Stderr
	p.Env = []string{
		"CARABINER_PRODUCTS=whistle", "CARABINER_MODE=all", "CARABINER_WORKERS=whistle", "CARABINER_POOL_WORKERS=1", "CARABINER_POOL_STREAMS=1",
		"CARABINER_LISTEN_ADDR=" + addr, "CARABINER_TLS_CERT_FILE=/test/server/cert.pem", "CARABINER_TLS_KEY_FILE=/test/server/key.pem",
		"CARABINER_HEALTH_ADDR=" + healthAddr,
		"WHISTLE_TLS_CLIENT_CA_FILE=/test/whistle/ca.pem", "WHISTLE_HITCH_MODE=direct", "WHISTLE_HITCH_SEEDS=1=https://store-1:8443,2=https://store-2:8443,3=https://store-3:8443",
		"WHISTLE_HITCH_CERT_FILE=/test/coordinator/cert.pem", "WHISTLE_HITCH_KEY_FILE=/test/coordinator/key.pem", "WHISTLE_HITCH_CA_FILE=/test/coordinator/ca.pem",
		"WHISTLE_HITCH_POLICY_FILE=/test/policy.json", "WHISTLE_CONSUMER_ID=" + id, "WHISTLE_NAMESPACES=[" + strings.Join(declarations, ",") + "]",
	}
	must(t, p.Start())
	done := make(chan struct{})
	var err error
	go func() { err = p.Wait(); close(done) }()
	stop := sync.OnceFunc(func() {
		_ = p.Process.Signal(syscall.SIGTERM)
		select {
		case <-done:
			if err != nil {
				t.Errorf("exit %s %v", id, err)
			}
		case <-time.After(18 * time.Second):
			_ = p.Process.Kill()
			<-done
			t.Errorf("shutdown timeout %s", id)
		}
	})
	t.Cleanup(stop)
	probe := &http.Client{Timeout: 3 * time.Second}
	base := "https://" + addr
	for until := time.Now().Add(40 * time.Second); time.Now().Before(until); {
		select {
		case <-done:
			t.Fatalf("early exit %s %v", id, err)
		default:
		}
		r, e := probe.Get("http://" + healthAddr + "/readyz")
		if e == nil {
			r.Body.Close()
			if r.StatusCode == 204 {
				return base, stop
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("readiness timeout", id)
	return "", stop
}

// Run the binary and external clients in one disposable network. Provisioning
// and membership changes use a separate operator credential.
func TestNineStores(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	cfg := func(id string) hitch.DirectConfig {
		c := hitch.DirectConfig{Credentials: hitch.Credentials{RootCAs: roots(t, id), Certificate: pair(t, id)}}
		for i := uint64(1); i <= 3; i++ {
			c.SeedStores = append(c.SeedStores, hitch.SeedStore{StoreID: i, Origin: fmt.Sprintf("https://store-%d:8443", i)})
		}
		return c
	}
	hc, e := hitch.NewDirectClient(cfg("coordinator"))
	must(t, e)
	defer hc.Close()
	admin, e := hitch.NewDirectMessagingAdmin(cfg("operator"))
	must(t, e)
	defer admin.Close()
	var positions []hitch.AssignmentPosition
	for i := range namespaces {
		for _, topic := range []string{"jobs", "retry-pull"} {
			positions = append(positions, hitch.AssignmentPosition{Keyspace: fmt.Sprintf("whistle.t%d", i), Subscription: hitch.Subscription{TopicID: topic, Group: "pull"}})
		}
	}
	observe := func() []hitch.AssignmentResult {
		r, e := hc.InspectMany(ctx, positions)
		must(t, e)
		for i, x := range r {
			must(t, x.Err)
			if !x.Confirmed || x.State == nil {
				t.Fatal("missing position", i)
			}
		}
		return r
	}
	// Each single-partition source and private redrive share a one-member
	// roster. Add the second replica for odd Namespaces only.
	assign := func(rev uint64, owner func(int) string) {
		states := observe()
		for i, p := range positions {
			state := states[i].State
			who := owner(i / 2)
			if state.Assignment.GetConsumer() == who {
				continue
			}
			_, e := admin.Rebalance(ctx, hitch.RebalancePlan{Keyspace: p.Keyspace, TopicID: p.Subscription.TopicID, Group: "pull", Reason: "host integration", RoutingRevision: state.RoutingRevision,
				Revision: rev, ClusterIncarnation: state.Incarnation, ExpectedRevisions: []uint64{state.Revision}, Workers: []hitch.Worker{{Principal: "client", Consumer: who}}})
			must(t, e)
		}
	}
	wait := func(owner func(int) string, expected uint64) []hitch.AssignmentResult {
		deadline := time.Now().Add(32 * time.Second)
		for {
			rows := observe()
			var pending []int
			for i, r := range rows {
				s, want := r.State, owner(i/2)
				if s.Owner != want || s.Epoch == 0 || i%2 == 0 && (s.NextOffset != expected || s.EndOffset != expected) || want == "" && s.LeaseUntilMillis != 0 {
					pending = append(pending, i)
				}
			}
			if len(pending) == 0 {
				return rows
			}
			if time.Now().After(deadline) {
				t.Fatalf("missing owners or progress %v first=%v", pending, rows[pending[0]].State)
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	first := func(int) string { return "worker-1" }
	second := func(int) string { return "worker-2" }
	both := func(i int) string {
		if i%2 == 1 {
			return second(i)
		}
		return first(i)
	}
	assign(1, first)
	a, stopA := launch(t, "worker-1", 17001)
	wait(first, 0)
	publisher, puller := client(t, "whistle"), client(t, "pull")
	remote := func(httpClient *http.Client, endpoint string, i int) *w.Client {
		c, e := w.NewClient(httpClient, endpoint, fmt.Sprintf("t%d", i))
		must(t, e)
		return c
	}
	deliver := func(host func(int) string, endpoint string, id string) string {
		var firstID string
		var held func()
		for i := range namespaces {
			event := fmt.Sprintf("%s-%d", id, i)
			published, e := remote(publisher, endpoint, i).Publish(ctx, &w.Message{Topic: "jobs", Id: event, Data: []byte(event)})
			must(t, e)
			c := remote(puller, host(i), i)
			msg, e := c.Pull(ctx, "pull", w.LaneNormal, 0, "reader")
			must(t, e)
			if msg.GetDelivery().GetPublicationId() != published.PublicationId || published.PublicationId == "" {
				t.Fatal("unexpected delivery", event)
			}
			confirm := func() {
				ack, e := c.Ack(ctx, msg.Receipt)
				must(t, e)
				if ack.Disposition != w.StateAcknowledged {
					t.Fatal("unconfirmed", event)
				}
			}
			// Apply pressure on one scope while every other destination progresses.
			if i == 0 {
				firstID = published.PublicationId
				held = confirm
			} else {
				confirm()
			}
		}
		held()
		return firstID
	}
	aOnly := func(int) string { return a }
	id := deliver(aOnly, a, "before")
	wait(first, 1)
	b, stopB := launch(t, "worker-2", 17002)
	assign(2, both)
	wait(both, 1)
	probe := remote(publisher, b, 0)
	must(t, os.WriteFile("/sync/active", []byte("ready"), 0600))
	healthy := 0
	for {
		result, e := probe.LookupPublish(ctx, "jobs", "before-0")
		must(t, e)
		if result.PublicationId != id {
			t.Fatal("changed unaffected publication")
		}
		healthy++
		if _, e = os.Stat("/sync/moved"); e == nil {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Logf("healthy RPCs through leader move %d", healthy)
	hosts := func(i int) string {
		if i%2 == 1 {
			return b
		}
		return a
	}
	deliver(hosts, a, "split")
	before := wait(both, 2)
	stopA()
	// Whistle must release local pins under SIGTERM. A still-managed peer
	// cannot acquire these positions until the operator changes their roster.
	after := observe()
	for i, r := range after {
		old, s := before[i].State, r.State
		if both(i/2) == first(i/2) {
			if s.Owner != "" || s.LeaseUntilMillis != 0 || s.Epoch <= old.Epoch {
				t.Fatal("missing conditional release", i)
			}
		} else if old.Epoch != s.Epoch || old.Owner != s.Owner {
			t.Fatal("peer lease changed", i)
		}
	}
	assign(3, second)
	wait(second, 2)
	deliver(func(int) string { return b }, b, "after")
	wait(second, 3)
	stopB()
	wait(func(int) string { return "" }, 3)
}
