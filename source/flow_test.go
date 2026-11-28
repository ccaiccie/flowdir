package main

import (
	"net/netip"
	"strings"
	"testing"
	"time"

	"flowdir/internal/core"
	"flowdir/internal/flow"
)

var (
	tExp   = netip.MustParseAddr("192.0.2.1")
	tNow   = time.Unix(1_800_000_000, 0)
	tHostA = netip.MustParseAddr("10.0.0.5")
	tHostB = netip.MustParseAddr("203.0.113.9")
)

// ── store and query ──────────────────────────────────────────────────────────────────────────────────────────────

func testStore(dir string) *flow.FlowStore {
	s := flow.NewFlowStore(dir, core.FlowConfig{})
	s.Now = func() time.Time { return tNow }
	return s
}

func rec(src, dst string, sp, dp uint16, proto uint8, bytes_ uint64, at time.Time) flow.FlowRec {
	return flow.FlowRec{Exporter: tExp, Src: netip.MustParseAddr(src), Dst: netip.MustParseAddr(dst), SrcPort: sp, DstPort: dp, Proto: proto, Bytes: bytes_, Packets: bytes_ / 100, InIf: 1, OutIf: 2, Time: at}
}

// ── through the MCP endpoint ────────────────────────────────────────────────────────────────────────────────────

func newTestFlowSvc() *flow.FlowService {
	s := &flow.FlowService{Store: testStore(""), Tmpls: flow.NewFlowTemplates(), ExpNets: []flow.FlowExpNet{{P: netip.PrefixFrom(tExp, tExp.BitLen()), Name: "core-sw1"}}, Dns: flow.NewFlowDNS()}
	s.Store.Now = time.Now
	return s
}

func TestMCPFlowTools(t *testing.T) {
	old := flow.FlowSvc
	defer func() { flow.FlowSvc = old }()
	flow.FlowSvc = newTestFlowSvc()
	at := time.Now().Add(-3 * time.Minute)
	for p := uint16(40000); p < 40010; p++ {
		flow.FlowSvc.Store.Add(rec("10.0.0.5", "203.0.113.9", p, 443, 6, 1_000_000, at))
	}
	flow.FlowSvc.Store.Add(rec("10.0.0.6", "198.51.100.1", 40000, 53, 17, 2000, at))
	_, post := mcpEnv(t, "127.0.0.0/8 ro")

	_, m := post(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	have := strings.Join(toolNames(t, m), ",")
	for _, n := range []string{"flow_top", "flow_timeseries", "flow_exporters", "flow_status"} {
		if !strings.Contains(have, n) {
			t.Errorf("%s is not offered: %s", n, have)
		}
	}
	_, m = post(mcpCall("flow_top", `{"by":"service","range":"1h"}`))
	txt, isErr := toolResult(t, m)
	if isErr || !strings.Contains(txt, `"port":"443"`) || !strings.Contains(txt, `"proto":"tcp"`) || !strings.Contains(txt, `"port":"https"`) {
		t.Fatalf("flow_top by service: %v %s", isErr, txt)
	}
	// filters, with a name for the exporter
	_, m = post(mcpCall("flow_top", `{"by":"conversation","exporter":"core-sw1","port":"dns","range":"1h"}`))
	txt, isErr = toolResult(t, m)
	if isErr || !strings.Contains(txt, `"flows":1`) || strings.Contains(txt, "203.0.113.9") {
		t.Errorf("filtered flow_top: %v %s", isErr, txt)
	}
	// a bad argument is an answer the caller can act on, not a crash
	_, m = post(mcpCall("flow_top", `{"by":"nonsense"}`))
	if txt, isErr = toolResult(t, m); !isErr || !strings.Contains(txt, "by:") {
		t.Errorf("bad by: %v %s", isErr, txt)
	}
	_, m = post(mcpCall("flow_top", `{"exporter":"no-such-device"}`))
	if txt, isErr = toolResult(t, m); !isErr || !strings.Contains(txt, "not the name of an exporter") {
		t.Errorf("unknown exporter: %v %s", isErr, txt)
	}
	_, m = post(mcpCall("flow_timeseries", `{"by":"host","range":"1h","step":"5m"}`))
	if txt, isErr = toolResult(t, m); isErr || !strings.Contains(txt, `"series"`) || !strings.Contains(txt, `"points"`) {
		t.Errorf("flow_timeseries: %v %s", isErr, txt)
	}
	_, m = post(mcpCall("flow_status", `{}`))
	if txt, isErr = toolResult(t, m); isErr || !strings.Contains(txt, `"nodes"`) {
		t.Errorf("flow_status: %v %s", isErr, txt)
	}
}
