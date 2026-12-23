//go:build scale

package host

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime"
	"runtime/pprof"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	hitch "github.com/anaregdesign/hitch/sdk"
	w "github.com/anaregdesign/whistle/sdks/go"
)

// The two invocation modes run in separate processes. A host whose deadline
// expired must exit before its replacement opens the same scopes.
func TestScopeQualification(t *testing.T) {
	if os.Getenv("CARABINER_FIXTURE") != "nine" {
		t.Skip("requires disposable nine-Store cluster")
	}
	if os.Getenv("CARABINER_EXPIRE") == "1" {
		qualify(t, "expiry", 1, "expired", "1ns")
		return
	}
	for _, q := range []struct {
		name       string
		partitions uint32
	}{{"expiry", 1}, {"extra", 1}, {"medium", 128}, {"scale", 4096}} {
		t.Run(q.name, func(t *testing.T) { qualify(t, q.name, q.partitions, "next-"+q.name, "180s") })
	}
}

func qualify(t *testing.T, namespace string, partitions uint32, id, grace string) {
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	credentials := func(authority, who string) hitch.Credentials {
		pem, err := os.ReadFile("/test/" + authority + "/ca.pem")
		must(err)
		roots := x509.NewCertPool()
		if !roots.AppendCertsFromPEM(pem) {
			t.Fatal("fixture CA")
		}
		dir := "/test/" + who + "/"
		crt, err := tls.LoadX509KeyPair(dir+"cert.pem", dir+"key.pem")
		must(err)
		return hitch.Credentials{RootCAs: roots, Certificate: crt}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	cfg := hitch.DirectConfig{Credentials: credentials("coordinator", "coordinator")}
	for i := uint64(1); i <= 3; i++ {
		cfg.SeedStores = append(cfg.SeedStores, hitch.SeedStore{StoreID: i, Origin: fmt.Sprintf("https://store-%d:8443", i)})
	}
	observer, err := hitch.NewDirectClient(cfg)
	must(err)
	defer observer.Close()
	position := hitch.AssignmentPosition{Keyspace: "whistle." + namespace, Subscription: hitch.Subscription{TopicID: "jobs", Group: "pull"}}
	inspect := func() (string, uint64, uint64, int64) {
		r, err := observer.InspectMany(ctx, []hitch.AssignmentPosition{position})
		must(err)
		must(r[0].Err)
		s := r[0].State
		if !r[0].Confirmed || s == nil {
			t.Fatal("missing observation")
		}
		return s.Owner, s.Epoch, s.NextOffset, int64(s.LeaseUntilMillis)
	}
	var previous uint64
	if namespace == "expiry" && grace != "1ns" {
		owner, epoch, next, lease := inspect()
		if owner != "expired" || lease <= time.Now().UnixMilli() || next != 1 {
			t.Fatal("missing original live lease", owner, epoch, next, lease)
		}
		previous = epoch
		t.Logf("observed prior owner with %dms left at epoch %d", lease-time.Now().UnixMilli(), epoch)
	}
	env := map[string]string{
		"CARABINER_PRODUCTS": "whistle", "CARABINER_MODE": "all", "CARABINER_WORKERS": "whistle",
		"CARABINER_POOL_WORKERS": "1", "CARABINER_POOL_STREAMS": "1", "CARABINER_POOL_RECEIVERS": "1",
		"CARABINER_SHUTDOWN_TIMEOUT": grace, "CARABINER_LISTEN_ADDR": "127.0.0.1:17001",
		"CARABINER_TLS_CERT_FILE": "/test/server/cert.pem", "CARABINER_TLS_KEY_FILE": "/test/server/key.pem",
		"WHISTLE_HITCH_MODE": "direct", "WHISTLE_HITCH_SEEDS": "1=https://store-1:8443,2=https://store-2:8443,3=https://store-3:8443",
		"WHISTLE_TLS_CLIENT_CA_FILE": "/test/whistle/ca.pem", "WHISTLE_HITCH_CERT_FILE": "/test/coordinator/cert.pem",
		"WHISTLE_HITCH_KEY_FILE": "/test/coordinator/key.pem", "WHISTLE_HITCH_CA_FILE": "/test/coordinator/ca.pem",
		"WHISTLE_HITCH_POLICY_FILE": "/test/policy.json", "WHISTLE_CONSUMER_ID": id,
		"WHISTLE_NAMESPACES": fmt.Sprintf(`[{"name":"%s","topics":[{"name":"jobs","publish_client_uri":"spiffe://whistle.test/app","subscriptions":[{"name":"pull","redrive_topic":"retry-pull","pull_client_uri":"spiffe://whistle.test/pull","operators":[{"name":"ops","client_uri":"spiffe://whistle.test/ops"}]}]}]}]`, namespace),
	}
	remote := func(who string) *w.Client {
		c := credentials("server", who)
		tr := &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: c.RootCAs, Certificates: []tls.Certificate{c.Certificate}}, ForceAttemptHTTP2: true}
		t.Cleanup(tr.CloseIdleConnections)
		cl, err := w.NewClient(&http.Client{Transport: tr, Timeout: 20 * time.Second}, "https://127.0.0.1:17001", namespace)
		must(err)
		return cl
	}
	pub, pull := remote("whistle"), remote("pull")
	runtime.GC()
	sampler, stop := context.WithCancel(ctx)
	defer stop()
	sampled := make(chan struct{})
	var peak uint64
	var goroutines int
	go func() {
		defer close(sampled)
		tick := time.NewTicker(25 * time.Millisecond)
		defer tick.Stop()
		for {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			peak = max(peak, m.HeapAlloc)
			goroutines = max(goroutines, runtime.NumGoroutine())
			select {
			case <-sampler.Done():
				return
			case <-tick.C:
			}
		}
	}()
	start := time.Now()
	c, err := load(func(k string) (string, bool) { v, ok := env[k]; return v, ok })
	must(err)
	h, ln, err := startHost(ctx, c, start, (&net.ListenConfig{}).Listen)
	must(err)
	opened := time.Since(start)
	workers, shutdown := context.WithCancel(ctx)
	defer shutdown()
	done := make(chan error, 1)
	go func() { done <- h.run(workers, ln) }()
	wait := func() {
		select {
		case e := <-done:
			t.Fatalf("early exit %v", e)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(25 * time.Millisecond):
		}
	}
	<-h.pool.Started()
	for !h.ready(ctx) {
		wait()
	}
	ready := time.Since(start)
	msg, err := pub.Publish(ctx, &w.Message{Topic: "jobs", Id: id, Data: []byte("qualification")})
	must(err)
	sum := sha256.Sum256([]byte("publication/" + msg.PublicationId))
	position.Subscription.Partition = binary.BigEndian.Uint32(sum[:4]) % partitions
	retries := 0
	for {
		got, err := pull.Pull(ctx, "pull", w.LaneNormal, position.Subscription.Partition, "reader")
		if err != nil && (connect.CodeOf(err) == connect.CodeAborted || connect.CodeOf(err) == connect.CodeUnavailable) {
			retries++
			wait()
			continue
		}
		must(err)
		if got.Receipt == nil {
			wait()
			continue
		}
		if msg.PublicationId == "" || got.GetDelivery().GetPublicationId() != msg.PublicationId {
			t.Fatal("incorrect delivery")
		}
		ack, err := pull.Ack(ctx, got.Receipt)
		must(err)
		if ack.Disposition != w.StateAcknowledged {
			t.Fatal("ACK not confirmed")
		}
		break
	}
	confirmed := time.Since(start)
	owner, epoch, next, _ := inspect()
	// The product ACK commits disposition before the transport advances
	// its durable cursor. Observe that second boundary independently.
	want := uint64(1)
	if previous != 0 {
		want++
	}
	for next < want {
		wait()
		owner, epoch, next, _ = inspect()
	}
	if owner != id || epoch <= previous || next != want {
		t.Fatal("unexpected cursor", owner, epoch, next)
	}
	reportedTransition := false
	logical, physical, err := observeStreamFootprint(ctx, done, func() (int, int, error) {
		var stacks bytes.Buffer
		err := pprof.Lookup("goroutine").WriteTo(&stacks, 2)
		text := stacks.String()
		logical := strings.Count(text, "github.com/anaregdesign/hitch/sdk.(*SubscriptionSet).runSet(")
		physical := strings.Count(text, "github.com/anaregdesign/hitch/sdk.(*setRoute).start.func3(")
		if physical == 0 && !reportedTransition {
			reportedTransition = true
			for stack := range strings.SplitSeq(text, "\n\n") {
				if strings.Contains(stack, "github.com/anaregdesign/hitch/sdk.(*SubscriptionSet).runSet(") {
					t.Logf("post-cursor stream transition: logical=%d physical=%d\n%s", logical, physical, stack)
				}
			}
		}
		return logical, physical, err
	})
	must(err)
	stats := h.pool.Stats()
	handoff := time.Now()
	shutdown()
	err = <-done
	elapsed := time.Since(handoff)
	stop()
	<-sampled
	t.Logf("namespace=%s scopes=%d open=%v ready=%v confirmed=%v partition=%d registered=%d receivers=%d logical=%d physical=%d heap_peak_sample=%d goroutines=%d retries=%d shutdown=%v err=%v", namespace, partitions*2, opened, ready, confirmed, position.Subscription.Partition, stats.Registered, stats.Used.Receivers, logical, physical, peak, goroutines, retries, elapsed, err)
	if grace == "1ns" {
		if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "release unconfirmed") {
			t.Fatal("expected unconfirmed release")
		}
		return
	}
	must(err)
	owner, newEpoch, cursor, until := inspect()
	if owner != "" || newEpoch <= epoch || cursor != next || until != 0 {
		t.Fatalf("unreleased or lost progress %q %d/%d %d/%d until %d", owner, newEpoch, epoch, cursor, next, until)
	}
	if stats.Used.Receivers != 1 || logical != 1 || physical < 1 || physical > 9 {
		t.Fatal("unexpected stream or Receiver usage")
	}
}
