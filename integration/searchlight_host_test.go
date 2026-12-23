package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	hitch "github.com/anaregdesign/hitch/sdk"
	s "github.com/anaregdesign/searchlight/sdks/go"
	sd "github.com/anaregdesign/searchlight/sdks/go/direct"
)

func searchlightDefinitions(first, count int, name string, events bool) []sd.Index {
	defs := make([]sd.Index, 0, count)
	for i := first; i < first+count; i++ {
		defs = append(defs, sd.Index{
			Namespace: fmt.Sprintf("n%d", i), Name: name, Partitions: 1,
			Fields: []string{"body"}, Readers: []string{"spiffe://searchlight.test/app"},
			Writers: []string{"spiffe://searchlight.test/app"}, MaintenanceEvents: events,
		})
	}
	return defs
}

func searchlightSettings(t *testing.T, defs []sd.Index) map[string]string {
	t.Helper()
	b, err := json.Marshal(defs)
	check(t, err)
	m := settings()
	m["SEARCHLIGHT_INDEXES"] = string(b)
	return m
}

func initializeSearchlight(t *testing.T, defs []sd.Index) {
	t.Helper()
	cli := store(t, "searchlight")
	defer cli.Close()
	check(t, sd.Initialize(t.Context(), cli, defs))
}

func seedSearchlight(t *testing.T, h target, defs []sd.Index, prefix string) {
	t.Helper()
	c := search(t, "searchlight", h.url["searchlight"])
	for _, def := range defs {
		info, err := c.DescribeIndex(t.Context(), def.Namespace, def.Name)
		check(t, err)
		for i := range 8 {
			_, err = c.Write(t.Context(), &s.WriteRequest{
				Namespace: def.Namespace, Index: def.Name, Epoch: info.Epoch,
				Changes: []*s.Change{s.Put(fmt.Sprintf("%s%d", prefix, i), 1, &s.Field{Name: "body", Text: "sample"})},
			})
			check(t, err)
		}
	}
}

// Search reads the current head; the serving runtime's public gauge is a
// snapshot of its most recent head read, not a maintenance-pass counter.
func searchlightRuns(t *testing.T, h target, def sd.Index) int {
	t.Helper()
	c := search(t, "searchlight", h.url["searchlight"])
	info, err := c.DescribeIndex(t.Context(), def.Namespace, def.Name)
	check(t, err)
	_, err = c.Search(t.Context(), &s.SearchRequest{Namespace: def.Namespace, Index: def.Name, Epoch: info.Epoch, Text: "sample", Mode: s.All})
	check(t, err)
	prefix := fmt.Sprintf("searchlight_runs{index=%q} ", def.Namespace+"."+def.Name)
	for _, line := range strings.Split(scrape(t, h, "searchlight", "searchlight-metrics", true), "\n") {
		if value, ok := strings.CutPrefix(line, prefix); ok {
			n, err := strconv.Atoi(value)
			check(t, err)
			return n
		}
	}
	t.Fatalf("missing runs gauge for %s.%s", def.Namespace, def.Name)
	return 0
}

func startSearchlightWorker(t *testing.T, defs []sd.Index, consumer string, port int) func() {
	t.Helper()
	m := searchlightSettings(t, defs)
	m["CARABINER_MODE"], m["CARABINER_PRODUCTS"], m["CARABINER_WORKERS"] = "worker", "searchlight", "searchlight"
	m["CARABINER_POOL_WORKERS"] = "1"
	m["SEARCHLIGHT_MAINTENANCE_CONSUMER"] = consumer
	return startWorker(t, m, port)
}

func startSearchlightServer(t *testing.T, defs []sd.Index, all bool) target {
	t.Helper()
	m := searchlightSettings(t, defs)
	m["CARABINER_MODE"], m["CARABINER_PRODUCTS"] = "serve", "searchlight"
	if all {
		m["CARABINER_MODE"], m["CARABINER_PRODUCTS"], m["CARABINER_WORKERS"] = "all", "whistle,searchlight", "whistle"
	}
	return startWith(t, m, "127.0.0.1:18100")
}

func searchlightHost(t *testing.T) {
	t.Run("roles", func(t *testing.T) {
		defs := searchlightDefinitions(30, 1, "roles", false)
		initializeSearchlight(t, defs)
		h := startSearchlightServer(t, defs, false)
		seedSearchlight(t, h, defs, "doc")
		if n := searchlightRuns(t, h, defs[0]); n != 8 {
			t.Fatalf("initial runs=%d, want 8", n)
		}
		time.Sleep(2200 * time.Millisecond)
		if n := searchlightRuns(t, h, defs[0]); n != 8 {
			t.Fatalf("serve-only compacted to %d runs", n)
		}
		m := settings()
		m["CARABINER_MODE"], m["CARABINER_PRODUCTS"], m["CARABINER_WORKERS"] = "worker", "whistle", "whistle"
		stop := startWorker(t, m, 19110)
		time.Sleep(2200 * time.Millisecond)
		if n := searchlightRuns(t, h, defs[0]); n != 8 {
			t.Fatalf("disabled Searchlight process compacted to %d runs", n)
		}
		stop()
		h.stop()
		h = startSearchlightServer(t, defs, true)
		time.Sleep(2200 * time.Millisecond)
		if n := searchlightRuns(t, h, defs[0]); n != 8 {
			t.Fatalf("unselected Searchlight work compacted to %d runs", n)
		}
		h.stop()
		h = startSearchlightServer(t, defs, false)
		defer h.stop()
		stop = startSearchlightWorker(t, defs, "role-positive", 19110)
		awaitCompaction(t, h, defs)
		stop()
		seedSearchlight(t, h, defs, "afterjoin")
		afterJoin := searchlightRuns(t, h, defs[0])
		if afterJoin < 8 {
			t.Fatalf("after-join fixture has only %d runs", afterJoin)
		}
		time.Sleep(2200 * time.Millisecond)
		if n := searchlightRuns(t, h, defs[0]); n != afterJoin {
			t.Fatalf("after join compacted from %d to %d runs", afterJoin, n)
		}
		t.Log("serve, disabled product and unselected worker preserved eight runs; selected worker compacted them; no compaction observed after join")
	})
	for _, row := range []struct {
		name              string
		first, namespaces int
		processes         int
		events            bool
	}{
		{"polling-1ns-1process", 0, 1, 1, false},
		{"polling-10ns-1process", 0, 10, 1, false},
		{"polling-1ns-2process", 0, 1, 2, false},
		{"polling-10ns-2process", 0, 10, 2, false},
		{"events-1ns-1process", 10, 1, 1, true},
		{"events-10ns-1process", 10, 10, 1, true},
		{"events-1ns-2process", 20, 1, 2, true},
		{"events-10ns-2process", 20, 10, 2, true},
	} {
		t.Run(row.name, func(t *testing.T) {
			name := fmt.Sprintf("p%d", row.processes)
			if row.namespaces == 1 {
				name += "one"
			} else {
				name += "ten"
			}
			defs := searchlightDefinitions(row.first, row.namespaces, name, row.events)
			initializeSearchlight(t, defs)
			h := startSearchlightServer(t, defs, false)
			defer h.stop()
			seedSearchlight(t, h, defs, "doc")
			for _, def := range defs {
				if n := searchlightRuns(t, h, def); n != 8 {
					t.Fatalf("%s initial runs=%d, want 8", def.Namespace, n)
				}
			}
			var consumers []string
			for i := range row.processes {
				consumer := fmt.Sprintf("matrix-%s-%d", row.name, i)
				consumers = append(consumers, consumer)
				stop := startSearchlightWorker(t, defs, consumer, 19110+i)
				defer stop()
			}
			start := time.Now()
			awaitCompaction(t, h, defs)
			t.Logf("events=%v namespaces=%d worker_processes=%d all compacted from 8 to fewer than 8 runs in %s wall time; no pass or request counts inferred", row.events, row.namespaces, row.processes, time.Since(start))
			if row.events {
				checkSearchlightACK(t, h, defs, consumers)
			}
		})
	}
}

// Inspect calls below are test-observer assignment traffic, not maintenance
// reads. Each additional Write must reach the native Group offset.
func checkSearchlightACK(t *testing.T, h target, defs []sd.Index, consumers []string) {
	t.Helper()
	hc := store(t, "searchlight")
	defer hc.Close()
	writer := search(t, "searchlight", h.url["searchlight"])
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	for _, def := range defs {
		space, err := hc.Keyspace("searchlight." + def.Namespace)
		check(t, err)
		sub := hitch.Subscription{TopicID: "searchlight-maintenance", Group: "searchlight-maintain"}
		settled := func(want uint64) uint64 {
			t.Helper()
			for {
				state, err := space.Inspect(ctx, sub)
				check(t, err)
				owner := slices.Contains(consumers, state.Owner)
				if owner && state.EndOffset >= want && state.NextOffset == state.EndOffset {
					return state.EndOffset
				}
				select {
				case <-ctx.Done():
					t.Fatalf("%s: ACK not settled: owner=%q next=%d end=%d: %v", def.Namespace, state.Owner, state.NextOffset, state.EndOffset, ctx.Err())
				case <-time.After(100 * time.Millisecond):
				}
			}
		}
		before := settled(8)
		info, err := writer.DescribeIndex(ctx, def.Namespace, def.Name)
		check(t, err)
		_, err = writer.Write(ctx, &s.WriteRequest{Namespace: def.Namespace, Index: def.Name, Epoch: info.Epoch,
			Changes: []*s.Change{s.Put("after-start", 1, &s.Field{Name: "body", Text: "later"})}})
		check(t, err)
		after := settled(before + 1)
		if after != before+1 {
			t.Fatalf("%s: notification offsets %d -> %d", def.Namespace, before, after)
		}
	}
	t.Logf("subsequent Write reached native ACK in %d Namespaces; Inspect and probes are observer traffic", len(defs))
}

func awaitCompaction(t *testing.T, h target, defs []sd.Index) {
	t.Helper()
	pending := append([]sd.Index(nil), defs...)
	deadline := time.Now().Add(40 * time.Second)
	for len(pending) > 0 {
		next := pending[:0]
		for _, def := range pending {
			if searchlightRuns(t, h, def) >= 8 {
				next = append(next, def)
			}
		}
		pending = next
		if len(pending) == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("no compaction for %v", pending)
		}
		time.Sleep(200 * time.Millisecond)
	}
}
