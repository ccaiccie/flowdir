package flow

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"net/http"
	"net/netip"
	"sort"
	"strings"
	"sync"
	"time"

	"flowdir/internal/cluster"
	"flowdir/internal/core"
)

// The flow collector in the cluster.
//
// Two things cross the peer channel (the signed TLS channel of clusternet.go, with the same pinning and HMAC as everything else):
//
//   - Templates and sampling rates.  A node that learns a template (or a changed one) tells every other node within a moment
//     (/cluster/flow/templates), and a node that starts asks the others for everything they have.  An exporter whose packets
//     move to another node, because the VIP moved or the anycast path changed, is therefore read at once.
//
//   - Reports.  Every node holds the flows of the exporters whose packets reached it, and no flow is on two nodes, so a report
//     is the sum of the nodes' reports (/cluster/flow/query): the node that is asked fans the question out, adds the answers up
//     and cuts the list.  A node that does not answer is named in the answer, and what it held is missing from the totals.

type flowTmplMsg struct {
	Templates []*FlowTemplate `json:"templates,omitempty"`
	Rates     []FlowRate      `json:"rates,omitempty"`
	IfNames   []FlowIfName    `json:"ifnames,omitempty"`
}

type flowQueryMsg struct {
	Op    string    `json:"op"` // query, exporters or status
	Query FlowQuery `json:"query"`
}

type flowQueryReply struct {
	Answer    *FlowAnswer        `json:"answer,omitempty"`
	Exporters []FlowExporterInfo `json:"exporters,omitempty"`
	Status    *FlowNodeStatus    `json:"status,omitempty"`
	Digest    *FlowDigest        `json:"digest,omitempty"`
	Exps      *flowExps          `json:"exps,omitempty"`
	node      string             // which node answered ("" for this one): set by fan, not sent
}

// flowPeerRoutes are the collector's answers on the cluster port (SetRoutes).  They answer for this node's collector (flowSvc),
// and say so when it has none.
func FlowPeerRoutes() map[string]cluster.PeerHandler {
	return map[string]cluster.PeerHandler{
		"POST /cluster/flow/templates": handleFlowTemplates,
		"GET /cluster/flow/templates":  handleFlowTemplatesGet,
		"POST /cluster/flow/query":     handleFlowQuery,
	}
}

func handleFlowTemplates(rw http.ResponseWriter, r *http.Request, caller cluster.ClusterPeer, body []byte) {
	var m flowTmplMsg
	if json.Unmarshal(body, &m) != nil || FlowSvc == nil {
		core.JsonError(rw, http.StatusBadRequest, "bad request")
		return
	}
	FlowSvc.Tmpls.Import(m.Templates, m.Rates)
	FlowSvc.Tmpls.ImportIfNames(m.IfNames)
	rw.Header().Set("Content-Type", "application/json")
	rw.Write([]byte(`{}`))
}

func handleFlowTemplatesGet(rw http.ResponseWriter, r *http.Request, caller cluster.ClusterPeer, _ []byte) {
	if FlowSvc == nil {
		core.JsonError(rw, http.StatusServiceUnavailable, "no flow collector")
		return
	}
	ts, rs := FlowSvc.Tmpls.Snapshot()
	b, _ := json.Marshal(flowTmplMsg{Templates: ts, Rates: rs, IfNames: FlowSvc.Tmpls.SnapshotIfNames()})
	rw.Header().Set("Content-Type", "application/json")
	rw.Write(b)
}

func handleFlowQuery(rw http.ResponseWriter, r *http.Request, caller cluster.ClusterPeer, body []byte) {
	var m flowQueryMsg
	if json.Unmarshal(body, &m) != nil || FlowSvc == nil {
		core.JsonError(rw, http.StatusBadRequest, "bad request")
		return
	}
	var rep flowQueryReply
	q, here := m.Query, true
	switch m.Op {
	case "query", "digest", "exps":
		if err := m.Query.Validate(); err != nil {
			core.JsonError(rw, http.StatusBadRequest, err.Error())
			return
		}
		if m.Query, here = FlowSvc.forNode(q); !here { // node= names another node: nothing here (exps: none, and that is known)
			if m.Op == "exps" {
				rep.Exps = &flowExps{}
			}
			b, _ := json.Marshal(rep)
			rw.Header().Set("Content-Type", "application/json")
			rw.Write(b)
			return
		}
	}
	switch m.Op {
	case "query":
		if err := m.Query.Validate(); err != nil {
			core.JsonError(rw, http.StatusBadRequest, err.Error())
			return
		}
		a := FlowSvc.Store.Query(m.Query)
		rep.Answer = &a
	case "digest":
		if err := m.Query.Validate(); err != nil {
			core.JsonError(rw, http.StatusBadRequest, err.Error())
			return
		}
		d := FlowSvc.Store.Digest(m.Query)
		rep.Digest = &d
	case "exps":
		if err := m.Query.Validate(); err != nil {
			core.JsonError(rw, http.StatusBadRequest, err.Error())
			return
		}
		e := FlowSvc.Store.rangeExporters(m.Query)
		rep.Exps = &e
	case "exporters":
		rep.Exporters = FlowSvc.Exporters()
	case "status":
		st := FlowSvc.Status()
		rep.Status = &st
	default:
		core.JsonError(rw, http.StatusBadRequest, "bad op")
		return
	}
	writeFlowReply(rw, r, rep)
}

// writeFlowReply sends a reply to a cluster query, compressed when it is big and the asker takes gzip (Go's client asks for it
// by itself and unpacks it, v66 nodes included).  A digest is up to 100,000 entries, several MB of JSON: across a WAN link each
// round started a new connection that had to ramp up its send window to carry it.
func writeFlowReply(rw http.ResponseWriter, r *http.Request, rep flowQueryReply) {
	b, _ := json.Marshal(rep)
	rw.Header().Set("Content-Type", "application/json")
	if len(b) < flowGzipMin || !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		rw.Write(b)
		return
	}
	rw.Header().Set("Content-Encoding", "gzip")
	zw, _ := gzip.NewWriterLevel(rw, gzip.BestSpeed)
	zw.Write(b)
	zw.Close()
}

// flowGzipMin: a smaller reply goes as it is (compressing it costs more than it saves).
const flowGzipMin = 32 << 10

// otherPeers are the members besides this node.
func (s *FlowService) otherPeers() []cluster.ClusterPeer {
	if s.cl == nil || !s.cl.Enabled() {
		return nil
	}
	return s.cl.Node.Snapshot().Peers
}

// replicate sends what this node learns to the others, in batches.
func (s *FlowService) replicate(ctx context.Context) {
	var msg flowTmplMsg
	flush := func() {
		if len(msg.Templates)+len(msg.Rates)+len(msg.IfNames) == 0 {
			return
		}
		m := msg
		msg = flowTmplMsg{}
		if peers := s.otherPeers(); len(peers) > 0 {
			s.cl.Broadcast(peers, "/cluster/flow/templates", m)
		}
	}
	t := time.NewTicker(300 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case l := <-s.learnCh:
			if l.T != nil {
				msg.Templates = append(msg.Templates, l.T)
			}
			if l.R != nil {
				msg.Rates = append(msg.Rates, *l.R)
			}
			if l.N != nil {
				msg.IfNames = append(msg.IfNames, *l.N)
			}
			if len(msg.Templates)+len(msg.Rates)+len(msg.IfNames) >= 200 {
				flush()
			}
		case <-t.C:
			flush()
		}
	}
}

// pullTemplates asks the other nodes for their templates once, when this node starts (or later, when it first has peers).
func (s *FlowService) pullTemplates(ctx context.Context) {
	done := map[string]bool{}
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	deadline := time.Now().Add(10 * time.Minute)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if time.Now().After(deadline) {
			return
		}
		for _, p := range s.otherPeers() {
			if done[p.NodeID] {
				continue
			}
			cctx, cancel := context.WithTimeout(ctx, 8*time.Second)
			var m flowTmplMsg
			err := s.cl.Call(cctx, p, "GET", "/cluster/flow/templates", nil, &m, 8*time.Second)
			cancel()
			if err != nil {
				continue
			}
			s.Tmpls.Import(m.Templates, m.Rates)
			s.Tmpls.ImportIfNames(m.IfNames)
			done[p.NodeID] = true
			core.Infof("flow: took %d templates from %s", len(m.Templates), p.Addr)
		}
	}
}

// NodeError says which node could not answer.
type NodeError struct {
	Node  string `json:"node"`
	Error string `json:"error"`
}

// NodeTime is how long one node took to answer (or to fail).
type NodeTime struct {
	Node string `json:"node"`
	Ms   int64  `json:"ms"`
}

// fanName names this node in node_ms: its cluster address, as the other nodes are named (its host name alone).
func (s *FlowService) fanName() string {
	if s.cl != nil && s.cl.Enabled() {
		if a := s.cl.Node.Snapshot().SelfAddr; a != "" {
			return a
		}
	}
	return core.SelfHost()
}

// fan asks every node (this one directly) and returns the answers, and how long each node took.  An unreachable node is
// reported, not fatal.
func (s *FlowService) fan(ctx context.Context, m flowQueryMsg) (reps []flowQueryReply, errs []NodeError, nodes int, times []NodeTime) {
	return s.fanEach(ctx, func(string) flowQueryMsg { return m })
}

// fanEach is fan with a message for each node: msg(addr) for the other nodes, msg("") for this one.  Each reply says which node it
// came from (node).
func (s *FlowService) fanEach(ctx context.Context, msg func(node string) flowQueryMsg) (reps []flowQueryReply, errs []NodeError, nodes int, times []NodeTime) {
	local := func() flowQueryReply {
		var r flowQueryReply
		m := msg("")
		if m.Op == "query" || m.Op == "digest" || m.Op == "exps" {
			q, here := s.forNode(m.Query)
			if !here { // node= names another node: nothing here (exps: none, and that is known)
				if m.Op == "exps" {
					r.Exps = &flowExps{}
				}
				return r
			}
			m.Query = q
		}
		switch m.Op {
		case "query":
			a := s.Store.Query(m.Query)
			r.Answer = &a
		case "digest":
			d := s.Store.Digest(m.Query)
			r.Digest = &d
		case "exps":
			e := s.Store.rangeExporters(m.Query)
			r.Exps = &e
		case "exporters":
			r.Exporters = s.Exporters()
		case "status":
			st := s.Status()
			r.Status = &st
		}
		return r
	}
	peers := s.otherPeers()
	var mu sync.Mutex
	var wg sync.WaitGroup
	var peerReps []flowQueryReply
	var peerTimes []NodeTime
	// the other nodes are asked first and this one answers while they work: answering here first made every round this node's time
	// plus the slowest other node's, not the slower of the two
	for _, p := range peers {
		wg.Add(1)
		go func(p cluster.ClusterPeer) {
			defer wg.Done()
			m := msg(p.Addr)
			to := flowRoundTimeout(m.Query.From, m.Query.To)
			cctx, cancel := context.WithTimeout(ctx, to)
			defer cancel()
			var r flowQueryReply
			t0 := time.Now()
			err := s.cl.CallRetry(cctx, p, "POST", "/cluster/flow/query", m, &r, to) // asked once more when the link drops it early
			r.node = p.Addr
			mu.Lock()
			defer mu.Unlock()
			peerTimes = append(peerTimes, NodeTime{p.Addr, time.Since(t0).Milliseconds()})
			if err != nil {
				errs = append(errs, NodeError{p.Addr, err.Error()})
				return
			}
			peerReps = append(peerReps, r)
		}(p)
	}
	start := time.Now()
	reps = append(reps, local()) // this node's answer stays first
	times = append(times, NodeTime{s.fanName(), time.Since(start).Milliseconds()})
	wg.Wait()
	reps = append(reps, peerReps...)
	times = append(times, peerTimes...)
	sort.Slice(errs, func(i, j int) bool { return errs[i].Node < errs[j].Node })
	return reps, errs, len(peers) + 1, times
}

// nodeExps asks every node which exporters it has for the range.  one says the cluster as a whole has at most one; by is each node's
// exporters ("" for this node), and a node that did not answer or does not know (an hour only on disk not looked at yet, or an older
// version) is not in it.
func (s *FlowService) nodeExps(ctx context.Context, q FlowQuery) (one bool, by map[string]map[netip.Addr]struct{}) {
	q.Losers = nil
	reps, errs, _, _ := s.fan(ctx, flowQueryMsg{Op: "exps", Query: q})
	seen := map[netip.Addr]struct{}{}
	by = map[string]map[netip.Addr]struct{}{}
	one = len(errs) == 0
	for _, r := range reps {
		if r.Exps == nil || r.Exps.Unknown {
			one = false
			continue
		}
		m := map[netip.Addr]struct{}{}
		for _, a := range r.Exps.Addrs {
			seen[a] = struct{}{}
			m[a] = struct{}{}
		}
		by[r.node] = m
	}
	return one && len(seen) <= 1, by
}

// losersFor is the part of losers a node needs: the ones of its own exporters.  A node whose exporters are not known gets them all.
// Every node was sent the whole list, the losers of every exporter in the cluster, in the query of the second round.
func losersFor(losers []flowLoser, exps map[netip.Addr]struct{}, known bool) []flowLoser {
	if !known {
		return losers
	}
	var out []flowLoser
	for _, l := range losers {
		if _, ok := exps[l.Exp]; ok {
			out = append(out, l)
		}
	}
	return out
}

// Report is the cluster-wide answer to a query, with how long each node took (both rounds, when deduplicating takes two).
func (s *FlowService) Report(ctx context.Context, q FlowQuery) (FlowAnswer, []NodeError, int, []NodeTime) {
	deduped, cut := false, false
	var errs0 []NodeError
	var times0 []NodeTime
	var exps map[string]map[netip.Addr]struct{}
	one := false
	skips := s.siteSkips(ctx)
	if dedupes(q) {
		one, exps = s.nodeExps(ctx, q)
	}
	if dedupes(q) && one {
		// one exporter in the whole cluster for this range: no flow is reported twice, so there is nothing to deduplicate
		deduped = true
	} else if dedupes(q) {
		// the first round: what every exporter counted of every flow, to find the ones several exporters reported
		q.Losers = nil
		dr, e0, _, t0 := s.fanEach(ctx, func(node string) flowQueryMsg {
			return flowQueryMsg{Op: "digest", Query: withoutExporters(q, skips[node])}
		})
		times0 = t0
		errs0 = e0
		var ds []FlowDigest
		for _, r := range dr {
			if r.Digest != nil {
				ds = append(ds, *r.Digest)
				cut = cut || r.Digest.Cut
			}
		}
		q.Losers = chooseLosers(ds)
		deduped = true
	}
	all := q.Losers
	reps, errs, n, times := s.fanEach(ctx, func(node string) flowQueryMsg {
		qq := withoutExporters(q, skips[node])
		if len(all) > 0 {
			e, known := exps[node]
			qq.Losers = losersFor(all, e, known)
		}
		return flowQueryMsg{Op: "query", Query: qq}
	})
	if len(errs) == 0 {
		errs = errs0
	}
	var parts []FlowAnswer
	for _, r := range reps {
		if r.Answer != nil {
			parts = append(parts, *r.Answer)
		}
	}
	a := mergeFlowAnswers(parts, q)
	a.Deduped, a.DedupeCut = deduped, deduped && cut
	return a, errs, n, addTimes(times0, times)
}

// addTimes adds up each node's time over the rounds, slowest first.
func addTimes(rounds ...[]NodeTime) []NodeTime {
	by := map[string]int64{}
	for _, r := range rounds {
		for _, t := range r {
			by[t.Node] += t.Ms
		}
	}
	out := make([]NodeTime, 0, len(by))
	for n, ms := range by {
		out = append(out, NodeTime{n, ms})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Ms != out[j].Ms {
			return out[i].Ms > out[j].Ms
		}
		return out[i].Node < out[j].Node
	})
	return out
}

// AllExporters lists the exporters every node hears from.  An exporter heard on two nodes is listed twice (with the node).
func (s *FlowService) AllExporters(ctx context.Context) ([]FlowExporterInfo, []NodeError) {
	reps, errs, _, _ := s.fan(ctx, flowQueryMsg{Op: "exporters"})
	var out []FlowExporterInfo
	for _, r := range reps {
		out = append(out, r.Exporters...)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Addr != out[j].Addr {
			return out[i].Addr < out[j].Addr
		}
		return out[i].Node < out[j].Node
	})
	return out, errs
}

func (s *FlowService) AllStatus(ctx context.Context) ([]FlowNodeStatus, []NodeError) {
	reps, errs, _, _ := s.fan(ctx, flowQueryMsg{Op: "status"})
	var out []FlowNodeStatus
	for _, r := range reps {
		if r.Status != nil {
			out = append(out, *r.Status)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Node < out[j].Node })
	return out, errs
}
