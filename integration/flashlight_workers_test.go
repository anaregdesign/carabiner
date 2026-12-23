package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	f "github.com/anaregdesign/flashlight/sdks/go"
)

func flashlightWorkers(t *testing.T) {
	t.Run("publisher", func(t *testing.T) {
		m := settings()
		m["CARABINER_MODE"], m["CARABINER_PRODUCTS"], m["CARABINER_WORKERS"] = "all", "searchlight,flashlight", "flashlight"
		for key, value := range m {
			if strings.HasPrefix(key, "FLASHLIGHT_HITCH_") || key == "FLASHLIGHT_NAMESPACES" {
				m["WORKER_"+key] = value
			}
		}
		m["WORKER_FLASHLIGHT_WORKLOADS"] = "ttl"
		path := t.TempDir() + "/apply.json"
		m["FLASHLIGHT_APPLY_LATENCY_OUTPUT_FILE"] = path
		h := startWith(t, m, "127.0.0.1:18024")
		defer h.stop()
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("publisher wrote without a sample: %v", err)
		}
		c := db(t, "flashlight", h.url["flashlight"])
		_, err := c.Put(t.Context(), f.Key{Collection: "tickets", ID: "publisher"}, `{"status":"publisher"}`, f.Exists(false))
		check(t, err)
		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		defer cancel()
		for {
			data, err := os.ReadFile(path)
			if err == nil {
				var sample struct {
					UnixMS int64 `json:"unix_ms"`
					P95US  int64 `json:"p95_us"`
				}
				check(t, json.Unmarshal(data, &sample))
				require(t, sample.UnixMS > 0 && sample.P95US > 0, "invalid serving Apply sample")
				break
			}
			if !os.IsNotExist(err) || ctx.Err() != nil {
				t.Fatalf("publisher did not produce a sample: %v, %v", err, ctx.Err())
			}
			time.Sleep(100 * time.Millisecond)
		}
	})
	t.Run("publisher-rejections", func(t *testing.T) {
		m := settings()
		m["CARABINER_MODE"], m["CARABINER_PRODUCTS"] = "serve", "flashlight"
		m["FLASHLIGHT_APPLY_LATENCY_OUTPUT_FILE"] = "/tmp/rejected-publisher.json"
		listenerSettings(m, "127.0.0.1:18024")
		workerFailure(t, m, "Apply latency output requires a selected Flashlight worker")

		m = settings()
		m["CARABINER_MODE"], m["CARABINER_PRODUCTS"], m["CARABINER_WORKERS"] = "worker", "flashlight", "flashlight"
		m["FLASHLIGHT_WORKLOADS"], m["FLASHLIGHT_APPLY_LATENCY_OUTPUT_FILE"] = "ttl", "/tmp/rejected-publisher.json"
		workerFailure(t, m, "Apply latency publishing requires a serving runtime")

		m = settings()
		mixed(m, "all")
		m["CARABINER_PRODUCTS"], m["CARABINER_WORKERS"] = "flashlight", "flashlight"
		m["FLASHLIGHT_APPLY_LATENCY_OUTPUT_FILE"] = "/tmp/first-publisher.json"
		m["WORKER_FLASHLIGHT_APPLY_LATENCY_OUTPUT_FILE"] = "/tmp/other-publisher.json"
		listenerSettings(m, "127.0.0.1:18024")
		workerFailure(t, m, "worker selection does not match the open serving runtime")
	})
	t.Run("roster", func(t *testing.T) {
		orders := []string{
			"whistle,searchlight,flashlight", "whistle,flashlight,searchlight",
			"searchlight,whistle,flashlight", "searchlight,flashlight,whistle",
			"flashlight,whistle,searchlight", "flashlight,searchlight,whistle",
		}
		for _, namespaces := range []int{1, 10} {
			defs := searchlightDefinitions(0, namespaces, fmt.Sprintf("cost%d", namespaces), true)
			initializeSearchlight(t, defs)
			for i, order := range orders {
				t.Run(fmt.Sprintf("n%d-order%d", namespaces, i), func(t *testing.T) {
					m := searchlightSettings(t, defs)
					m["CARABINER_MODE"], m["CARABINER_PRODUCTS"], m["CARABINER_WORKERS"] = "worker", order, order
					m["FLASHLIGHT_WORKLOADS"] = "ttl"
					m["CARABINER_POOL_WORKERS"], m["CARABINER_POOL_RECEIVERS"] = "1", "1"
					m["SEARCHLIGHT_MAINTENANCE_CONSUMER"] = fmt.Sprintf("cost-%d-%d", namespaces, i)
					workerFailure(t, m, "invalid or unschedulable receiver")
					m["CARABINER_POOL_RECEIVERS"], m["CARABINER_POOL_BYTES"] = "2", fmt.Sprint((33<<20)-1)
					workerFailure(t, m, "workerpool:")
					m["CARABINER_POOL_BYTES"] = fmt.Sprint(33 << 20)
					stop := startWorker(t, m, 19032)
					stop()
				})
			}
		}
	})
	t.Run("managed-three-receivers", func(t *testing.T) {
		m := settings()
		m["CARABINER_MODE"], m["CARABINER_PRODUCTS"], m["CARABINER_WORKERS"] = "worker", "whistle,searchlight,flashlight", "whistle,searchlight,flashlight"
		m["FLASHLIGHT_WORKLOADS"], m["FLASHLIGHT_PROJECTION_CONSUMER"] = "projection", "projector"
		m["FLASHLIGHT_PROJECTION_PRINCIPAL"] = "flashlight-fixture"
		m["SEARCHLIGHT_MAINTENANCE_CONSUMER"] = "three-receivers"
		workerFailure(t, m, "invalid or unschedulable receiver")
		m["CARABINER_POOL_RECEIVERS"] = "3"
		stop := startWorker(t, m, 19032)
		stop()
	})
}

func workerFailure(t *testing.T, m map[string]string, want string) {
	t.Helper()
	out, err := run(t, m, "")
	if err == nil || !strings.Contains(out, want) || strings.Contains(out, "phase=bind") {
		t.Fatalf("expected pre-bind failure %q, err=%v output=%s", want, err, out)
	}
}
