package integration

import (
	"context"
	"testing"
	"time"

	f "github.com/anaregdesign/flashlight/sdks/go"
	hitch "github.com/anaregdesign/hitch/sdk"
	s "github.com/anaregdesign/searchlight/sdks/go"
	w "github.com/anaregdesign/whistle/sdks/go"
)

// The fixture has a single active publisher and no other Whistle consumers.
// Keep the RPC peer up throughout. Check the durable cursor directly so a
// background retry after lease expiry cannot pass as a graceful handoff.
func checkHandoff(t *testing.T, current, peer target) {
	t.Helper()
	backend := store(t, "whistle")
	defer backend.Close()
	space, e := backend.Keyspace("whistle.flint")
	check(t, e)
	sub := hitch.Subscription{TopicID: "jobs", Group: "pull"}
	before, e := space.Inspect(t.Context(), sub)
	check(t, e)
	require(t, before.Owner != "" && before.Epoch > 0 && before.LeaseUntilMillis > time.Now().UnixMilli(), "expected active source assignment")
	// Two Namespaces reuse the same Topic and Group names. Exercise shop while the RPC peer still serves flint.
	shopPublisher, err := w.NewClient(client(t, "whistle"), peer.url["whistle"], "shop")
	check(t, err)
	shopReader, err := w.NewClient(client(t, "pull"), peer.url["whistle"], "shop")
	check(t, err)
	shop, err := backend.Keyspace("whistle.shop")
	check(t, err)
	publishShop := func(id string) *w.PullResponse {
		t.Helper()

		published, err := shopPublisher.Publish(t.Context(), &w.Message{Topic: "jobs", Id: id, Data: []byte(id)})
		check(t, err)
		// Relay follows publication asynchronously. Accept the body from
		// either partition and join both calls before closing the host.
		ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
		defer cancel()
		type result struct {
			got *w.PullResponse
			err error
		}
		results := make(chan result, 2)
		for part := range uint32(2) {
			go func() {
				got, err := shopReader.Pull(ctx, "pull", w.LaneNormal, part, "reader")
				results <- result{got, err}
			}()
		}
		first := <-results
		cancel()
		other := <-results
		check(t, first.err)
		require(t, first.got.Delivery != nil && first.got.Delivery.PublicationId == published.PublicationId, "wrong shop delivery")
		require(t, other.got == nil || other.got.Delivery == nil, "unexpected second delivery")
		return first.got
	}
	ackShop := func(msg *w.PullResponse) {
		ack, err := shopReader.Ack(t.Context(), msg.Receipt)
		check(t, err)
		require(t, ack.Disposition == w.StateAcknowledged, "shop ACK")
	}
	ackShop(publishShop("before-replacement"))
	epochs := [2]uint64{}
	for part := range epochs {
		state, err := shop.Inspect(t.Context(), hitch.Subscription{TopicID: "jobs", Group: "pull", Partition: uint32(part)})
		check(t, err)
		require(t, state.Owner != "" && state.Epoch > 0, "missing shop member")
		epochs[part] = state.Epoch
	}
	maintenanceClient := store(t, "searchlight")
	defer maintenanceClient.Close()
	maintenanceSpace, err := maintenanceClient.Keyspace("searchlight.flint")
	check(t, err)
	cursor := func() *hitch.ClusterInspectResponse {
		state, err := maintenanceSpace.Inspect(t.Context(), hitch.Subscription{TopicID: "searchlight-maintenance", Group: "searchlight-maintain"})
		check(t, err)
		return state
	}
	prev := cursor()
	require(t, prev.Owner == "maintenance-all" && prev.Epoch > 0, "no assigned maintenance receiver before drain")
	current.stop()
	cleared := cursor()
	require(t, cleared.Owner == "" && cleared.Epoch > prev.Epoch && cleared.LeaseUntilMillis == 0 && cleared.NextOffset == prev.NextOffset, "shared maintenance release lost progress or ownership")
	released, e := space.Inspect(t.Context(), sub)
	check(t, e)
	require(t, released.Owner == "" && released.LeaseUntilMillis == 0 && released.Epoch > before.Epoch && released.NextOffset >= before.NextOffset, "shared host did not release the source assignment")

	for part, old := range epochs {
		state, err := shop.Inspect(t.Context(), hitch.Subscription{TopicID: "jobs", Group: "pull", Partition: uint32(part)})
		check(t, err)
		require(t, state.Owner == "" && state.LeaseUntilMillis == 0 && state.Epoch > old, "shared shop member not released")
		epochs[part] = state.Epoch
	}
	launchWorker := func(combined bool) func() {
		m := settings()
		m["CARABINER_MODE"] = "worker"
		m["CARABINER_PRODUCTS"] = "whistle"
		m["CARABINER_WORKERS"] = "whistle"
		m["CARABINER_POOL_STREAMS"] = "1"
		if combined {
			delete(m, "CARABINER_PRODUCTS")
			mixed(m, "worker")
		}
		if combined {
			return startWorker(t, m, 19031)
		}
		return startWorker(t, m, 19032)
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
	first := launchWorker(true)
	owner, epoch := awaitOwner(before.Owner, released.Epoch)
	// Overlap two replicas. The peer must remain able to serve RPCs after
	// the first worker has released its assignment.
	// Confirm real maintenance and projection through the serve-only peer
	// before overlapping Whistle workers. Never duplicate the static projector.
	sl := search(t, "searchlight", peer.url["searchlight"])
	info, err := sl.DescribeIndex(t.Context(), "flint", "articles")
	check(t, err)
	_, err = sl.Write(t.Context(), &s.WriteRequest{Namespace: "flint", Index: "articles", Epoch: info.Epoch, Changes: []*s.Change{s.Put("worker-handoff", 1, &s.Field{Name: "body", Text: "worker"})}})
	check(t, err)
	maintenance(t, prev.EndOffset+1, "maintenance-worker")
	projected := db(t, "flashlight", peer.url["flashlight"])
	tuple := []*f.Scalar{{Value: &f.Scalar_StringValue{StringValue: "pending"}}}
	count, err := projected.Count(t.Context(), "tickets", "by_status", tuple)
	check(t, err)
	require(t, count >= 1, "unconfirmed static projection")
	second := launchWorker(false)
	defer second()
	first()
	workerRelease := cursor()
	require(t, workerRelease.Owner == "" && workerRelease.Epoch > cleared.Epoch && workerRelease.NextOffset == prev.EndOffset+1, "worker did not release maintenance")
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
	ackShop(publishShop("after-replacement"))
	second()
	for part, epoch := range epochs {
		state, err := shop.Inspect(t.Context(), hitch.Subscription{TopicID: "jobs", Group: "pull", Partition: uint32(part)})
		check(t, err)
		require(t, state.Owner == "" && state.LeaseUntilMillis == 0 && state.Epoch > epoch, "shop member not released")
	}
	t.Log("two Whistle Namespaces, three source partitions, one stream slot and replacement ACKs")
	final, err := space.Inspect(t.Context(), sub)
	check(t, err)
	require(t, final.Owner == "" && final.LeaseUntilMillis == 0 && final.Epoch > epoch, "worker did not relinquish assignment")
	t.Log("shared and worker handoffs cleared the lease, advanced the epoch and preserved delivery through the RPC peer")
}
