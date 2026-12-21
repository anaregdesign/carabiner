package integration

import (
	"encoding/json"
	"testing"

	s "github.com/anaregdesign/searchlight/sdks/go"
	sd "github.com/anaregdesign/searchlight/sdks/go/direct"
)

// Reuse one principal and one logical document ID across both dimensions.
func namespaces(t *testing.T) {
	m := settings()
	m["CARABINER_MODE"] = "serve"
	m["CARABINER_PRODUCTS"] = "searchlight"
	var indexes []sd.Index
	for _, ns := range []string{"shop", "blog"} {
		for _, name := range []string{"articles", "comments"} {
			indexes = append(indexes, sd.Index{Name: name, Namespace: ns, Fields: []string{"body"}, Partitions: 1, Writers: []string{"spiffe://searchlight.test/app"}})
		}
	}
	b, err := json.Marshal(indexes)
	check(t, err)
	m["SEARCHLIGHT_INDEXES"] = string(b)
	cli := store(t, "searchlight")
	check(t, sd.Initialize(t.Context(), cli, indexes))
	cli.Close()
	h := startWith(t, m, "127.0.0.1:18025")
	defer h.stop()
	ctx := t.Context()
	c := search(t, "searchlight", h.url["searchlight"])
	for _, idx := range indexes {
		meta, e := c.DescribeIndex(ctx, idx.Namespace, idx.Name)
		check(t, e)
		_, e = c.Write(ctx, &s.WriteRequest{Namespace: idx.Namespace, Index: idx.Name, Epoch: meta.Epoch, Changes: []*s.Change{s.Put("shared", 1, &s.Field{Name: "body", Text: idx.Namespace + idx.Name})}})
		check(t, e)
	}
	for _, idx := range indexes {
		meta, e := c.DescribeIndex(ctx, idx.Namespace, idx.Name)
		check(t, e)
		for _, target := range indexes {
			res, e := c.Search(ctx, &s.SearchRequest{Namespace: idx.Namespace, Index: idx.Name, Epoch: meta.Epoch, Text: target.Namespace + target.Name, Mode: s.All})
			check(t, e)
			if target.Name == idx.Name && target.Namespace == idx.Namespace {
				require(t, len(res.Hits) == 1 && res.Hits[0].Id == "shared", "missing hit")
			} else {
				require(t, len(res.Hits) == 0, "crossed index or Namespace")
			}
		}
	}
	for _, bad := range []string{"", "searchlight.shop", "unknown"} {
		_, e := c.DescribeIndex(ctx, bad, "articles")
		require(t, e != nil, "accepted invalid or missing Namespace")
	}
	t.Log("two Namespaces with two indexes each, four independent records, one caller")
}
