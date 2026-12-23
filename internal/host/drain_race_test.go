package host

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anaregdesign/camp/workerpool"
)

// One short-lived certificate authenticates both peers of the loopback test.
func drainTLS(t *testing.T) (*tls.Config, *tls.Config) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leaf := &x509.Certificate{
		SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour),
		IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)},
		URIs:        []*url.URL{{Scheme: "spiffe", Host: "fixture", Path: "/client"}},
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, leaf, leaf, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	pair := []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}
	return &tls.Config{MinVersion: tls.VersionTLS13, Certificates: pair, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: roots},
		&tls.Config{MinVersion: tls.VersionTLS13, Certificates: pair, RootCAs: roots}
}

// A reset removes an HTTP/2 stream from the connection before its handler
// necessarily returns. Hold the admitted handler through the shutdown deadline.
func TestHTTP2ResetBlocksHandoff(t *testing.T) {
	serverTLS, clientTLS := drainTLS(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	var released atomic.Bool
	closed := make(chan struct{})
	s := &stub{prefix: "/rpc/", closed: func() { close(closed) }}
	cfg := config{tls: serverTLS, grace: 250 * time.Millisecond, plans: []plan{{product: "whistle", open: func(context.Context) (instance, error) {
		return instance{rpc: s, resource: s, handoff: func(context.Context) error { released.Store(true); return nil }}, nil
	}}}}
	h, err := open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	entered := make(chan int, 1)
	cancelled, resume := make(chan struct{}), make(chan struct{})
	unblock := sync.OnceFunc(func() { close(resume) })
	defer unblock()
	h.handlers["/rpc/"] = http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		entered <- r.ProtoMajor
		<-r.Context().Done()
		close(cancelled)
		<-resume
	})
	done := make(chan error, 1)
	go func() { done <- h.run(ctx, ln) }()
	tr := &http.Transport{TLSClientConfig: clientTLS, ForceAttemptHTTP2: true}
	defer tr.CloseIdleConnections()
	guard, cancelGuard := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancelGuard()
	call, cancel := context.WithCancel(guard)
	defer cancel()
	req, err := http.NewRequestWithContext(call, http.MethodPost, "https://"+ln.Addr().String()+"/rpc/Call", nil)
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		resp, err := tr.RoundTrip(req)
		if resp != nil {
			resp.Body.Close()
		}
		result <- err
	}()
	select {
	case major := <-entered:
		if major != 2 {
			t.Fatalf("expected HTTP/2, got HTTP/%d", major)
		}
	case err := <-result:
		t.Fatal("RPC returned before admission", err)
	case <-guard.Done():
		t.Fatal("no handler admission")
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatal("expected client cancellation", err)
		}
	case <-guard.Done():
		t.Fatal("HTTP/2 reset timed out")
	}
	select {
	case <-cancelled:
	case <-guard.Done():
		t.Fatal("handler did not observe stream reset")
	}
	tr.CloseIdleConnections()
	stop()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "release unconfirmed") || released.Load() {
			t.Fatalf("shutdown with a blocked handler: err=%v released=%v", err, released.Load())
		}
	case <-guard.Done():
		t.Fatal("shutdown ignored deadline")
	}
	select {
	case <-closed:
		t.Fatal("runtime closed while handler still running")
	default:
	}
	unblock()
	select {
	case <-closed:
		if released.Load() {
			t.Fatal("late handoff after the deadline")
		}
	case <-guard.Done():
		t.Fatal("shutdown did not finish after handler returned")
	}
}

// Close wakes Accept but reports an error to Server.Shutdown. A listener
// error must still join the worker and close the runtime without releasing.
type closeErrorListener struct {
	started, closed chan struct{}
	stop            context.CancelFunc
	once            sync.Once
	failure         error
}

func (l *closeErrorListener) Addr() net.Addr { return &net.TCPAddr{} }
func (l *closeErrorListener) Accept() (net.Conn, error) {
	<-l.started
	l.stop()
	<-l.closed
	return nil, net.ErrClosed
}
func (l *closeErrorListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return l.failure
}

func TestListenerCloseErrorJoinsAndCloses(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	l := &closeErrorListener{started: make(chan struct{}), closed: make(chan struct{}), stop: stop, failure: errors.New("listener close failed")}
	var released, joined, closed atomic.Bool
	s := &stub{prefix: "/rpc/", closed: func() {
		if !joined.Load() {
			t.Error("closed before worker returned")
		}
		closed.Store(true)
	}}
	cfg := config{grace: 3 * time.Second, limits: workerpool.DefaultLimits(), tls: &tls.Config{Certificates: []tls.Certificate{{}}, MinVersion: tls.VersionTLS13},
		plans: []plan{{product: "whistle", open: func(context.Context) (instance, error) {
			return instance{resource: s, rpc: s,
				register: func(pool *workerpool.Pool, _ int) error {
					return pool.Register(workerpool.Task{ID: "job", Step: func(context.Context) workerpool.Result {
						close(l.started)
						<-pool.Quiescing()
						<-l.closed
						joined.Store(true)
						return workerpool.Result{}
					}})
				},
				handoff: func(context.Context) error { released.Store(true); return nil },
			}, nil
		}}},
	}
	h, err := open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	err = h.run(ctx, l)
	if !errors.Is(err, l.failure) || !strings.Contains(err.Error(), "release unconfirmed") || !joined.Load() || !closed.Load() || released.Load() {
		t.Fatalf("listener close error: err=%v joined=%v closed=%v released=%v", err, joined.Load(), closed.Load(), released.Load())
	}
}
