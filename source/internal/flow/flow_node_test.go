package flow

import (
	"encoding/json"
	"strings"
	"testing"

	"flowdir/internal/core"
)

func TestFlowNodeTermResolvesPerNode(t *testing.T) {
	s := &FlowService{}
	self := strings.ToLower(core.SelfHost())
	cases := []struct {
		text string
		here bool
		left string // the filter this node runs, as JSON of Expr ("" = none)
	}{
		{"node=" + self, true, ""},
		{"node=" + self[:1] + "*", true, ""},
		{"node=nosuchnode", false, ""},
		{"not node=nosuchnode", true, ""},
		{"node=" + self + " and port=53", true, "port"},
		{"node=nosuchnode and port=53", false, ""},
		{"node=nosuchnode or port=53", true, "port"},
		{"node=" + self + " or port=53", true, ""},
		{"not (node=" + self + " and port=53)", true, "not"},
	}
	for _, c := range cases {
		e, err := s.parseFlowExpr(c.text)
		if err != nil {
			t.Fatalf("%s: %v", c.text, err)
		}
		before, _ := json.Marshal(e)
		q := FlowQuery{Filter: FlowFilter{Expr: e}}
		got, here := s.forNode(q)
		if here != c.here {
			t.Fatalf("%s: here %v, want %v", c.text, here, c.here)
		}
		after, _ := json.Marshal(e)
		if string(before) != string(after) {
			t.Fatalf("%s: the shared tree was changed", c.text)
		}
		if !here {
			continue
		}
		if c.left == "" {
			if got.Filter.Expr != nil {
				t.Fatalf("%s: left %+v, want no filter", c.text, got.Filter.Expr)
			}
			continue
		}
		b, _ := json.Marshal(got.Filter.Expr)
		if !strings.Contains(string(b), c.left) || strings.Contains(string(b), "nodes") {
			t.Fatalf("%s: left %s", c.text, b)
		}
	}
}

func TestFlowNodeURLKeyAndBadValue(t *testing.T) {
	s := &FlowService{}
	var f FlowFilter
	if err := s.filterTerm(&f, "node", "flow1,flow2"); err != nil || len(f.Nodes) != 2 {
		t.Fatalf("%v %v", err, f.Nodes)
	}
	if f.empty() {
		t.Fatal("a node filter is not empty")
	}
	if _, here := s.forNode(FlowQuery{Filter: f}); here {
		t.Fatal("flow1,flow2 named this node")
	}
	if err := s.filterTerm(&f, "node", "bad name"); err == nil {
		t.Fatal("a space was taken")
	}
}
