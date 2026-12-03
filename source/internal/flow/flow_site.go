package flow

import (
	"context"
	"net/netip"
	"sort"
	"sync"
	"time"

	"flowdir/internal/core"
)

// An exporter that sends to more than one gateway (one switch listing a collector at each site) is heard by a node of each of
// them, and what one site's collector has of it is not what another's has.  A report made on a node that is at one of the
// exporter's gateways counts the exporter only from the nodes that heard it on such a gateway: from Noida, the flows of a switch
// that phx and noid both hear are noid's, not phx's (and not the two added up).  When the node is at none of the exporter's
// gateways every node's flows count, as before.

type flowSite struct {
	mu   sync.Mutex
	at   time.Time
	skip map[string][]netip.Prefix // node ("" this one, else the cluster address) -> exporters it does not report on
}

const flowSiteTTL = 20 * time.Second

// gatewaysHere is the gateways this node runs: not paused, not removed from it.
func (s *FlowService) gatewaysHere() map[int]bool {
	out := map[int]bool{}
	if s.sup == nil {
		return out
	}
	dc := s.sup.Config()
	if dc == nil {
		return out
	}
	self := core.LocalNodeID()
	for i := range dc.Groups {
		g := &dc.Groups[i]
		if g.Paused || g.PausedAll || dc.NodePaused || core.ContainsStr(g.ExcludedNodes, self) {
			continue
		}
		out[g.GroupID] = true
	}
	return out
}

// siteSkips is, for each node, the exporters it leaves out of a report made here.  It is kept for flowSiteTTL: it takes a round to the
// other nodes, and which gateway hears an exporter does not change from one report to the next.
func (s *FlowService) siteSkips(ctx context.Context) map[string][]netip.Prefix {
	s.site.mu.Lock()
	defer s.site.mu.Unlock()
	if s.site.skip != nil && time.Since(s.site.at) < flowSiteTTL {
		return s.site.skip
	}
	mine := s.gatewaysHere()
	skip := map[string][]netip.Prefix{}
	if len(mine) > 0 {
		reps, _, _, _ := s.fanEach(ctx, func(string) flowQueryMsg { return flowQueryMsg{Op: "exporters"} })
		var infos []flowSiteInfo
		for _, r := range reps {
			for _, e := range r.Exporters {
				if a, err := netip.ParseAddr(e.Addr); err == nil {
					infos = append(infos, flowSiteInfo{r.node, a.Unmap(), e.Gateways})
				}
			}
		}
		skip = flowSiteSkips(infos, mine)
	}
	s.site.skip, s.site.at = skip, time.Now()
	return skip
}

type flowSiteInfo struct {
	node string
	exp  netip.Addr
	gws  []int // the gateways the node heard it on
}

// flowSiteSkips decides, from what each node heard, who leaves which exporter out for a node that runs the gateways mine.
func flowSiteSkips(infos []flowSiteInfo, mine map[int]bool) map[string][]netip.Prefix {
	all := map[netip.Addr]map[int]bool{}
	for _, in := range infos {
		if all[in.exp] == nil {
			all[in.exp] = map[int]bool{}
		}
		for _, g := range in.gws {
			all[in.exp][g] = true
		}
	}
	skip := map[string][]netip.Prefix{}
	for _, in := range infos {
		gs := all[in.exp]
		if len(gs) < 2 || len(in.gws) == 0 {
			continue // one gateway hears it, or this node cannot say where it heard it: nothing to choose
		}
		anySite := false
		for g := range gs {
			if mine[g] {
				anySite = true
			}
		}
		if !anySite {
			continue
		}
		at := false
		for _, g := range in.gws {
			if mine[g] {
				at = true
			}
		}
		if !at {
			skip[in.node] = append(skip[in.node], netip.PrefixFrom(in.exp, in.exp.BitLen()))
		}
	}
	for n := range skip {
		ps := skip[n]
		sort.Slice(ps, func(i, j int) bool { return ps[i].Addr().Less(ps[j].Addr()) })
	}
	return skip
}

// withoutExporters is q as a node that leaves those exporters out runs it.  A report that names nodes itself (node=) is left alone:
// whoever asked for a node gets it.
func withoutExporters(q FlowQuery, skip []netip.Prefix) FlowQuery {
	if len(skip) == 0 || len(q.Filter.Nodes) > 0 || q.Filter.Expr.names() {
		return q
	}
	not := &FlowExpr{Op: "not", Kids: []*FlowExpr{{Op: "term", Term: &FlowFilter{Exporters: skip}}}}
	if q.Filter.Expr == nil {
		q.Filter.Expr = not
	} else {
		q.Filter.Expr = &FlowExpr{Op: "and", Kids: []*FlowExpr{q.Filter.Expr, not}}
	}
	return q
}

// names says that the expression has a node= term.
func (e *FlowExpr) names() bool {
	if e == nil {
		return false
	}
	if e.Term != nil && len(e.Term.Nodes) > 0 {
		return true
	}
	for _, k := range e.Kids {
		if k.names() {
			return true
		}
	}
	return false
}
