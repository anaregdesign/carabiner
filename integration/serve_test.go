package integration

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	f "github.com/anaregdesign/flashlight/sdks/go"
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
