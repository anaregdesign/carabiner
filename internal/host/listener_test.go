package host

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/anaregdesign/camp/workerpool"
)

// Deliver a terminal Accept error after the stop signal wins the race, but
// before http.Server.Shutdown can turn an accept error into ErrServerClosed.
type failingListener struct {
	stop    context.CancelFunc
	sealed  <-chan struct{}
	failure error
	closed  chan struct{}
	once    sync.Once
}

func (l *failingListener) Accept() (net.Conn, error) {
	l.stop()
	<-l.sealed
	return nil, l.failure
}
func (l *failingListener) Close() error   { l.once.Do(func() { close(l.closed) }); return nil }
func (l *failingListener) Addr() net.Addr { return &net.TCPAddr{} }

type waitForListener struct {
	*stub
	closed <-chan struct{}
}

func (s *waitForListener) Drain() {
	<-s.closed
	s.stub.Drain()
}

func TestListenerFailureDuringQuiesce(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	l := &failingListener{stop: stop, failure: errors.New("accept failed"), closed: make(chan struct{})}
	defer l.Close()
	var handoff, closed bool
	service := &waitForListener{stub: &stub{prefix: "/s/", closed: func() { closed = true }}, closed: l.closed}
	c := config{
		grace: 3 * time.Second, limits: workerpool.DefaultLimits(),
		tls: &tls.Config{Certificates: []tls.Certificate{{}}, MinVersion: tls.VersionTLS13},
		plans: []plan{{product: "whistle", open: func(context.Context) (instance, error) {
			return instance{resource: service, rpc: service,
				register: func(p *workerpool.Pool, _ int) error {
					l.sealed = p.Quiescing()
					return p.Register(workerpool.Task{ID: "job", Step: func(context.Context) workerpool.Result { return workerpool.Result{} }})
				},
				handoff: func(context.Context) error { handoff = true; return nil },
			}, nil
		}}},
	}
	h, err := open(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if err = h.run(ctx, l); !errors.Is(err, l.failure) || handoff || !closed {
		t.Fatal(err, handoff, closed)
	}
}
