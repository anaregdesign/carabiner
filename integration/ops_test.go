package integration

import (
	"bytes"
	"connectrpc.com/connect"
	"context"
	fwire "github.com/anaregdesign/flashlight/pb/flashlight/v1"
	fconn "github.com/anaregdesign/flashlight/pb/flashlight/v1/flashlightv1connect"
	f "github.com/anaregdesign/flashlight/sdks/go"
	swire "github.com/anaregdesign/searchlight/pb/searchlight/v1"
	s "github.com/anaregdesign/searchlight/sdks/go"
	wwire "github.com/anaregdesign/whistle/pb/whistle/v1"
	w "github.com/anaregdesign/whistle/sdks/go"
	"google.golang.org/protobuf/reflect/protoreflect"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func message(t *testing.T, who, url string) *w.Client {
	t.Helper()
	c, e := w.NewClient(client(t, who), url, "flint")
	check(t, e)
	return c
}
func search(t *testing.T, who, url string) *s.Client {
	t.Helper()
	c, e := s.NewClient(client(t, who), url)
	check(t, e)
	return c
}
func db(t *testing.T, who, url string) *f.Namespace {
	t.Helper()
	return f.NewClient(client(t, who), url).Namespace("flint")
}
func require(t *testing.T, yes bool, desc string) {
	t.Helper()
	if !yes {
		t.Fatal(desc)
	}
}
func pull(t *testing.T, c *w.Client, lane w.Lane, id string) *w.PullResponse {
	t.Helper()
	for range 4 {
		r, e := c.Pull(t.Context(), "pull", lane, 0, "reader")
		check(t, e)
		if r.Delivery == nil {
			continue
		}
		if r.Delivery.PublicationId != id {
			t.Fatalf("wrong publication ID %s, want %s", r.Delivery.PublicationId, id)
		}
		return r
	}
	t.Fatal("no delivery")
	return nil
}
func messaging(t *testing.T, url string, run string) {
	ctx := t.Context()
	pub := message(t, "whistle", url)
	receiver := message(t, "pull", url)
	admin := message(t, "ops", url)
	state, e := admin.GetSubscription(ctx, "pull")
	check(t, e)
	paused, e := admin.SetPaused(ctx, &w.SetPausedRequest{Subscription: "pull", Paused: true, ExpectedRevision: state.Revision, OperationId: "pause-" + run})
	check(t, e)
	_, e = admin.SetPaused(ctx, &w.SetPausedRequest{Subscription: "pull", ExpectedRevision: paused.Revision, OperationId: "resume-" + run})
	check(t, e)
	later, e := pub.Publish(ctx, &w.Message{Topic: "jobs", Id: "cancel-" + run, NotBefore: time.Now().Add(time.Hour).UnixMilli(), Data: []byte("cancel")})
	check(t, e)
	_, e = pub.CancelScheduled(ctx, later.PublicationId)
	check(t, e)
	key := "job-" + run
	due := time.Now().Add(800 * time.Millisecond).UnixMilli()
	item, e := pub.Publish(ctx, &w.Message{Topic: "jobs", Id: key, Data: []byte("scheduled"), NotBefore: due})
	check(t, e)
	found, e := pub.LookupPublish(ctx, "jobs", key)
	check(t, e)
	require(t, found.PublicationId == item.PublicationId, "lookup")
	p := pull(t, receiver, w.LaneNormal, item.PublicationId)
	require(t, time.Now().UnixMilli() >= due, "early scheduled delivery")
	_, e = receiver.ExtendLease(ctx, p.Receipt, p.Delivery.Deadline+10000)
	check(t, e)
	ack, e := receiver.Ack(ctx, p.Receipt)
	check(t, e)
	require(t, ack.Disposition == w.StateAcknowledged, "ack")
	_, e = pub.GetEvent(ctx, w.ByPublicationID(item.PublicationId))
	check(t, e)
	_, e = pub.ListDeliveryHistory(ctx, &w.ListDeliveryHistoryRequest{PublicationId: item.PublicationId, Subscription: "pull", PageSize: 8})
	check(t, e)
	_, e = receiver.GetProgress(ctx, "pull", w.LaneNormal, 0)
	check(t, e)
	t.Log(run, "scheduled delivery, lookup, lease, ACK, event and history passed")
	for _, action := range []string{"redrive", "discard"} {
		it, err := pub.Publish(ctx, &w.Message{Topic: "jobs", Id: action + "-" + run, Data: []byte("DLQ")})
		check(t, err)
		var ref string
		for attempt := 1; attempt <= 5; attempt++ {
			d := pull(t, receiver, w.LaneNormal, it.PublicationId)
			nack, e := receiver.Nack(ctx, d.Receipt, w.ReasonInvalidData)
			check(t, e)
			ref = nack.DeadLetterId
		}
		require(t, ref != "", "missing dead letter")
		l, e := admin.ListDeadLetters(ctx, &w.ListDeadLettersRequest{Subscription: "pull", PageSize: 1})
		check(t, e)
		require(t, len(l.DeadLetters) == 1, "missing DLQ entry")
		dl, e := admin.GetDeadLetter(ctx, &w.GetDeadLetterRequest{DeadLetterId: ref, IncludePayload: true})
		check(t, e)
		if action == "redrive" {
			_, e = admin.Redrive(ctx, &w.RedriveRequest{DeadLetterId: ref, ExpectedRevision: dl.DeadLetter.Revision, OperationId: "retry-" + run, ReasonCode: w.ReasonRemediated})
			check(t, e)
			redelivered := pull(t, receiver, w.LaneRedrive, it.PublicationId)
			_, e = receiver.Ack(ctx, redelivered.Receipt)
			check(t, e)
		} else {
			_, e = admin.Discard(ctx, &w.DiscardRequest{DeadLetterId: ref, ExpectedRevision: dl.DeadLetter.Revision, OperationId: "drop-" + run, ReasonCode: w.ReasonObsolete})
			check(t, e)
		}
		t.Log(run, "DLQ", action, "passed after 5 Nacks")
	}
}
func receive(t *testing.T, stream *f.ChangeStream) f.Delivery {
	t.Helper()
	for {
		d, e := stream.Receive()
		check(t, e)
		if len(d.Changes) > 0 {
			return d
		}
	}
}
func records(t *testing.T, h target, run string) {
	ctx := t.Context()
	u := h.url["flashlight"]
	fl := db(t, "flashlight", u)
	key := f.Key{Collection: "tickets", ID: f.ID(run)}
	sub := f.Subscription{Consumer: "subscriber"}
	_, e := fl.Put(ctx, key, `{"status":"`+run+`"}`, f.Exists(false))
	check(t, e)
	stream, e := fl.WatchChanges(ctx, sub)
	check(t, e)
	defer stream.Close()
	d := receive(t, stream)
	require(t, d.Changes[0].Key == key, "wrong event")
	puller := message(t, "pull", h.url["whistle"])
	pc, stop := context.WithCancel(ctx)
	defer stop()
	done := make(chan error, 1)
	go func() { _, e := puller.Pull(pc, "pull", w.LaneNormal, 0, "pending"); done <- e }()
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(scrape(t, h, "whistle", "whistle-metrics", true), `whistle_rpc_admission_in_flight{pool="pull"} 1`) {
		if time.Now().After(deadline) {
			t.Fatal("no pending Pull")
		}
		time.Sleep(15 * time.Millisecond)
	}
	competitor := fconn.NewDocumentServiceClient(client(t, "flashlight"), u)
	extra, e := competitor.WatchChanges(ctx, connect.NewRequest(&fwire.WatchChangesRequest{Namespace: "flint", Consumer: "overflow"}))
	if e == nil {
		defer extra.Close()
		if extra.Receive() {
			t.Fatal("watch overflow admitted")
		}
		e = extra.Err()
	}
	if connect.CodeOf(e) != connect.CodeResourceExhausted {
		t.Fatalf("extra watch: %v", e)
	}
	sl := search(t, "searchlight", h.url["searchlight"])
	info, e := sl.DescribeIndex(ctx, "flint", "articles")
	check(t, e)
	_, e = sl.Write(ctx, &s.WriteRequest{Namespace: "flint", Index: "articles", Epoch: info.Epoch, Changes: []*s.Change{s.Put(run, 1, &s.Field{Name: "body", Text: "carabiner " + run})}})
	check(t, e)
	g, e := sl.Get(ctx, &s.GetRequest{Namespace: "flint", Index: "articles", Epoch: info.Epoch, Id: run})
	check(t, e)
	require(t, g.Document.Id == run, "search Get")
	_, e = sl.Analyze(ctx, &s.AnalyzeRequest{Namespace: "flint", Index: "articles", Epoch: info.Epoch, Text: run})
	check(t, e)
	res, e := sl.Search(ctx, &s.SearchRequest{Namespace: "flint", Index: "articles", Epoch: info.Epoch, Text: run, Mode: s.All})
	check(t, e)
	require(t, len(res.Hits) == 1 && res.Hits[0].Id == run, "search result mismatch")
	noGroup := db(t, "flashlight-reader", u)
	_, e = noGroup.Get(ctx, key)
	check(t, e)
	_, e = noGroup.AckChanges(ctx, sub, d.AckToken)
	require(t, connect.CodeOf(e) == connect.CodePermissionDenied, "valid ACK token accepted without Group")
	n, e := fl.AckChanges(ctx, sub, d.AckToken)
	check(t, e)
	require(t, n == d.NextOffset+1, "ACK while saturated")
	select {
	case e := <-done:
		t.Fatalf("Pull ended before ACK: %v", e)
	default:
	}
	stop()
	<-done
	doc, e := fl.Get(ctx, key)
	check(t, e)
	require(t, doc.Fields["status"].GetStringValue() == run, "document Get")
	batch, e := fl.BatchGet(ctx, []f.Key{key})
	check(t, e)
	require(t, len(batch) == 1 && batch[0].Document != nil, "batch")
	l, e := fl.List(ctx, "tickets", 5, "")
	check(t, e)
	require(t, len(l.Documents) > 0, "list")
	tuple := []*f.Scalar{{Value: &f.Scalar_StringValue{StringValue: run}}}
	for end := time.Now().Add(12 * time.Second); ; {
		count, e := fl.Count(ctx, "tickets", "by_status", tuple)
		if e == nil && count == 1 {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("projected count=%d: %v", count, e)
		}
		time.Sleep(40 * time.Millisecond)
	}
	page, e := fl.Query(ctx, f.Query{Collection: "tickets", Index: "by_status", EqualPrefix: tuple, AllowEventual: true})
	check(t, e)
	require(t, len(page.Documents) == 1, "projected query")
	t.Log(run, "independent pools: extra watch rejected, Search and AckChanges succeeded during active Pull and watch")
}
func scrape(t *testing.T, h target, p, who string, allow bool) string {
	t.Helper()
	path := "/metrics"
	if h.shared {
		path = "/" + p + path
	}
	res, e := client(t, who).Get(h.url[p] + path)
	if !allow && e != nil && !h.shared {
		return ""
	}
	check(t, e)
	defer res.Body.Close()
	if !allow {
		require(t, res.StatusCode == 401 || res.StatusCode == 403, "non-granted metrics status "+res.Status)
		return ""
	}
	require(t, res.StatusCode == 200, "scrape "+res.Status)
	data, e := io.ReadAll(res.Body)
	check(t, e)
	return string(data)
}
func inventory(t *testing.T, h target) {
	n := 0
	for i, d := range []protoreflect.FileDescriptor{wwire.File_whistle_v1_whistle_proto, swire.File_searchlight_v1_searchlight_proto, fwire.File_flashlight_v1_document_proto} {
		methods := d.Services().Get(0).Methods()
		p := products[i]
		text := scrape(t, h, p, p+"-metrics", true)
		for j := 0; j < methods.Len(); j++ {
			name := string(methods.Get(j).Name())
			if methods.Get(j).IsStreamingServer() {
				// records received and acknowledged a change and then explicitly closed
				// the stream. Count one completion, including a canceled backend watch.
				total := 0
				for _, l := range strings.Split(selected(text, p+"_rpc_requests_total"), "\n") {
					if !strings.Contains(l, `method="`+name+`"`) {
						continue
					}
					fields := strings.Fields(l)
					val, e := strconv.Atoi(fields[1])
					check(t, e)
					total += val
					if val != 0 {
						t.Log("closed stream", l)
					}
				}
				require(t, total == 1 && strings.Contains(text, p+`_rpc_requests_total{code="unavailable",method="WatchChanges"} 1`+"\n"), "expected one interrupted stream")
				n++
				continue
			}
			want := p + `_rpc_requests_total{code="ok",method="` + name + `"} `
			_, rest, ok := strings.Cut(text, want)
			val, _, _ := strings.Cut(rest, "\n")
			count, parse := strconv.ParseFloat(val, 64)
			if !ok || parse != nil || count < 1 {
				t.Fatalf("missing %s in %s", want, selected(text, p+"_rpc_requests_total"))
			}
			n++
		}
		for _, o := range products {
			if o != p {
				require(t, !strings.Contains(text, o+"_rpc_"), "mixed metric families")
				scrape(t, h, p, o+"-metrics", false)
			}
		}
		scrape(t, h, p, p, false)
		scrape(t, h, p, "wrong-"+p+"-metrics", false)
		scrape(t, h, p, p+"-duplicate", false)
		t.Log(p, methods.Len(), "RPCs matched generated descriptors and counters")
	}
	require(t, n == 29, "unexpected RPC count")
}
func selected(text, prefix string) string {
	var lines []string
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, prefix) {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n")
}
func deny(t *testing.T, h target) {
	ctx := t.Context()
	for _, mode := range []string{"wrong-", "-none", "-duplicate", "-metrics", "role"} {
		denied := func(method string, e error) {
			t.Helper()
			require(t, e != nil, "unauthorized "+method+" "+mode)
			if mode == "wrong-" && !h.shared {
				return
			} // standalone can reject the sibling CA at handshake
			want := connect.CodeUnauthenticated
			if mode == "role" || mode == "-metrics" {
				want = connect.CodePermissionDenied
			}
			if connect.CodeOf(e) != want {
				t.Fatalf("%s %s got %v, want %s", mode, method, e, want)
			}
		}
		role := func(p string) string {
			if mode == "wrong-" {
				return mode + p
			}
			if mode == "role" {
				if p == "whistle" {
					return "pull"
				}
				return p + "-reader"
			}
			return p + mode
		}
		_, err := message(t, role("whistle"), h.url["whistle"]).Publish(ctx, &w.Message{Topic: "jobs", Id: "unauthorized", Data: []byte("no")})
		denied("Publish", err)
		wri := search(t, role("searchlight"), h.url["searchlight"])
		r := search(t, "searchlight", h.url["searchlight"])
		ep, e := r.DescribeIndex(ctx, "flint", "articles")
		check(t, e)
		_, err = wri.Write(ctx, &s.WriteRequest{Namespace: "flint", Index: "articles", Epoch: ep.Epoch, Changes: []*s.Change{s.Put("denied", 1, &s.Field{Name: "body", Text: "denied"})}})
		denied("Write", err)
		fl := db(t, role("flashlight"), h.url["flashlight"])
		if mode != "role" {
			_, err = fl.Put(ctx, f.Key{Collection: "tickets", ID: "denied"}, `{"status":"denied"}`, nil)
			denied("Apply", err)
		} else {
			_, err = fl.AckChanges(ctx, f.Subscription{Consumer: "other"}, []byte("denied"))
			denied("AckChanges", err)
		}
	}
	_, e := db(t, "flashlight", h.url["flashlight"]).Get(ctx, f.Key{Collection: "tickets", ID: "denied"})
	require(t, connect.CodeOf(e) == connect.CodeNotFound, "unexpected document after rejection")
	_, e = message(t, "whistle", h.url["whistle"]).LookupPublish(ctx, "jobs", "unauthorized")
	require(t, connect.CodeOf(e) == connect.CodeNotFound, "unexpected publication after rejection")
	r := search(t, "searchlight", h.url["searchlight"])
	ep, e := r.DescribeIndex(ctx, "flint", "articles")
	check(t, e)
	_, e = r.Get(ctx, &s.GetRequest{Namespace: "flint", Index: "articles", Epoch: ep.Epoch, Id: "denied"})
	require(t, connect.CodeOf(e) == connect.CodeNotFound, "unexpected article after rejection")
	req, e := http.NewRequestWithContext(ctx, "POST", h.url["flashlight"]+"/flashlight.v1.DocumentService/Unknown", nil)
	check(t, e)
	req.Header.Set("Content-Type", "application/proto")
	c := client(t, "flashlight")
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, e := c.Do(req)
	check(t, e)
	res.Body.Close()
	require(t, res.StatusCode == 404, "unknown RPC returned "+res.Status)
	t.Log("denied wrong product CA, missing and repeated URI SAN, metrics-only and insufficient grants")
}
func restart(t *testing.T, h target, start func(*testing.T) target, run string) {
	key := f.Key{Collection: "tickets", ID: f.ID(run + "-unacked")}
	ctx := t.Context()
	sub := f.Subscription{Consumer: "subscriber"}
	first := db(t, "flashlight", h.url["flashlight"])
	_, e := first.Put(ctx, key, `{"status":"pending"}`, nil)
	check(t, e)
	st, e := first.WatchChanges(ctx, sub)
	check(t, e)
	d := receive(t, st)
	var blocked chan error
	if h.shared {
		p := message(t, "pull", h.url["whistle"])
		blocked = make(chan error, 1)
		go func() { _, e := p.Pull(ctx, "pull", w.LaneNormal, 0, "pending"); blocked <- e }()
		for end := time.Now().Add(4 * time.Second); !strings.Contains(scrape(t, h, "whistle", "whistle-metrics", true), `whistle_rpc_admission_in_flight{pool="pull"} 1`); {
			if time.Now().After(end) {
				t.Fatal("Pull not active at shutdown")
			}
			time.Sleep(15 * time.Millisecond)
		}
	}
	if h.shared {
		peer := replica(t, 18021, "serve")
		start = func(t *testing.T) target { return peer }
		checkHandoff(t, h, peer)
	} else {
		h.stop()
	}
	if blocked != nil {
		select {
		case <-blocked:
		case <-time.After(3 * time.Second):
			t.Fatal("Pull did not exit during drain")
		}
	}
	st.Close()
	second := start(t)
	defer second.stop()
	if h.shared {
		node(t, second.url["whistle"], "read")
	}
	fl := db(t, "flashlight", second.url["flashlight"])
	st, e = fl.WatchChanges(ctx, sub)
	check(t, e)
	defer st.Close()
	again := receive(t, st)
	require(t, bytes.Equal(d.Changes[0].EventID, again.Changes[0].EventID), "lost event after restart")
	_, e = fl.AckChanges(ctx, sub, again.AckToken)
	check(t, e)
	_, e = message(t, "whistle", second.url["whistle"]).LookupPublish(ctx, "jobs", "job-"+run)
	check(t, e)
	sclient := search(t, "searchlight", second.url["searchlight"])
	idx, e := sclient.DescribeIndex(ctx, "flint", "articles")
	check(t, e)
	_, e = sclient.Get(ctx, &s.GetRequest{Namespace: "flint", Index: "articles", Epoch: idx.Epoch, Id: run})
	check(t, e)
	t.Log(run, "restart retained data, redelivered and acknowledged original event")
}
func TestCombined(t *testing.T) {
	mode := os.Getenv("RUN_MODE")
	if mode == "" {
		t.Skip("run integration/run.sh")
	}
	prepare(t)
	if mode != "standalone" {
		if !t.Run("budget", rejectUnderbudget) || !t.Run("namespaces", namespaces) {
			t.FailNow()
		}
	}
	if !t.Run("searchlight-host", searchlightHost) ||
		!t.Run("roles-rejected", rejectedRoles) || !t.Run("roles-accepted", acceptedRoles) ||
		!t.Run("events-policy", eventsRequirePolicy) || !t.Run("serve-no-work", serveRunsNoWork) {
		t.FailNow()
	}
	var offset uint64
	for _, v := range []struct {
		name  string
		start func(*testing.T) target
	}{{"standalone", standalone}, {"shared", shared}} {
		if mode != v.name && mode != "both" {
			continue
		}
		if !t.Run(v.name, func(t *testing.T) {
			owner := "maintenance-all"
			if v.name == "standalone" {
				independent(t)
				owner = "maintenance-worker"
			}
			h := v.start(t)
			deny(t, h)
			records(t, h, v.name)
			offset++
			maintenance(t, offset, owner)
			messaging(t, h.url["whistle"], v.name)
			inventory(t, h)
			if h.shared {
				checkDocumentTTL(t, h)
				checkPushContinue(t, h)
				node(t, h.url["whistle"], "write")
				offset++
				maintenance(t, offset, owner)
			}
			restart(t, h, v.start, v.name)
		}) {
			t.FailNow()
		}
	}

	if mode == "both" {
		t.Run("switch-back", func(t *testing.T) {
			h := standalone(t)
			defer h.stop()
			_, e := message(t, "whistle", h.url["whistle"]).LookupPublish(t.Context(), "jobs", "job-shared")
			check(t, e)
			sl := search(t, "searchlight", h.url["searchlight"])
			info, e := sl.DescribeIndex(t.Context(), "flint", "articles")
			check(t, e)
			_, e = sl.Get(t.Context(), &s.GetRequest{Namespace: "flint", Index: "articles", Epoch: info.Epoch, Id: "shared"})
			check(t, e)
			doc, e := db(t, "flashlight", h.url["flashlight"]).Get(t.Context(), f.Key{Collection: "tickets", ID: "shared"})
			check(t, e)
			require(t, doc.Fields["status"].GetStringValue() == "shared", "switch-back document")
			t.Log("all three standalone servers read the shared host's writes")
		})
	}
	if mode != "standalone" {
		t.Run("flashlight-workers", flashlightWorkers)
	}
}
