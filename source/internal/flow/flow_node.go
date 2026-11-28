package flow

import (
	"fmt"
	"net"
	"regexp"

	"flowdir/internal/core"
)

// node= in a filter: only the flows a cluster node received.  A flow record does not carry the node: every node's store
// holds only what that node received, so on a node the term is simply true or false.  Each node puts that in before it reads
// anything (forNode): a filter that is true throughout is no filter, so the node answers as it would unfiltered (its
// "other" entry and the quick paths included); one that is false throughout means the node answers with nothing.  A node too
// old to know the term sees an empty term and refuses the query (FlowExpr.check), so it is reported, never counted wrongly.

// flowNodeRE is what node= takes: a node's host name or its cluster address (host:port, [v6]:port), * wildcards.
var flowNodeRE = regexp.MustCompile(`^[A-Za-z0-9._*:\[\]-]{1,255}$`)

func parseFlowNodes(list string) ([]string, error) {
	var out []string
	for _, e := range core.SplitList(list) {
		if !flowNodeRE.MatchString(e) {
			return nil, fmt.Errorf("node %q: a node's name or cluster address (letters, digits, . - _ : and * wildcards)", e)
		}
		out = append(out, e)
	}
	return out, nil
}

// isNode says whether a node= value names this node: its host name, or its cluster address with or without the port (* wildcards,
// case ignored).
func (s *FlowService) isNode(pat string) bool {
	if globMatch(pat, core.SelfHost()) {
		return true
	}
	if s == nil || s.cl == nil || !s.cl.Enabled() {
		return false
	}
	a := s.cl.Node.Snapshot().SelfAddr
	if a == "" {
		return false
	}
	if globMatch(pat, a) {
		return true
	}
	h, _, err := net.SplitHostPort(a)
	return err == nil && globMatch(pat, h)
}

// forNode is q as this node runs it: every node= replaced by whether it names this node.  ok is false when no flow of this node
// can match (the node answers with nothing).  The tree of q is not changed: it may be one the caller shares.
func (s *FlowService) forNode(q FlowQuery) (FlowQuery, bool) {
	is := func(list []string) bool {
		for _, p := range list {
			if s.isNode(p) {
				return true
			}
		}
		return false
	}
	if len(q.Filter.Nodes) > 0 {
		if !is(q.Filter.Nodes) {
			return q, false
		}
		q.Filter.Nodes = nil
	}
	if q.Filter.Expr != nil {
		e, c := q.Filter.Expr.forNode(is)
		switch c {
		case -1:
			return q, false
		case 1:
			q.Filter.Expr = nil
		default:
			q.Filter.Expr = e
		}
	}
	return q, true
}

// forNode is e with its node= terms put in: c is 1 when e is then true whatever the flow, -1 when it is false whatever the flow,
// 0 otherwise (and the tree without those terms is returned).
func (e *FlowExpr) forNode(is func([]string) bool) (*FlowExpr, int) {
	if e == nil {
		return nil, 1
	}
	switch e.Op {
	case "term":
		if e.Term != nil && len(e.Term.Nodes) > 0 {
			if is(e.Term.Nodes) {
				return nil, 1
			}
			return nil, -1
		}
		return e, 0
	case "not":
		if len(e.Kids) != 1 {
			return e, 0
		}
		k, c := e.Kids[0].forNode(is)
		if c != 0 {
			return nil, -c
		}
		return &FlowExpr{Op: "not", Kids: []*FlowExpr{k}}, 0
	case "and", "or":
		stop := -1 // and: one false makes it false; or: one true makes it true
		if e.Op == "or" {
			stop = 1
		}
		var kids []*FlowExpr
		for _, k := range e.Kids {
			x, c := k.forNode(is)
			if c == stop {
				return nil, stop
			}
			if c == 0 {
				kids = append(kids, x)
			}
		}
		switch len(kids) {
		case 0:
			return nil, -stop // and of nothing but true is true; or of nothing but false is false
		case 1:
			return kids[0], 0
		}
		return &FlowExpr{Op: e.Op, Kids: kids}, 0
	}
	return e, 0
}
