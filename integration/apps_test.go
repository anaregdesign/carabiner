package integration

import (
	"encoding/json"
	"strings"
	"testing"

	s "github.com/anaregdesign/searchlight/sdks/go"
	sd "github.com/anaregdesign/searchlight/sdks/go/direct"
)

// Distinct Hitch principals and identical client-side index names. No application
// parameter is passed to Searchlight and no shared cursor key is required.
func applications(t *testing.T) {
	m := map[string]string{
		"CARABINER_APPLICATIONS": "shop,blog",
		"CARABINER_PRODUCTS":     "searchlight",
		"CARABINER_ENVIRONMENT":  "test",
		"CARABINER_MODE":         "serve",
	}
	apps := []string{"shop", "blog"}
	for _, app := range apps {
		prefix := "APP_" + strings.ToUpper(app) + "_"
		for k, v := range settings() {
			if strings.HasPrefix(k, "SEARCHLIGHT_") {
				m[prefix+k] = strings.ReplaceAll(v, "/test/searchlight-store", "/test/"+app+"-store")
			}
		}
		id := "spiffe://searchlight.test/" + app
		m[prefix+"CLIENT_URIS"] = `["` + id + `"]`
		m[prefix+"SEARCHLIGHT_CURSOR_KEY_FILE"] = "/test/" + app + ".key"
		var indexes []sd.Index
		for _, name := range []string{"articles", "comments"} {
			indexes = append(indexes, sd.Index{Name: name, Keyspace: "test." + app + ".searchlight." + name, Fields: []string{"body"}, Partitions: 1, Writers: []string{id}})
		}
		b, e := json.Marshal(indexes)
		check(t, e)
		m[prefix+"SEARCHLIGHT_INDEXES"] = string(b)
		cli := store(t, app)
		check(t, sd.Initialize(t.Context(), cli, indexes))
		cli.Close()
	}
	h := startWith(t, m, "127.0.0.1:18025")
	defer h.stop()
	ctx := t.Context()
	for _, app := range apps {
		c := search(t, app, h.url["searchlight"])
		for _, name := range []string{"articles", "comments"} {
			info, e := c.DescribeIndex(ctx, name)
			check(t, e)
			_, e = c.Write(ctx, &s.WriteRequest{Index: name, Epoch: info.Epoch, Changes: []*s.Change{s.Put("shared", 1, &s.Field{Name: "body", Text: app + name})}})
			check(t, e)
		}
	}
	for _, app := range apps {
		c := search(t, app, h.url["searchlight"])
		for _, name := range []string{"articles", "comments"} {
			info, e := c.DescribeIndex(ctx, name)
			check(t, e)
			res, e := c.Search(ctx, &s.SearchRequest{Index: name, Epoch: info.Epoch, Text: app + name, Mode: s.All})
			check(t, e)
			require(t, len(res.Hits) == 1 && res.Hits[0].Id == "shared", "wrong owner or index")
		}
	}
	_, e := search(t, "searchlight", h.url["searchlight"]).DescribeIndex(ctx, "articles")
	require(t, e != nil, "unmapped caller")
	t.Log("two applications with separate grants, two indexes per application and one repeated document ID")
}
