package integration

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"
)

func launch(t *testing.T, m map[string]string) (func(), chan error) {
	t.Helper()
	cmd := exec.Command("/tools/carabiner")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	for k, v := range m {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	check(t, cmd.Start())
	t.Logf("carabiner process pid=%d", cmd.Process.Pid)
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	stop := sync.OnceFunc(func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		select {
		case err := <-done:
			if err != nil {
				t.Error("carabiner exit", err)
			}
		case <-time.After(13 * time.Second):
			_ = cmd.Process.Kill()
			t.Error("stop timeout")
		}
	})
	t.Cleanup(stop)
	return stop, done
}

func shared(t *testing.T) target { return replica(t, 18020, "all") }
func replica(t *testing.T, port int, mode string) target {
	addr := fmt.Sprintf("127.0.0.1:%d", port)

	m := settings()
	m["CARABINER_MODE"] = mode
	if mode == "all" {
		mixed(m, mode)
	} else {
		m["CARABINER_POOL_RECEIVERS"] = "0"
	}
	return startWith(t, m, addr)
}
func listenerSettings(m map[string]string, addr string) {
	m["CARABINER_LISTEN_ADDR"] = addr
	m["CARABINER_TLS_CERT_FILE"] = "/test/server/cert.pem"
	m["CARABINER_TLS_KEY_FILE"] = "/test/server/key.pem"
}

func startWorker(t *testing.T, m map[string]string, port int) func() {
	t.Helper()
	m["CARABINER_HEALTH_ADDR"] = fmt.Sprintf("127.0.0.1:%d", port)
	stop, done := launch(t, m)
	awaitHealth(t, m["CARABINER_HEALTH_ADDR"], done)
	return stop
}

func awaitHealth(t *testing.T, addr string, done chan error) {
	t.Helper()
	c := &http.Client{Timeout: 3 * time.Second}
	url := "http://" + addr
	for end := time.Now().Add(24 * time.Second); ; {
		select {
		case e := <-done:
			done <- e
			t.Fatalf("early exit: %v", e)
		default:
		}
		r, e := c.Get(url + "/readyz")
		if e == nil {
			r.Body.Close()
			if r.StatusCode == 204 {
				break
			}
		}
		if time.Now().After(end) {
			t.Fatalf("not ready: %v %v", e, r)
		}
		time.Sleep(100 * time.Millisecond)
	}
	for _, path := range []string{"/readyz", "/livez"} {
		for _, method := range []string{"GET", "HEAD"} {
			req, e := http.NewRequestWithContext(t.Context(), method, url+path, nil)
			check(t, e)
			r, e := c.Do(req)
			check(t, e)
			b, e := io.ReadAll(r.Body)
			r.Body.Close()
			check(t, e)
			require(t, r.StatusCode == 204 && len(b) == 0 && r.Header.Get("Cache-Control") == "no-store", "probe response")
		}
	}
	for _, path := range []string{"/flashlight/metrics", "/flashlight.v1.DocumentService/Get"} {
		r, e := c.Get(url + path)
		check(t, e)
		r.Body.Close()
		require(t, r.StatusCode == 404, "unexpected health route "+path)
	}
}

func startWith(t *testing.T, m map[string]string, addr string) target {
	url := "https://" + addr
	listenerSettings(m, addr)
	host, port, e := net.SplitHostPort(addr)
	check(t, e)
	n, e := strconv.Atoi(port)
	check(t, e)
	m["CARABINER_HEALTH_ADDR"] = net.JoinHostPort(host, strconv.Itoa(n+1000))
	stop, done := launch(t, m)
	awaitHealth(t, m["CARABINER_HEALTH_ADDR"], done)
	for _, path := range []string{"/livez", "/readyz"} {
		r, e := client(t, "searchlight").Get(url + path)
		check(t, e)
		r.Body.Close()
		require(t, r.StatusCode == 404, "health path on RPC listener")
	}
	for _, path := range []string{"/flashlight/metrics", "/flashlight.v1.DocumentService/Get"} {
		if r, err := client(t, "").Get(url + path); err == nil {
			r.Body.Close()
			t.Fatalf("TLS accepted anonymous request to %s", path)
		}
	}
	h := target{url: map[string]string{}, shared: true, stop: stop}
	for _, p := range products {
		h.url[p] = url
	}
	return h
}
func node(t *testing.T, url, mode string) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/local/bin/node", "/clients/clients.mjs", url, mode)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	check(t, cmd.Run())
}
