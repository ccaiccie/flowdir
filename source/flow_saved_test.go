package main

import (
	"testing"

	"flowdir/internal/flow"
)

// The Flow page's saved searches: saved under a name, listed for every user, a filter the reports refuse is refused, renamed,
// deleted; without the CSRF token, refused.
func TestFlowSavedSearchesWeb(t *testing.T) {
	old := flow.FlowSvc
	defer func() { flow.FlowSvc = old }()
	flow.FlowSvc = newTestFlowSvc()
	e := newWebEnv(t)
	e.login("alice", "pw")
	put := func(body any) resp { return e.do("PUT", "/api/flow/saved", body, withAuth(e, true)) }
	if r := put(map[string]any{"save": map[string]any{"name": "dns", "filter": "port=53 AND !host=10.0.0.1", "range": "1d", "by": "host", "metric": "packets"}}); r.code != 200 {
		t.Fatalf("save: %d %s", r.code, r.raw)
	}
	if r := put(map[string]any{"save": map[string]any{"name": "web", "filter": "port=443"}}); r.code != 200 {
		t.Fatalf("save 2: %d %s", r.code, r.raw)
	}
	for _, bad := range []map[string]any{
		{"name": "bad filter", "filter": "port=99999"},
		{"name": "bad term", "filter": "colour=red"},
		{"name": "bad range", "range": "2w"},
		{"name": "bad by", "by": "colour"},
		{"name": "bad metric", "metric": "bits"},
		{"name": ""},
	} {
		if r := put(map[string]any{"save": bad}); r.code != 422 {
			t.Fatalf("%v: %d %s", bad, r.code, r.raw)
		}
	}
	if r := put(map[string]any{}); r.code != 400 {
		t.Fatalf("nothing to do: %d", r.code)
	}
	dc, _, _ := e.mg.LiveConfig()
	if dc.Settings.Flow == nil || len(dc.Settings.Flow.Saved) != 2 || dc.Settings.Flow.Saved[0].Who != "alice" || dc.Settings.Flow.Saved[0].At == 0 || dc.Settings.Flow.Saved[0].By != "host" {
		t.Fatalf("in the configuration: %+v", dc.Settings.Flow)
	}
	// a rename keeps one entry; renaming onto a name that is taken is refused
	if r := put(map[string]any{"save": map[string]any{"name": "HTTPS", "filter": "port=443"}, "rename": "web"}); r.code != 200 || len(r.body["saved"].([]any)) != 2 {
		t.Fatalf("rename: %d %s", r.code, r.raw)
	}
	if r := put(map[string]any{"save": map[string]any{"name": "dns", "filter": "port=443"}, "rename": "https"}); r.code != 422 {
		t.Fatalf("rename onto a taken name: %d %s", r.code, r.raw)
	}
	r := e.do("GET", "/api/flow/saved", nil, withAuth(e, false))
	if r.code != 200 || len(r.body["saved"].([]any)) != 2 {
		t.Fatalf("list: %d %s", r.code, r.raw)
	}
	if r := put(map[string]any{"delete": "DNS"}); r.code != 200 || len(r.body["saved"].([]any)) != 1 {
		t.Fatalf("delete: %d %s", r.code, r.raw)
	}
	if r := put(map[string]any{"delete": "dns"}); r.code != 422 {
		t.Fatalf("delete again: %d %s", r.code, r.raw)
	}
	if r := e.do("PUT", "/api/flow/saved", map[string]any{"delete": "HTTPS"}, withAuth(e, false)); r.code != 403 {
		t.Fatalf("without CSRF: %d", r.code)
	}
	if r := put(map[string]any{"delete": "HTTPS"}); r.code != 200 || len(r.body["saved"].([]any)) != 0 {
		t.Fatalf("delete the last: %d %s", r.code, r.raw)
	}
}
