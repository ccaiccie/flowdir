package flow

import (
	"net/netip"
	"reflect"
	"testing"
	"time"

	"flowdir/internal/core"
)

// Two sites of one anycast service: each gateway lists the same anycast address.  An exporter is drawn under the gateway it was
// heard on, not under both (the bug: the Topology page matched by address alone).
func TestFlowGatewaysAnycastSharedBySites(t *testing.T) {
	old := flowIfacesFn
	defer func() { flowIfacesFn = old }()
	flowIfacesFn = func() (map[int]string, map[string][]netip.Prefix) {
		return map[int]string{1: "lo", 2: "eth0", 3: "eth1", 4: "flowdir155.1", 5: "eth9"},
			map[string][]netip.Prefix{
				"lo":   {netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("192.0.2.53/32")},
				"eth0": {netip.MustParsePrefix("10.1.0.0/24")},
				"eth1": {netip.MustParsePrefix("10.2.0.0/24")},
				"eth9": {netip.MustParsePrefix("10.9.0.0/24")},
			}
	}
	dc := &core.DaemonConfig{Groups: []core.GroupConfig{
		{GroupID: 154, Interface: "eth0", VIP4: "10.1.0.10/24", MoreVIP4: []string{"10.1.0.11"}, ExtraVIPs: []string{"192.0.2.53"}},
		{GroupID: 155, Interface: "eth1", VIP4: "10.2.0.10/24", ExtraVIPs: []string{"192.0.2.53"}},
		{GroupID: 156, Interface: "eth1", VIP4: "10.3.0.10/24", ExtraVIPs: []string{"192.0.2.99"}},
	}}
	any := netip.MustParseAddr("192.0.2.53")
	src1, src2, routed := netip.MustParseAddr("10.1.0.50"), netip.MustParseAddr("10.2.0.50"), netip.MustParseAddr("172.16.5.5")
	cases := []struct {
		name string
		self string
		mod  func(*core.DaemonConfig)
		src  netip.Addr
		d    FlowDest
		want []int
	}{
		{"own shared address", "n1", nil, src2, FlowDest{netip.MustParseAddr("10.1.0.10"), 3}, []int{154}},
		{"more_vip4", "n1", nil, src2, FlowDest{netip.MustParseAddr("10.1.0.11"), 0}, []int{154}},
		{"anycast, in on eth0", "n1", nil, routed, FlowDest{any, 2}, []int{154}},
		{"anycast, in on eth1", "n1", nil, routed, FlowDest{any, 3}, []int{155}},
		{"anycast, in on a vMAC interface", "n1", nil, routed, FlowDest{any, 4}, []int{155}},
		{"anycast, interface not given: the one whose subnet holds the exporter", "n1", nil, src1, FlowDest{any, 0}, []int{154}},
		{"anycast, interface not given, from the other subnet", "n1", nil, src2, FlowDest{any, 0}, []int{155}},
		{"anycast, only one gateway runs here", "n1", func(dc *core.DaemonConfig) { dc.Groups[0].ExcludedNodes = []string{"n1"} }, src1, FlowDest{any, 2}, []int{155}},
		{"anycast, one paused here", "n1", func(dc *core.DaemonConfig) { dc.Groups[1].Paused = true }, src2, FlowDest{any, 3}, []int{154}},
		{"anycast, in on an interface no gateway uses: the exporter's subnet", "n1", nil, src2, FlowDest{any, 5}, []int{155}},
		{"anycast, nothing tells them apart", "n1", nil, routed, FlowDest{any, 5}, []int{154, 155}},
		{"anycast of one gateway", "n1", nil, routed, FlowDest{netip.MustParseAddr("192.0.2.99"), 2}, []int{156}},
		{"no gateway's address", "n1", nil, src1, FlowDest{netip.MustParseAddr("10.1.0.5"), 2}, []int{}},
	}
	for _, c := range cases {
		d := *dc
		d.Groups = append([]core.GroupConfig(nil), dc.Groups...)
		if c.mod != nil {
			c.mod(&d)
		}
		got := newFlowGatewayMap(&d, c.self).of(c.src, c.d)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// The status of an exporter carries the gateways, never null, and each destination address once (two interfaces).
func TestFlowExportersCarryGateways(t *testing.T) {
	s := newTestFlowSvc()
	s.exporters = map[netip.Addr]*flowExporter{}
	now := time.Now()
	exp := netip.MustParseAddr("192.0.2.7")
	s.noteExporter(exp, FlowDest{netip.MustParseAddr("10.9.9.1"), 2}, []byte{0, 9, 0, 0}, 1, now)
	s.noteExporter(exp, FlowDest{netip.MustParseAddr("10.9.9.1"), 3}, []byte{0, 9, 0, 0}, 1, now)
	got := s.Exporters()
	if len(got) != 1 || got[0].Gateways == nil || len(got[0].Gateways) != 0 || !reflect.DeepEqual(got[0].To, []string{"10.9.9.1"}) {
		t.Fatalf("exporters: %+v", got)
	}
}
