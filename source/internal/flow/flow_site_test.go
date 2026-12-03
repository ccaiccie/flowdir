package flow

import (
	"net/netip"
	"testing"
)

func TestFlowSiteSkips(t *testing.T) {
	e := netip.MustParseAddr("8.8.8.8")
	other := netip.MustParseAddr("10.0.0.1")
	infos := []flowSiteInfo{
		{"", e, []int{2}},        // this node, gateway 2
		{"phx", e, []int{1}},     // heard it at gateway 1
		{"noid2", e, []int{2}},   // another node at gateway 2
		{"blind", e, nil},        // cannot say where
		{"phx", other, []int{1}}, // heard at one gateway only
	}
	got := flowSiteSkips(infos, map[int]bool{2: true})
	if len(got["phx"]) != 1 || got["phx"][0] != netip.MustParsePrefix("8.8.8.8/32") {
		t.Errorf("phx should leave 8.8.8.8 out: %v", got)
	}
	if len(got[""]) != 0 || len(got["noid2"]) != 0 || len(got["blind"]) != 0 {
		t.Errorf("only the other site's node leaves it out: %v", got)
	}
	// a viewer at none of the exporter's gateways: everything counts
	if got := flowSiteSkips(infos, map[int]bool{7: true}); len(got) != 0 {
		t.Errorf("no preference expected: %v", got)
	}
}

func TestWithoutExporters(t *testing.T) {
	skip := []netip.Prefix{netip.MustParsePrefix("8.8.8.8/32")}
	q := withoutExporters(FlowQuery{}, skip)
	if q.Filter.Expr == nil {
		t.Fatal("no filter added")
	}
	src, dst := netip.MustParseAddr("10.1.1.1"), netip.MustParseAddr("10.1.1.2") // an entry with no addresses is the "other" one, which an expression never matches
	k8 := flowKey{Exp: netip.MustParseAddr("8.8.8.8"), Src: src, Dst: dst}
	k9 := flowKey{Exp: netip.MustParseAddr("9.9.9.9"), Src: src, Dst: dst}
	if q.Filter.match(k8) || !q.Filter.match(k9) {
		t.Error("the filter should drop 8.8.8.8 and keep others")
	}
	// joined with a filter of the person's
	q = withoutExporters(FlowQuery{Filter: FlowFilter{Expr: &FlowExpr{Op: "term", Term: &FlowFilter{Exporters: []netip.Prefix{netip.MustParsePrefix("0.0.0.0/0")}}}}}, skip)
	if q.Filter.match(k8) || !q.Filter.match(k9) {
		t.Error("the person's filter and the site filter should both apply")
	}
	// node= named by the person: left alone
	q = withoutExporters(FlowQuery{Filter: FlowFilter{Nodes: []string{"phx"}}}, skip)
	if q.Filter.Expr != nil {
		t.Error("a report that names its nodes is not narrowed")
	}
	if q = withoutExporters(FlowQuery{}, nil); q.Filter.Expr != nil {
		t.Error("nothing to skip, nothing added")
	}
}
