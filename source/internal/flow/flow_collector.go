package flow

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"flowdir/internal/cluster"
	"flowdir/internal/core"
)

// The flow collector of a node: UDP listeners for NetFlow v5/v9 (2055), IPFIX (4739) and sFlow (6343) on the addresses of the
// gateways (the VIPs, the further addresses and the anycast addresses) and on the node's extra addresses, like the MCP
// listeners (mcplisten.go): IP_FREEBIND, so a socket exists before the address does, and a set that follows the configuration.
//
// An exporter is pointed at a gateway address.  The cluster then does what it does for everything else behind a VIP: the
// controller answers for the address with one node's MAC (or BGP/OSPF routes the anycast address to the nearest node), the
// exporter's datagrams reach that node, and when it fails they reach another.  The new node can read them at once because the
// templates were replicated while the first one was alive (flow_cluster.go).
//
// Who may send: the entries of settings.flow.exporters (a name and an address, a network or a host name).  Everyone else is
// counted (refused) and dropped before a byte is decoded.

type flowListenKey struct {
	addr netip.Addr
	port int
}

type flowExporter struct {
	First, Last time.Time
	Datagrams   uint64
	Records     uint64
	Format      string
	To          map[FlowDest]time.Time // the local addresses its datagrams were sent to and the interface each came in on, and when the last one came (a few at most)
}

// FlowDest is a local address an exporter's datagrams were sent to, with the index of the interface they came in on (0 when the
// kernel did not say).  The interface tells which gateway heard it when several gateways carry the address.
type FlowDest struct {
	Addr netip.Addr
	If   int
}

// FlowExporterInfo is one exporter in the status.
type FlowExporterInfo struct {
	Addr      string `json:"addr"`
	Name      string `json:"name,omitempty"`
	Format    string `json:"format"`
	First     int64  `json:"first_seen"`
	Last      int64  `json:"last_seen"`
	Datagrams uint64 `json:"datagrams"`
	Records   uint64 `json:"records"`
	Rate      uint32 `json:"sampling_rate,omitempty"`
	Node      string `json:"node,omitempty"`
	// NodeAddr is the cluster address of that node (host:port), so node= can name it either way (Topology's filter).
	NodeAddr string `json:"node_addr,omitempty"`
	// To is where the exporter sends to: the addresses of this node its datagrams came in on in the last 15 minutes (a gateway's
	// address, or an anycast one).
	To []string `json:"to,omitempty"`
	// Gateways are the gateways (group numbers) this node heard it on in the last 15 minutes: the Topology page draws it under
	// those only.  An anycast address carried by several gateways belongs to the one whose interface the datagrams came in on
	// (flowGatewaysOf).  Never null, so a node that sends it is told from an older one that does not.
	Gateways []int `json:"gateways"`
	// Host is the host part of the name the address reverse-looks-up to (sw1 for sw1.example.com): what Topology calls the exporter.  Empty
	// while it is not known (the lookup runs in the background) or when the address has no name.
	Host string `json:"host,omitempty"`
	// RDNS is the whole name (sw1.example.com), empty when Host is.
	RDNS string `json:"rdns,omitempty"`
}

type FlowService struct {
	dnsBusy   atomic.Bool // a background reverse lookup of exporters is running
	tmplDirty atomic.Bool // a template or rate was learned since templates.json was written
	sup       *core.Supervisor
	cl        *cluster.Cluster // the cluster this node is in (nil: none)
	site      flowSite         // which nodes leave which exporters out of a report made here (flow_site.go)
	stateDir  string
	Store     *FlowStore     `json:"-"`
	Tmpls     *flowTemplates `json:"-"`

	mu        sync.Mutex
	ls        map[flowListenKey]net.PacketConn
	failed    map[flowListenKey]string
	exporters map[netip.Addr]*flowExporter
	refusedAt map[netip.Addr]time.Time
	cancel    context.CancelFunc

	expMu   sync.RWMutex
	ExpNets []FlowExpNet              `json:"-"` // the addresses the configured exporters stand for (settings.flow.exporters)
	expDNS  map[string][]netip.Prefix // a host name of an exporter -> the addresses it resolved to last

	learnCh chan flowLearn
	Dns     *flowDNS `json:"-"`
}

type flowLearn struct {
	T *FlowTemplate
	R *FlowRate
	N *FlowIfName
}

// flowSvc is this node's collector (nil in a test that has none).
var FlowSvc *FlowService

func NewFlowService(sup *core.Supervisor, cl *cluster.Cluster, stateDir string) *FlowService {
	dir := ""
	if stateDir != "" {
		dir = filepath.Join(stateDir, "flow")
	}
	if sup != nil {
		if dc := sup.Config(); dc != nil && dc.FlowDir != "" {
			dir = filepath.Clean(dc.FlowDir)
		}
	}
	s := &FlowService{
		sup: sup, cl: cl, stateDir: stateDir, Store: NewFlowStore(dir, core.FlowConfig{}), Tmpls: NewFlowTemplates(),
		ls: map[flowListenKey]net.PacketConn{}, failed: map[flowListenKey]string{}, exporters: map[netip.Addr]*flowExporter{},
		refusedAt: map[netip.Addr]time.Time{}, expDNS: map[string][]netip.Prefix{}, learnCh: make(chan flowLearn, 4096), Dns: NewFlowDNS(),
	}
	s.Store.resolve = s.Dns.names
	s.Tmpls.OnLearn = func(t *FlowTemplate, r *FlowRate) {
		s.tmplDirty.Store(true)
		select {
		case s.learnCh <- flowLearn{T: t, R: r}:
		default: // full: the next full pull (a node that restarts) repairs what is missed
		}
	}
	s.Tmpls.OnLearnIfName = func(n FlowIfName) {
		s.tmplDirty.Store(true)
		select {
		case s.learnCh <- flowLearn{N: &n}:
		default:
		}
	}
	return s
}

func (s *FlowService) config() core.FlowConfig {
	if s.sup == nil {
		return core.FlowConfig{}
	}
	dc := s.sup.Config()
	if dc == nil || dc.Settings.Flow == nil {
		return core.FlowConfig{}
	}
	return *dc.Settings.Flow
}

// applyCaps hands the shared disk and memory caps (settings.flow) to the store.
func (s *FlowService) applyCaps() {
	c := s.config()
	s.Store.SetCap(c.DirMaxPercent, 0)
	s.Store.SetMemCap(c.MemMaxPercent, 0)
	core.ApplyGoMemLimit(machineMemory(), c.MemMaxPercent)
}

// Start opens the store and runs the loops.
func (s *FlowService) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	s.cancel = cancel
	s.mu.Unlock()
	s.Store.SetConfig(s.config())
	s.applyCaps()
	s.Store.Load()
	s.loadTemplates()
	go s.loop(ctx, 3*time.Second, func() { s.reconcile(); s.syncExporters() })
	go s.loop(ctx, time.Minute, func() {
		s.Store.SetConfig(s.config())
		s.applyCaps()
		s.Store.Maintain()
		s.saveTemplates()
	})
	go s.loop(ctx, time.Minute, s.resolveExporters)
	go s.replicate(ctx)
	go s.pullTemplates(ctx)
}

func (s *FlowService) loop(ctx context.Context, every time.Duration, f func()) {
	f()
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			f()
		}
	}
}

func (s *FlowService) Stop() {
	s.mu.Lock()
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	for k, c := range s.ls {
		c.Close()
		delete(s.ls, k)
	}
	s.mu.Unlock()
	s.Store.Maintain() // persist what is closed
	s.Store.flushAll()
	s.Store.Close()
	s.saveTemplates()
}

// reconcile makes the sockets match the configuration.
func (s *FlowService) reconcile() {
	cfg := s.config()
	var want []flowListenKey
	if cfg.On() {
		nf, ipfix, sf := cfg.Ports()
		var addrs []netip.Addr
		dc := s.sup.Config()
		if dc != nil {
			addrs = core.GatewayAddrs(dc, true)
			for _, l := range dc.FlowListen {
				if a, err := netip.ParseAddr(l); err == nil {
					addrs = append(addrs, a.Unmap())
				}
			}
		}
		// Nothing says where to listen (no flow_listen): take every address of this node, so an exporter can send to the node's
		// own address as well as to a gateway's.  The wildcard also receives what is sent to a gateway address this node holds, so
		// those need no socket of their own (a specific bind next to a wildcard one would fail anyway).
		if dc == nil || len(dc.FlowListen) == 0 {
			addrs = []netip.Addr{netip.IPv4Unspecified(), netip.IPv6Unspecified()}
		}
		seen := map[flowListenKey]bool{}
		for _, a := range addrs {
			for _, p := range []int{nf, ipfix, sf} {
				k := flowListenKey{a, p}
				if p > 0 && !seen[k] {
					seen[k] = true
					want = append(want, k)
				}
			}
		}
	}
	wanted := map[flowListenKey]bool{}
	for _, k := range want {
		wanted[k] = true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel == nil {
		return
	}
	for k, c := range s.ls {
		if !wanted[k] {
			c.Close()
			delete(s.ls, k)
			core.Infof("flow: stopped listening on %s", net.JoinHostPort(k.addr.String(), strconv.Itoa(k.port)))
		}
	}
	for k := range s.failed {
		if !wanted[k] {
			delete(s.failed, k)
		}
	}
	for _, k := range want {
		if s.ls[k] != nil {
			continue
		}
		network := "udp4"
		if k.addr.Is6() {
			network = "udp6"
		}
		hp := net.JoinHostPort(k.addr.String(), strconv.Itoa(k.port))
		lc := net.ListenConfig{Control: flowListenControl}
		pc, err := lc.ListenPacket(context.Background(), network, hp)
		if err != nil {
			if s.failed[k] != err.Error() && !errors.Is(err, syscall.EAFNOSUPPORT) { // a host without IPv6 has nothing to listen on there
				core.Errorf("flow: cannot listen on %s: %v", hp, err)
			}
			s.failed[k] = err.Error()
			continue
		}
		if u, ok := pc.(*net.UDPConn); ok {
			u.SetReadBuffer(8 << 20)
		}
		delete(s.failed, k)
		s.ls[k] = pc
		core.Infof("flow: listening on udp %s", hp)
		go s.read(pc)
	}
}

func (s *FlowService) read(pc net.PacketConn) {
	u, ok := pc.(*net.UDPConn)
	if !ok {
		return
	}
	buf := make([]byte, 65536)
	oob := make([]byte, 256)
	for {
		n, oobn, _, ap, err := u.ReadMsgUDPAddrPort(buf, oob)
		if err != nil {
			return // closed
		}
		dst, ifx := pktinfoDst(oob[:oobn])
		s.handleOn(ap.Addr().Unmap(), FlowDest{dst, ifx}, buf[:n], time.Now())
	}
}

// handle takes one datagram (whose destination is not known).
func (s *FlowService) handle(exp netip.Addr, b []byte, now time.Time) {
	s.handleTo(exp, netip.Addr{}, b, now)
}

// handleTo takes one datagram that came in on the local address dst (invalid when that is not known).
func (s *FlowService) handleTo(exp, dst netip.Addr, b []byte, now time.Time) {
	s.handleOn(exp, FlowDest{dst, 0}, b, now)
}

// handleOn is handleTo with the interface the datagram came in on.
func (s *FlowService) handleOn(exp netip.Addr, dst FlowDest, b []byte, now time.Time) {
	defer func() {
		if r := recover(); r != nil {
			flowStats.badPackets.Add(1)
			core.Errorf("flow: decoder panic from %s: %v", exp, r)
		}
	}()
	flowStats.datagrams.Add(1)
	flowStats.bytes.Add(uint64(len(b)))
	if !s.allowed(exp) {
		flowStats.refused.Add(1)
		s.noteRefused(exp)
		return
	}
	recs, err := s.Tmpls.DecodeFlow(exp, b, now)
	if err != nil && len(recs) == 0 {
		flowStats.badPackets.Add(1)
	}
	for i := range recs {
		s.Store.Add(recs[i])
	}
	flowStats.records.Add(uint64(len(recs)))
	s.noteExporter(exp, dst, b, len(recs), now)
}

func (s *FlowService) noteRefused(exp netip.Addr) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.refusedAt) > 1000 {
		s.refusedAt = map[netip.Addr]time.Time{}
	}
	if t, ok := s.refusedAt[exp]; !ok || time.Since(t) > 10*time.Minute {
		s.refusedAt[exp] = time.Now()
		core.Warnf("flow: export from %s refused: not in settings.flow.exporters", exp)
	}
}

func formatOf(b []byte) string {
	if len(b) < 4 {
		return "?"
	}
	if b[0] == 0 && b[1] == 0 {
		return "sflow5"
	}
	switch binary.BigEndian.Uint16(b) {
	case 5:
		return "netflow5"
	case 9:
		return "netflow9"
	case 10:
		return "ipfix"
	}
	return "?"
}

func (s *FlowService) noteExporter(exp netip.Addr, dst FlowDest, b []byte, recs int, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.exporters[exp]
	if e == nil {
		if len(s.exporters) >= 4096 {
			return
		}
		e = &flowExporter{First: now}
		s.exporters[exp] = e
		core.Infof("flow: new exporter %s (%s)", exp, formatOf(b))
	}
	e.Last, e.Format = now, formatOf(b)
	if dst.Addr.IsValid() {
		if e.To == nil {
			e.To = map[FlowDest]time.Time{}
		}
		if _, ok := e.To[dst]; ok || len(e.To) < 8 {
			e.To[dst] = now
		}
	}
	e.Datagrams++
	e.Records += uint64(recs)
}

// flowExpNet is an address or network an exporter entry stands for, with the entry's name.
type FlowExpNet struct {
	P    netip.Prefix `json:"-"`
	Name string       `json:"-"`
}

// allowed says whether exp may export to us: it is in an entry of settings.flow.exporters that is not disabled.
func (s *FlowService) allowed(exp netip.Addr) bool {
	return s.exporterName(exp) != ""
}

// syncExporters makes the accepted addresses match the configuration (every few seconds, so a change takes effect at once).
// A host name uses what resolveExporters last found for it.
func (s *FlowService) syncExporters() {
	cfg := s.config()
	var out []FlowExpNet
	s.expMu.RLock()
	dns := s.expDNS
	s.expMu.RUnlock()
	for _, e := range cfg.Exporters {
		if e.Disabled {
			continue
		}
		if p, err := netip.ParsePrefix(e.Address); err == nil {
			out = append(out, FlowExpNet{p.Masked(), e.Name})
		} else if a, err := netip.ParseAddr(e.Address); err == nil {
			a = a.Unmap()
			out = append(out, FlowExpNet{netip.PrefixFrom(a, a.BitLen()), e.Name})
		} else {
			for _, p := range dns[strings.ToLower(e.Address)] {
				out = append(out, FlowExpNet{p, e.Name})
			}
		}
	}
	s.expMu.Lock()
	s.ExpNets = out
	s.expMu.Unlock()
}

// resolveExporters looks up the host names among the exporters (every minute: a name may move) and syncs.
func (s *FlowService) resolveExporters() {
	cfg := s.config()
	m := map[string][]netip.Prefix{}
	for _, e := range cfg.Exporters {
		if e.Disabled {
			continue
		}
		if _, err := netip.ParsePrefix(e.Address); err == nil {
			continue
		}
		if _, err := netip.ParseAddr(e.Address); err == nil {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		ips, _ := net.DefaultResolver.LookupNetIP(ctx, "ip", e.Address)
		cancel()
		var ps []netip.Prefix
		for _, a := range ips {
			a = a.Unmap()
			ps = append(ps, netip.PrefixFrom(a, a.BitLen()))
		}
		if len(ps) == 0 { // a lookup that failed keeps what the name resolved to before
			s.expMu.RLock()
			ps = s.expDNS[strings.ToLower(e.Address)]
			s.expMu.RUnlock()
		}
		m[strings.ToLower(e.Address)] = ps
	}
	s.expMu.Lock()
	s.expDNS = m
	s.expMu.Unlock()
	s.syncExporters()
}

// exporterName is the name of the entry whose address or network holds a ("" when none does; the narrowest network wins).
func (s *FlowService) exporterName(a netip.Addr) string {
	s.expMu.RLock()
	defer s.expMu.RUnlock()
	best, bits := "", -1
	for _, n := range s.ExpNets {
		if n.P.Contains(a) && n.P.Bits() > bits {
			best, bits = n.Name, n.P.Bits()
		}
	}
	return best
}

// exporterLabel is what a row calls exporter a: the entry's name when the entry stands for that one address, "" when the entry is a
// network (a name such as "any" or "branches" is shared by every exporter in it and would make them all look the same).
func (s *FlowService) exporterLabel(a netip.Addr) string {
	s.expMu.RLock()
	defer s.expMu.RUnlock()
	best, bits := "", -1
	for _, n := range s.ExpNets {
		if n.P.Contains(a) && n.P.Bits() > bits {
			best, bits = n.Name, n.P.Bits()
		}
	}
	if bits != a.BitLen() {
		return ""
	}
	return best
}

// exporterPrefixes finds the addresses of an entry by its name (case ignored).
func (s *FlowService) exporterPrefixes(name string) []netip.Prefix {
	s.expMu.RLock()
	defer s.expMu.RUnlock()
	var out []netip.Prefix
	for _, n := range s.ExpNets {
		if strings.EqualFold(n.Name, name) {
			out = append(out, n.P)
		}
	}
	return out
}

// Exporters lists what this node has heard from.
func (s *FlowService) Exporters() []FlowExporterInfo {
	node, naddr := core.SelfHost(), ""
	if s.cl != nil && s.cl.Enabled() {
		naddr = s.cl.Node.Snapshot().SelfAddr
	}
	var dc *core.DaemonConfig
	if s.sup != nil {
		dc = s.sup.Config()
	}
	gws := newFlowGatewayMap(dc, core.LocalNodeID())
	s.mu.Lock()
	out := make([]FlowExporterInfo, 0, len(s.exporters))
	for a, e := range s.exporters {
		info := FlowExporterInfo{Addr: a.String(), Format: e.Format, First: e.First.Unix(), Last: e.Last.Unix(), Datagrams: e.Datagrams, Records: e.Records, Node: node, NodeAddr: naddr, Gateways: []int{}}
		seen, gw := map[netip.Addr]bool{}, map[int]bool{}
		for d, t := range e.To {
			if time.Since(t) >= 15*time.Minute {
				continue
			}
			if !seen[d.Addr] {
				seen[d.Addr] = true
				info.To = append(info.To, d.Addr.String())
			}
			for _, id := range gws.of(a, d) {
				gw[id] = true
			}
		}
		sort.Strings(info.To)
		for id := range gw {
			info.Gateways = append(info.Gateways, id)
		}
		sort.Ints(info.Gateways)
		out = append(out, info)
	}
	s.mu.Unlock()
	var unknown []netip.Addr
	for i := range out {
		a, _ := netip.ParseAddr(out[i].Addr)
		if name, known := s.peekName(a); known {
			out[i].Host, out[i].RDNS = hostPart(name), name
		} else {
			unknown = append(unknown, a)
		}
		out[i].Name = s.exporterName(a)
		out[i].Rate = s.Tmpls.rateAny(a)
	}
	if len(unknown) > 0 && s.Dns != nil && s.dnsBusy.CompareAndSwap(false, true) {
		go func() { // the names are looked up in the background; the next call has them
			defer s.dnsBusy.Store(false)
			s.Dns.names(unknown, 8*time.Second)
		}()
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Addr < out[j].Addr })
	return out
}

// hostPart is the first label of a name: sw1 for sw1.example.com.
func hostPart(name string) string {
	name = strings.TrimSuffix(strings.TrimSpace(name), ".")
	if i := strings.IndexByte(name, '.'); i > 0 {
		return name[:i]
	}
	return name
}

// FlowNodeStatus is the state of one node's collector.
type FlowNodeStatus struct {
	Node       string   `json:"node"`
	Enabled    bool     `json:"enabled"`
	Listening  []string `json:"listening"`
	Failed     []string `json:"failed,omitempty"`
	Dir        string   `json:"dir,omitempty"`         // where the rollups are kept (empty: memory only)
	DefaultDir string   `json:"default_dir,omitempty"` // where they are kept when flow_dir is not set (the state directory's flow folder)
	DirError   string   `json:"dir_error,omitempty"`   // why they are not
	DirBytes   uint64   `json:"dir_bytes,omitempty"`   // what the folder holds now
	DirCap     uint64   `json:"dir_cap_bytes,omitempty"`
	CapRemoved uint64   `json:"cap_removed_files,omitempty"` // files deleted (oldest first) to stay within the cap
	MemBytes   uint64   `json:"mem_bytes_estimate,omitempty"`
	MemCap     uint64   `json:"mem_cap_bytes,omitempty"`
	MemDropped uint64   `json:"mem_dropped_buckets,omitempty"` // buckets dropped (oldest first) to stay within the memory cap
	Datagrams  uint64   `json:"datagrams"`
	Records    uint64   `json:"records"`
	Bytes      uint64   `json:"datagram_bytes"`
	Bad        uint64   `json:"bad_packets"`
	NoTemplate uint64   `json:"no_template"`
	Refused    uint64   `json:"refused"`
	Overflow   uint64   `json:"overflow"`
	MinuteBkts int      `json:"minute_buckets"`
	HourBkts   int      `json:"hour_buckets"`
	Keys       int      `json:"keys"`
	Templates  int      `json:"templates"`
	Oldest     int64    `json:"oldest,omitempty"` // time of the oldest bucket this node holds (range=all starts at the oldest of all nodes)
}

func (s *FlowService) Status() FlowNodeStatus {
	cfg := s.config()
	st := FlowNodeStatus{Node: core.SelfHost(), Enabled: cfg.On(), Listening: []string{}, Oldest: s.Store.oldest()}
	s.mu.Lock()
	for k := range s.ls {
		st.Listening = append(st.Listening, "udp "+net.JoinHostPort(k.addr.String(), strconv.Itoa(k.port)))
	}
	for k, why := range s.failed {
		st.Failed = append(st.Failed, net.JoinHostPort(k.addr.String(), strconv.Itoa(k.port))+": "+why)
	}
	s.mu.Unlock()
	sort.Strings(st.Listening)
	sort.Strings(st.Failed)
	st.Datagrams, st.Records, st.Bytes = flowStats.datagrams.Load(), flowStats.records.Load(), flowStats.bytes.Load()
	st.Bad, st.NoTemplate, st.Refused, st.Overflow = flowStats.badPackets.Load(), flowStats.noTemplate.Load(), flowStats.refused.Load(), flowStats.overflow.Load()
	s.Store.mu.RLock()
	st.Dir, st.DirError, st.DirBytes, st.DirCap, st.CapRemoved = s.Store.dir, s.Store.dirErr, s.Store.dirBytes, s.Store.capBytes, s.Store.capped
	st.MemBytes, st.MemCap, st.MemDropped = s.Store.memBytes, s.Store.memCap, s.Store.memDropped
	s.Store.mu.RUnlock()
	if s.stateDir != "" {
		st.DefaultDir = filepath.Join(s.stateDir, "flow")
	}
	st.MinuteBkts, st.HourBkts, st.Keys = s.Store.Keys()
	ts, _ := s.Tmpls.Snapshot()
	st.Templates = len(ts)
	return st
}

func (s *FlowService) peekName(a netip.Addr) (string, bool) {
	if s.Dns == nil {
		return "", false
	}
	return s.Dns.peek(a)
}
