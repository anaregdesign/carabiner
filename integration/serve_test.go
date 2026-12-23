package integration

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	f "github.com/anaregdesign/flashlight/sdks/go"
	sd "github.com/anaregdesign/searchlight/sdks/go/direct"
)

const expiredByServe = "serve-expired"

// CAR-WORK-01. A process in serve mode answers RPC and runs no product work.
// An expired Document must outlive several TTL passes. A TTL Worker removes it
// later in checkDocumentTTL, so only a worker may reclaim records.
func serveRunsNoWork(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	h := replica(t, 18022, "serve")
	defer h.stop()
	client := db(t, "flashlight", h.url["flashlight"])
	key := f.Key{Collection: "transient", ID: f.ID(expiredByServe)}
	op, err := f.PutOperation(key, `{"active":true}`, f.Exists(false))
	check(t, err)
	op, err = op.WithTTL(time.UnixMicro(1).UTC())
	check(t, err)
	_, err = client.Apply(ctx, op)
	check(t, err)
	// The baseline collector starts after one second and sleeps between passes.
	for end := time.Now().Add(6 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		_, err = client.Get(ctx, key)
		if connect.CodeOf(err) == connect.CodeNotFound {
			t.Fatal("serve mode reclaimed an expired Document")
		}
		check(t, err)
	}
	t.Log("serve mode left an expired Document untouched across six seconds")
}

// CAR-WORK-04. Events need the replay Topic and Group on the Stores. The Store
// policy of this fixture has none for the Namespace shop. Initialization and a
// host with the same registration must both fail closed. The host opens nothing
// else, binds no listener and starts no worker.
func eventsRequirePolicy(t *testing.T) {
	events := []sd.Index{{Name: "eventful", Namespace: "shop", Fields: []string{"body"}, Partitions: 1,
		Writers: []string{"spiffe://searchlight.test/app"}, MaintenanceEvents: true}}
	cli := store(t, "searchlight")
	defer cli.Close()
	err := sd.Initialize(t.Context(), cli, events)
	require(t, err != nil, "initialized events without a replay Topic")
	t.Log("initializer refused:", err)
	b, err := json.Marshal(events)
	check(t, err)
	m := settings()
	mixed(m, "worker")
	m["CARABINER_PRODUCTS"], m["CARABINER_WORKERS"] = "searchlight", "searchlight"
	m["SEARCHLIGHT_INDEXES"] = string(b)
	m["CARABINER_HEALTH_ADDR"] = "127.0.0.1:19040"
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/tools/carabiner")
	for k, v := range m {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	out, err := cmd.CombinedOutput()
	log := string(out)
	if err == nil || ctx.Err() != nil || !strings.Contains(log, "product=searchlight phase=open") ||
		!strings.Contains(log, "product=carabiner phase=startup elapsed") || strings.Contains(log, "success=true") ||
		strings.Contains(log, "phase=bind") || !strings.Contains(log, "messaging permission denied") {
		t.Fatalf("host must fail closed during open, err=%v log=%s", err, log)
	}
	t.Log("host refused events registration:", strings.TrimSpace(log[max(0, len(log)-300):]))
}
