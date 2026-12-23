package integration

import (
	"bytes"
	"context"
	"os"
	"testing"
	"time"

	f "github.com/anaregdesign/flashlight/sdks/go"
	hitch "github.com/anaregdesign/hitch/sdk"
)

func TestFlashlightHandoff(t *testing.T) {
	if os.Getenv("RUN_MODE") != "shared" {
		t.Skip("run integration/run.sh shared with CARABINER_TEST_CASE=flashlight-handoff")
	}
	prepare(t)
	client := store(t, "flashlight")
	defer client.Close()
	space, err := client.Keyspace("flashlight.flint")
	check(t, err)
	sub := hitch.Subscription{TopicID: "changes", Group: "flashlight-projections", Partition: 0}
	inspect := func(phase string) *hitch.ClusterInspectResponse {
		t.Helper()
		state, err := space.Inspect(t.Context(), sub)
		check(t, err)
		t.Logf("INSPECT phase=%s now_ns=%d owner=%q epoch=%d lease_until_ms=%d generation=%d incarnation=%x next_offset=%d assignment=%v", phase, time.Now().UnixNano(), state.GetOwner(), state.GetEpoch(), state.GetLeaseUntilMillis(), state.GetGeneration(), state.GetIncarnation(), state.GetNextOffset(), state.GetAssignment())
		return state
	}
	config := func(consumer string) map[string]string {
		m := settings()
		m["CARABINER_MODE"], m["CARABINER_PRODUCTS"], m["CARABINER_WORKERS"] = "worker", "flashlight", "flashlight"
		m["FLASHLIGHT_WORKLOADS"] = "projection"
		m["FLASHLIGHT_PROJECTION_CONSUMER"], m["FLASHLIGHT_PROJECTION_PARTITION"] = consumer, "0"
		return m
	}
	stopObserver := startWorker(t, config("observer"), 19130)
	for end := time.Now().Add(5 * time.Second); ; {
		state := inspect("observer-active")
		if state.GetOwner() == "observer" {
			break
		}
		if time.Now().After(end) {
			t.Fatal("observer did not acquire the Group")
		}
		time.Sleep(100 * time.Millisecond)
	}
	stopObserver()
	before := inspect("after-observer-join")
	if before.GetOwner() != "observer" || before.GetLeaseUntilMillis() <= time.Now().UnixMilli() || before.GetNextOffset() != 0 {
		t.Fatalf("no live observer lease after join: %v", before)
	}
	h := replica(t, 18022, "serve")
	defer h.stop()
	stopProjector := startWorker(t, config("projector"), 19131)
	defer stopProjector()
	projectorStart := inspect("projector-start")
	if projectorStart.GetOwner() != "observer" || projectorStart.GetEpoch() != before.GetEpoch() {
		t.Fatalf("unexpected owner before expiry: %v", projectorStart)
	}
	flash := db(t, "flashlight", h.url["flashlight"])
	key := f.Key{Collection: "tickets", ID: "handoff-observed"}
	_, err = flash.Put(t.Context(), key, `{"status":"handoff-observed"}`, f.Exists(false))
	check(t, err)
	tuple := []*f.Scalar{{Value: &f.Scalar_StringValue{StringValue: "handoff-observed"}}}
	deadline := time.UnixMilli(before.GetLeaseUntilMillis())
	time.Sleep(max(0, time.Until(deadline.Add(-500*time.Millisecond))))
	near := inspect("before-deadline")
	if !time.Now().Before(deadline) {
		t.Fatal("before-deadline observation missed the measured deadline")
	}
	if near.GetOwner() != "observer" || near.GetEpoch() != before.GetEpoch() ||
		near.GetNextOffset() != before.GetNextOffset() || near.GetLeaseUntilMillis() != before.GetLeaseUntilMillis() ||
		near.GetGeneration() != before.GetGeneration() || !bytes.Equal(near.GetIncarnation(), before.GetIncarnation()) {
		t.Fatalf("unexpected pre-expiry state: %v", near)
	}
	preCtx, preCancel := context.WithTimeout(t.Context(), 5*time.Second)
	count, err := flash.Count(preCtx, "tickets", "by_status", tuple)
	preCancel()
	check(t, err)
	t.Logf("COUNT phase=before-deadline now_ns=%d count=%d", time.Now().UnixNano(), count)
	if !time.Now().Before(deadline) || count != 0 {
		t.Fatalf("projected before observed deadline: owner=%q count=%d", near.GetOwner(), count)
	}
	time.Sleep(max(0, time.Until(deadline.Add(100*time.Millisecond))))
	inspect("after-deadline")
	// One maximum projection retry backoff plus two bounded fixture operations.
	const operationBudget = 5 * time.Second
	postCtx, postCancel := context.WithDeadline(t.Context(), deadline.Add(10*time.Second+2*operationBudget))
	defer postCancel()
	for {
		count, err = flash.Count(postCtx, "tickets", "by_status", tuple)
		if err == nil && count == 1 {
			t.Logf("COUNT phase=projected now_ns=%d count=%d", time.Now().UnixNano(), count)
			break
		}
		if postCtx.Err() != nil {
			t.Fatalf("projection failed to progress after lease deadline: count=%d err=%v", count, err)
		}
		time.Sleep(100 * time.Millisecond)
	}
	after := inspect("projected")
	if after.GetOwner() != "projector" || after.GetEpoch() <= before.GetEpoch() ||
		after.GetNextOffset() <= before.GetNextOffset() || after.GetGeneration() != before.GetGeneration() ||
		!bytes.Equal(after.GetIncarnation(), before.GetIncarnation()) {
		t.Fatalf("unexpected post-handoff state: %v", after)
	}
}
