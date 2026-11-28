package flow

import (
	"net/netip"
	"testing"

	"flowdir/internal/core"
)

func TestTemplatesSurviveARestart(t *testing.T) {
	dir := t.TempDir()
	exp := netip.MustParseAddr("192.0.2.9")
	a := &FlowService{Store: NewFlowStore(dir, core.FlowConfig{}), Tmpls: NewFlowTemplates()}
	a.Tmpls.OnLearn = func(*FlowTemplate, *FlowRate) { a.tmplDirty.Store(true) }
	a.Tmpls.Import([]*FlowTemplate{{Exporter: exp, Domain: 1, ID: 256, Fields: []FlowField{{ID: 8, Len: 4}}}}, []FlowRate{{Exporter: exp, Domain: 1, Rate: 100}})
	a.tmplDirty.Store(true)
	a.saveTemplates()
	b := &FlowService{Store: NewFlowStore(dir, core.FlowConfig{}), Tmpls: NewFlowTemplates()}
	b.loadTemplates()
	if b.Tmpls.get(exp, 1, 256) == nil {
		t.Fatal("template not loaded after a restart")
	}
	if b.Tmpls.rate(exp, 1) != 100 {
		t.Fatal("rate not loaded after a restart")
	}
}
