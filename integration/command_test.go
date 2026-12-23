package integration

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	f "github.com/anaregdesign/flashlight/sdks/go"
	w "github.com/anaregdesign/whistle/sdks/go"
	"google.golang.org/protobuf/proto"
)

// Only the Flashlight runtime in the shared host can reclaim these records.
// Keep the selected collection independent of the fixture's change feed.
func checkDocumentTTL(t *testing.T, h target) {
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	client := db(t, "flashlight", h.url["flashlight"])
	key := func(id string) f.Key { return f.Key{Collection: "transient", ID: f.ID(id)} }
	put := func(id string, at time.Time) f.Operation {
		op, err := f.PutOperation(key(id), `{"active":true}`, f.Exists(false))
		check(t, err)
		if !at.IsZero() {
			op, err = op.WithTTL(at)
			check(t, err)
		}
		return op
	}
	future := time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
	_, err := client.Apply(ctx, put("past", time.UnixMicro(1).UTC()), put("future", future), put("ordinary", time.Time{}))
	check(t, err)
	// The Worker also reclaims the record a serving process left untouched.
	for _, id := range []string{"past", expiredByServe} {
		for {
			_, err = client.Get(ctx, key(id))
			if connect.CodeOf(err) == connect.CodeNotFound {
				break
			}
			check(t, err)
			time.Sleep(100 * time.Millisecond)
		}
	}
	kept, err := client.Get(ctx, key("future"))
	check(t, err)
	require(t, kept.ExpireTime != nil && kept.ExpireTime.Equal(future), "future TTL changed")
	ordinary, err := client.Get(ctx, key("ordinary"))
	check(t, err)
	require(t, ordinary.ExpireTime == nil, "unexpected TTL selection")
	t.Log("Flashlight reclaimed one expired record and retained future and unselected records")
}

// Only the loopback fixture acts as a subscriber. Verify the durable
// Whistle history through the public SDK on the shared origin.
func checkPushContinue(t *testing.T, h target) {
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	msg := &w.Message{Topic: "batch", Id: "durable", Data: []byte("original")}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(out http.ResponseWriter, r *http.Request) {
		d, err := w.DecodePush(r.Body)
		n, progressErr := w.PushProgress(r.Header)
		if err != nil || progressErr != nil || d.Namespace != "flint" || d.Subscription != "dispatch" || !proto.Equal(d.Message, msg) ||
			n > 33 || uint64(d.Attempt) != n+1 {
			t.Errorf("unexpected Push at checkpoint %d: %v, %v", n, err, progressErr)
			out.WriteHeader(http.StatusBadRequest)
			return
		}
		if n == 33 {
			out.WriteHeader(http.StatusNoContent)
			return
		}
		if err := w.ContinuePush(out, n+1); err != nil {
			t.Error(err)
		}
	}))
	check(t, srv.Listener.Close())
	listener, err := net.Listen("tcp4", "127.0.0.1:18733")
	check(t, err)
	srv.Listener = listener
	srv.Start()
	defer srv.Close()
	publisher := message(t, "whistle", h.url["whistle"])
	event, err := publisher.Publish(ctx, msg)
	check(t, err)
	for {
		state, err := publisher.GetEvent(ctx, w.ByPublicationID(event.PublicationId))
		check(t, err)
		if len(state.Subscriptions) == 1 && state.Subscriptions[0].State == w.StateAcknowledged {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	history, err := publisher.ListDeliveryHistory(ctx, &w.ListDeliveryHistoryRequest{PublicationId: event.PublicationId, Subscription: "dispatch", PageSize: 100})
	check(t, err)
	require(t, len(history.Records) == 68, "expected 34 reservations and 34 decisions")
	for i := range 34 {
		r := history.Records[2*i+1]
		status, outcome, settled := uint32(409), w.StateContinued, uint64(0)
		if i == 33 {
			status, outcome, settled = 204, w.StateAcknowledged, 1
		}
		if r.PublicationId != event.PublicationId || r.Attempt != uint32(i+1) || r.HttpStatus != status || r.Outcome != outcome ||
			r.FailureCount != 0 || r.Checkpoint != uint64(min(i+1, 33)) || r.SettledNext != settled {
			t.Fatalf("unexpected decision %d: %v", i, r)
		}
	}
	t.Log("Whistle preserved one publication across 33 continuations, no failures and a final ACK")
}
