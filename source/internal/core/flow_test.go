package core

import (
	"testing"
)

func TestFlowConfigValidate(t *testing.T) {
	if (&FlowConfig{NetFlowPort: 70000}).Validate() == nil {
		t.Error("port 70000")
	}
	if err := (&FlowConfig{Enabled: true, MaxKeys: 1000}).Validate(); err != nil {
		t.Error(err)
	}
}

// ── flow_dir ─────────────────────────────────────────────────────────────────────────────────────────────────────

func TestFlowDirValidate(t *testing.T) {
	for _, bad := range []string{"relative/path", "flow", "/", "//", "/a\x00b"} {
		if validFlowDir(bad) == nil {
			t.Errorf("flow_dir %q was accepted", bad)
		}
	}
	for _, ok := range []string{"", "/data/flow", "/var/lib/flowdir/flow/"} {
		if err := validFlowDir(ok); err != nil {
			t.Errorf("flow_dir %q: %v", ok, err)
		}
	}
	dc := NewDaemonConfig()
	dc.FlowDir = "nope"
	if dc.Validate() == nil {
		t.Error("a relative flow_dir passed the configuration check")
	}
}

func TestFlowCapValidate(t *testing.T) {
	for _, bad := range []int{101, -1} {
		if (&FlowConfig{DirMaxPercent: bad}).Validate() == nil {
			t.Errorf("dir cap %d was accepted", bad)
		}
		if (&FlowConfig{MemMaxPercent: bad}).Validate() == nil {
			t.Errorf("mem cap %d was accepted", bad)
		}
	}
	if err := (&FlowConfig{DirMaxPercent: 80, MemMaxPercent: 80}).Validate(); err != nil {
		t.Error(err)
	}
}

// ── exporters: a name and an address, a network or a host name ─────────────────────────────────────────────

func TestFlowExporterValidate(t *testing.T) {
	ok := []FlowExporterCfg{{Name: "sw1", Address: "10.0.0.1"}, {Name: "net", Address: "10.9.0.0/16"}, {Name: "v6", Address: "2001:db8::1"},
		{Name: "v6net", Address: "2001:db8::/32"}, {Name: "fqdn", Address: "sw1.example.com"}, {Name: "off", Address: "10.0.0.9", Disabled: true}}
	if err := (&FlowConfig{Exporters: ok}).Validate(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]FlowExporterCfg{
		{{Name: "", Address: "10.0.0.1"}},
		{{Name: "x", Address: ""}},
		{{Name: "x", Address: "10.0.0.1/99"}},
		{{Name: "x", Address: "not an address"}},
		{{Name: "x", Address: "10.0.0.1"}, {Name: "X", Address: "10.0.0.2"}}, // the name is unique, case ignored
	} {
		if (&FlowConfig{Exporters: bad}).Validate() == nil {
			t.Errorf("%+v was accepted", bad)
		}
	}
}
