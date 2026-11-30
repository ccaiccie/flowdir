package main

import (
	"testing"

	"flowdir/internal/flow"
)

// Every grouping has its own columns in --flow-top, as many in a row as in the header: a new grouping that falls through to the AS
// columns shows an empty column under "AS" (the VNI and tunnel groupings did, before v66 was finished).
func TestFlowCLIColumnsForEveryGrouping(t *testing.T) {
	rows := map[string]map[string]string{
		"vni":  {"vni": "5001"},
		"vtep": {"vtep_a": "192.0.2.11", "vtep_b": "192.0.2.12"},
	}
	for _, by := range flow.FlowGroupings {
		h := headerFor(by)
		if (by == "src_as" || by == "dst_as") != (len(h) == 1 && h[0] == "AS") {
			t.Errorf("by=%s has the header %v", by, h)
		}
		r := flow.FlowRow{Key: rows[by]}
		if r.Key == nil {
			r.Key = map[string]string{}
		}
		if l := rowLabel(by, r); len(l) != len(h) {
			t.Errorf("by=%s: %d columns in a row, %d in the header", by, len(l), len(h))
		}
	}
	if l := rowLabel("vni", flow.FlowRow{Key: map[string]string{"vni": "none"}}); l[0] != "not VXLAN" {
		t.Errorf("vni none: %v", l)
	}
	if l := rowLabel("vtep", flow.FlowRow{Key: rows["vtep"], Names: map[string]string{"vtep_a": "leaf1"}}); l[0] != "192.0.2.11 (leaf1)" || l[1] != "192.0.2.12" {
		t.Errorf("vtep: %v", l)
	}
}
