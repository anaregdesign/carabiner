package integration

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

type capture struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (c *capture) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buf.Write(p)
}
func (c *capture) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buf.String()
}

// run starts the real executable and returns its log and exit status. With a
// health address it waits for readiness, then requests a planned shutdown.
func run(t *testing.T, m map[string]string, health string) (string, error) {
	t.Helper()
	cmd := exec.Command("/tools/carabiner")
	log := &capture{}
	cmd.Stdout, cmd.Stderr = log, log
	for k, v := range m {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	check(t, cmd.Start())
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	if health == "" {
		select {
		case err := <-done:
			return log.String(), err
		case <-time.After(15 * time.Second):
			_ = cmd.Process.Kill()
			<-done
			t.Fatal("rejection must exit promptly\n", log.String())
		}
	}
	awaitHealth(t, health, done)
	_ = cmd.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-done:
		return log.String(), err
	case <-time.After(13 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatal("stop timeout\n", log.String())
	}
	return "", nil
}

var phases = regexp.MustCompile(`product=(\w+) phase=(open|register) elapsed=\S+ success=true`)

// reported lists the products that logged a successful phase.
func reported(log, phase string) []string {
	var names []string
	for _, m := range phases.FindAllStringSubmatch(log, -1) {
		if m[2] == phase && !slices.Contains(names, m[1]) {
			names = append(names, m[1])
		}
	}
	slices.Sort(names)
	return names
}

// CAR-WORK-01. Run the real executable over every rejected row of the Lean
// role matrix. Each must fail while loading settings, before opening any
// storage client, with the role's own message.
func rejectedRoles(t *testing.T) {
	f, err := os.Open("/test/roles.txt")
	check(t, err)
	defer f.Close()
	count := 0
	for scanner := bufio.NewScanner(f); scanner.Scan(); {
		row := strings.Fields(scanner.Text())
		if len(row) != 6 || row[3] != "0" {
			continue
		}
		role, token, selected := row[0], row[1], row[2]
		m := settings()
		m["CARABINER_MODE"], m["CARABINER_PRODUCTS"] = role, selected
		switch token {
		case "unset":
		case "empty":
			m["CARABINER_WORKERS"] = ""
		default:
			m["CARABINER_WORKERS"] = token
		}
		log, err := run(t, m, "")
		if err == nil || strings.Contains(log, "phase=open") ||
			!strings.Contains(log, "invalid CARABINER_WORKERS") && !strings.Contains(log, "all mode requires Whistle workers") {
			t.Fatalf("row %v: err=%v log=%s", row, err, log)
		}
		count++
	}
	require(t, count == 205, fmt.Sprintf("rejected %d rows", count))
	// A worker never binds an RPC listener.
	m := settings()
	m["CARABINER_MODE"], m["CARABINER_WORKERS"] = "worker", "whistle"
	listenerSettings(m, "127.0.0.1:18039")
	log, err := run(t, m, "")
	require(t, err != nil && strings.Contains(log, "worker cannot bind an RPC listener") && !strings.Contains(log, "phase=open"), "worker accepted listener settings: "+log)
	t.Log("205 rejected role rows and one listener rejection failed before opening any product")
}

// CAR-WORK-01. Representative accepted rows start for real. Only products that
// are selected for serving or work open, and only selected work registers on
// the pool. A role without selected work creates no pool.
func acceptedRoles(t *testing.T) {
	all := "whistle,searchlight,flashlight"
	for i, tc := range []struct {
		role, products, workers string
		set                     bool
		opened, registered      []string
	}{
		{"serve", all, "", false, []string{"flashlight", "searchlight", "whistle"}, nil},
		{"all", all, "", false, []string{"flashlight", "searchlight", "whistle"}, []string{"whistle"}},
		{"all", "searchlight,flashlight", "", false, []string{"flashlight", "searchlight"}, nil},
		{"all", "whistle", "whistle", true, []string{"whistle"}, []string{"whistle"}},
		{"worker", all, "whistle", true, []string{"whistle"}, []string{"whistle"}},
		{"worker", all, "searchlight", true, []string{"searchlight"}, []string{"searchlight"}},
		{"worker", all, "flashlight", true, []string{"flashlight"}, []string{"flashlight"}},
	} {
		name := fmt.Sprintf("%s/%s/%s", tc.role, tc.products, tc.workers)
		t.Run(name, func(t *testing.T) {
			m := settings()
			mixed(m, tc.role)
			m["CARABINER_MODE"], m["CARABINER_PRODUCTS"] = tc.role, tc.products
			delete(m, "CARABINER_WORKERS")
			if tc.set {
				m["CARABINER_WORKERS"] = tc.workers
			}
			health := fmt.Sprintf("127.0.0.1:%d", 19050+i)
			m["CARABINER_HEALTH_ADDR"] = health
			if tc.role != "worker" {
				listenerSettings(m, fmt.Sprintf("127.0.0.1:%d", 18030+i))
			}
			log, err := run(t, m, health)
			if err != nil {
				t.Fatalf("planned shutdown failed: %v\n%s", err, log)
			}
			if got := reported(log, "open"); !slices.Equal(got, tc.opened) {
				t.Fatalf("opened %v, want %v\n%s", got, tc.opened, log)
			}
			if got := reported(log, "register"); !slices.Equal(got, tc.registered) {
				t.Fatalf("registered %v, want %v\n%s", got, tc.registered, log)
			}
		})
	}
}
