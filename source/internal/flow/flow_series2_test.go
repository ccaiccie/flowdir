package flow

import (
	"encoding/json"
	"reflect"
	"testing"
)

// A series made in two passes (the groups, then the series of the groups sent) is the answer the one pass made: for every grouping,
// minutes and hours, a filter, and losers from a dedupe round.
func TestSeriesTwoPassSameAnswer(t *testing.T) {
	defer func() { seriesTwoPass = true }()
	svc := newTestFlowSvc()
	sm := svc.Store
	mf, mt := fillMinutes(sm, 15, 3000)
	sh := newTestFlowSvc().Store
	hf, ht := fillHours(sh, 6, 3000)
	type store struct {
		s        *FlowStore
		from, to int64
		steps    []int
	}
	for _, st := range []store{{sm, mf, mt, []int{60, 300}}, {sh, hf, ht, []int{3600, 7200}}} {
		for _, by := range FlowGroupings {
			for _, step := range st.steps {
				for _, filt := range []string{"", "443", "10.0.0.0/8 AND NOT 22"} {
					q := FlowQuery{From: st.from, To: st.to, By: by, Step: step, Limit: 20}
					if filt != "" {
						e, err := svc.parseFlowExpr(filt)
						if err != nil {
							t.Fatal(err)
						}
						q.Filter = FlowFilter{Expr: e}
					}
					q.Losers = chooseLosers([]FlowDigest{st.s.Digest(q)})
					seriesTwoPass = false
					one := st.s.Query(q)
					seriesTwoPass = true
					two := st.s.Query(q)
					if len(one.Series) < 2 && by != "vtep" && filt == "" {
						t.Fatalf("by=%s step=%d filter=%q: %d series, the test needs groups", by, step, filt, len(one.Series))
					}
					if !reflect.DeepEqual(one, two) {
						t.Errorf("by=%s step=%d filter=%q: two passes differ from one: %s", by, step, filt, firstDiff(one, two))
					}
				}
			}
		}
	}
}

func firstDiff(a, b FlowAnswer) string {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	for i := range ja {
		if i >= len(jb) || ja[i] != jb[i] {
			lo := max(0, i-150)
			return "\n  one: …" + string(ja[lo:min(len(ja), i+150)]) + "\n  two: …" + string(jb[lo:min(len(jb), i+150)])
		}
	}
	return "lengths differ"
}
