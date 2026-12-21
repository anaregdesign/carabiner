package integration

import (
	"context"
	"testing"
	"time"

	hitch "github.com/anaregdesign/hitch/sdk"
	w "github.com/anaregdesign/whistle/sdks/go"
)

// The fixture has a single active publisher and no other Whistle consumers.
// Keep the RPC peer up throughout. Check the durable cursor directly so a
// background retry after lease expiry cannot pass as a graceful handoff.
func checkHandoff(t *testing.T, current, peer target) {
	t.Helper()
	client := store(t, "whistle")
	defer client.Close()
	space, e := client.Keyspace("whistle.flint")
	check(t, e)
	sub := hitch.Subscription{TopicID: "jobs", Group: "pull"}
	before, e := space.Inspect(t.Context(), sub)
	check(t, e)
	require(t, before.Owner != "" && before.Epoch > 0 && before.LeaseUntilMillis > time.Now().UnixMilli(), "expected active source assignment")
	current.stop()
	released, e := space.Inspect(t.Context(), sub)
	check(t, e)
	require(t, released.Owner == "" && released.LeaseUntilMillis == 0 && released.Epoch > before.Epoch && released.NextOffset >= before.NextOffset, "shared host did not release the source assignment")

	launchWorker := func() func() {
		m := settings()
		m["CARABINER_MODE"] = "worker"
		m["CARABINER_PRODUCTS"] = "whistle"
		m["CARABINER_WORKERS"] = "whistle"
		stop, _ := launch(t, m)
		return stop
	}
	awaitOwner := func(old string, epoch uint64) (string, uint64) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
		defer cancel()
		for {
			state, err := space.Inspect(ctx, sub)
			check(t, err)
			if state.Owner != "" && state.Owner != old && state.Epoch > epoch && state.NextOffset >= released.NextOffset {
				return state.Owner, state.Epoch
			}
			select {
			case <-ctx.Done():
				t.Fatal("no new worker within handoff window")
			case <-time.After(25 * time.Millisecond):
			}
		}
	}
	first := launchWorker()
	owner, epoch := awaitOwner(before.Owner, released.Epoch)
	// Overlap two replicas. The peer must remain able to serve RPCs after
	// the first worker has released its assignment.
	second := launchWorker()
	defer second()
	first()
	awaitOwner(owner, epoch)
	url := peer.url["whistle"]
	pub := message(t, "whistle", url)
	item, err := pub.Publish(t.Context(), &w.Message{Topic: "jobs", Id: "handoff-shared", Data: []byte("replacement")})
	check(t, err)
	receiver := message(t, "pull", url)
	got := pull(t, receiver, w.LaneNormal, item.PublicationId)
	ack, err := receiver.Ack(t.Context(), got.Receipt)
	check(t, err)
	require(t, ack.Disposition == w.StateAcknowledged, "replacement ACK")
	second()
	final, err := space.Inspect(t.Context(), sub)
	check(t, err)
	require(t, final.Owner == "" && final.LeaseUntilMillis == 0 && final.Epoch > epoch, "worker did not relinquish assignment")
	t.Log("shared and worker handoffs cleared the lease, advanced the epoch and preserved delivery through the RPC peer")
}
