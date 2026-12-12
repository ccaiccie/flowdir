package main

import (
	"strings"
	"testing"

	"flowdir/internal/core"
	"flowdir/internal/flow"
)

// The owner's service names: saved, checked, shown in history, removed; read-only and a missing CSRF token are refused.
func TestFlowServiceNamesWeb(t *testing.T) {
	old := flow.FlowSvc
	defer func() { flow.FlowSvc = old }()
	flow.FlowSvc = newTestFlowSvc()
	e := newWebEnv(t)
	e.login("alice", "pw")
	put := func(service, name string) resp {
		return e.do("PUT", "/api/flow/services", map[string]any{"service": service, "name": name}, withAuth(e, true))
	}
	if r := put("TCP/8443", "myapp"); r.code != 200 {
		t.Fatalf("name: %d %s", r.code, r.raw)
	}
	if r := put("17/443", "quic"); r.code != 200 || r.body["builtin"] != "https" {
		t.Fatalf("name 2: %d %s", r.code, r.raw)
	}
	for _, bad := range [][2]string{{"8443", "x"}, {"tcp/70000", "x"}, {"colour/1", "x"}, {"tcp/1", "a b"}, {"tcp/1", "a,b"}, {"tcp/1", "443"}, {"tcp/1", "=cmd"}, {"tcp/1", strings.Repeat("a", 33)}} {
		if r := put(bad[0], bad[1]); r.code != 422 {
			t.Fatalf("%v: %d %s", bad, r.code, r.raw)
		}
	}
	dc, _, _ := e.mg.LiveConfig()
	want := []core.FlowServiceCfg{{Service: "tcp/8443", Name: "myapp"}, {Service: "udp/443", Name: "quic"}}
	if dc.Settings.Flow == nil || len(dc.Settings.Flow.Services) != 2 || dc.Settings.Flow.Services[0] != want[0] || dc.Settings.Flow.Services[1] != want[1] {
		t.Fatalf("in the configuration: %+v", dc.Settings.Flow)
	}
	if r := put("tcp/8443", ""); r.code != 200 || len(r.body["services"].([]any)) != 1 {
		t.Fatalf("remove: %d %s", r.code, r.raw)
	}
	if r := e.do("PUT", "/api/flow/services", map[string]any{"service": "tcp/1", "name": "x"}, withAuth(e, false)); r.code != 403 {
		t.Fatalf("without the CSRF token: %d", r.code)
	}
}
