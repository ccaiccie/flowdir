package flow

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"flowdir/internal/core"
)

// The flow reports: /api/flow/{report,exporters,status}, and the MCP tools on top of them (flow_top, flow_timeseries,
// flow_exporters, flow_status).  A report is asked of any node; it fans out (flow_cluster.go) and comes back with names put
// to the numbers: the name an exporter was given on Configure ▸ Exporters, the DNS name of a host, the service a port is.

// freebindControlUDP is freebindControl for UDP sockets.
func freebindControlUDP(network, address string, c syscall.RawConn) error {
	var serr error
	err := c.Control(func(fd uintptr) {
		if network == "udp6" {
			serr = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_IPV6, core.SoIPv6Freebind, 1)
		} else {
			serr = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_IP, core.SoIPFreebind, 1)
		}
	})
	if err != nil {
		return err
	}
	return serr
}

var flowProtoNames = core.FlowProtoNames

var flowServiceNames = map[uint16]string{
	20: "ftp-data", 21: "ftp", 22: "ssh", 23: "telnet", 25: "smtp", 53: "dns", 67: "dhcp", 68: "dhcp", 69: "tftp", 80: "http", 88: "kerberos",
	110: "pop3", 123: "ntp", 135: "msrpc", 137: "netbios", 138: "netbios", 139: "netbios", 143: "imap", 161: "snmp", 162: "snmptrap", 179: "bgp",
	389: "ldap", 443: "https", 445: "smb", 465: "smtps", 500: "ike", 514: "syslog", 515: "lpd", 587: "submission", 636: "ldaps", 853: "dns-tls",
	873: "rsync", 993: "imaps", 995: "pop3s", 1194: "openvpn", 1433: "mssql", 1521: "oracle", 1701: "l2tp", 1723: "pptp", 1812: "radius", 1813: "radius-acct",
	2049: "nfs", 3128: "squid", 3306: "mysql", 3389: "rdp", 4500: "ipsec-nat", 4789: "vxlan", 5060: "sip", 5061: "sips", 5432: "postgres", 5601: "kibana",
	5671: "amqps", 5672: "amqp", 5900: "vnc", 6379: "redis", 6443: "kube-api", 6343: "sflow", 8080: "http-alt", 8443: "https-alt", 9092: "kafka",
	9200: "elasticsearch", 9100: "jetdirect", 11211: "memcached", 27017: "mongodb", 2055: "netflow", 4739: "ipfix", 51820: "wireguard",
}

func flowProtoName(p uint8) string {
	if n, ok := flowProtoNames[p]; ok {
		return n
	}
	return strconv.Itoa(int(p))
}

// flowServiceName is what a protocol and port are called: the owner's name, else the well-known one (TCP and UDP), else "".
func flowServiceName(own map[string]string, proto uint8, port uint16) string {
	if n := own[flowProtoName(proto)+"/"+strconv.Itoa(int(port))]; n != "" {
		return n
	}
	if proto == 6 || proto == 17 {
		return flowServiceNames[port]
	}
	return ""
}

// BuiltinServiceName is the well-known name of a service, "" when it has none.
func BuiltinServiceName(proto uint8, port uint16) string { return flowServiceName(nil, proto, port) }

// ── reverse DNS ──────────────────────────────────────────────────────────────────────────────────────────────────

type flowDNS struct {
	mu sync.Mutex
	m  map[netip.Addr]dnsEnt
}

type dnsEnt struct {
	name string
	at   time.Time
	ttl  time.Duration // how long this answer stands: dnsTTL for a name or a definite "no name", dnsRetry for a failed lookup
}

const (
	dnsTTL   = 30 * time.Minute
	dnsRetry = time.Minute // a lookup that timed out or failed is tried again after this, not remembered as "no name" for 30 minutes
	dnsEach  = 2 * time.Second
)

func (e dnsEnt) fresh() bool {
	ttl := e.ttl
	if ttl == 0 {
		ttl = dnsTTL
	}
	return time.Since(e.at) < ttl
}

func NewFlowDNS() *flowDNS { return &flowDNS{m: map[netip.Addr]dnsEnt{}} }

// peek is what is known of an address without asking anyone: its name (empty when it has none or is not known), and whether it is known.
func (d *flowDNS) peek(a netip.Addr) (string, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	e, ok := d.m[a]
	return e.name, ok && e.fresh()
}

// names looks addresses up, a few at a time, within the budget; what is not answered in time is left out (and tried again next time).
func (d *flowDNS) names(addrs []netip.Addr, budget time.Duration) map[netip.Addr]string {
	out := map[netip.Addr]string{}
	var todo []netip.Addr
	d.mu.Lock()
	for _, a := range addrs {
		if !a.IsValid() {
			continue
		}
		if e, ok := d.m[a]; ok && e.fresh() {
			if e.name != "" {
				out[a] = e.name
			}
			continue
		}
		todo = append(todo, a)
	}
	d.mu.Unlock()
	if len(todo) == 0 {
		return out
	}
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	sem := make(chan struct{}, 16)
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, a := range todo {
		wg.Add(1)
		sem <- struct{}{}
		go func(a netip.Addr) {
			defer wg.Done()
			defer func() { <-sem }()
			lctx, lc := context.WithTimeout(ctx, dnsEach)
			defer lc()
			names, err := core.ReverseNames(lctx, a.String())
			name, ttl := "", dnsTTL
			if err == nil && len(names) > 0 {
				name = strings.TrimSuffix(names[0], ".")
			} else if err != nil {
				var de *net.DNSError
				if !errors.As(err, &de) || !de.IsNotFound {
					ttl = dnsRetry // a timeout or a server failure is not an answer
				}
			}
			if err != nil && ctx.Err() != nil {
				return // out of time: not an answer
			}
			d.mu.Lock()
			if len(d.m) > 20000 {
				d.m = map[netip.Addr]dnsEnt{}
			}
			d.m[a] = dnsEnt{name, time.Now(), ttl}
			d.mu.Unlock()
			if name != "" {
				mu.Lock()
				out[a] = name
				mu.Unlock()
			}
		}(a)
	}
	wg.Wait()
	return out
}

// ── request parsing ──────────────────────────────────────────────────────────────────────────────────────────────

func parseFlowDuration(s string) (time.Duration, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return time.Hour, nil
	}
	mult := map[byte]time.Duration{'m': time.Minute, 'h': time.Hour, 'd': 24 * time.Hour, 'w': 7 * 24 * time.Hour, 'y': 365 * 24 * time.Hour}
	if m, ok := mult[s[len(s)-1]]; ok {
		n, err := strconv.Atoi(s[:len(s)-1])
		if err != nil || n <= 0 {
			return 0, fmt.Errorf("%q: use 15m, 1h, 1d, 7d, 1y or all", s)
		}
		return time.Duration(n) * m, nil
	}
	return 0, fmt.Errorf("%q: use 15m, 1h, 1d, 7d, 1y or all", s)
}

func parseFlowTime(s string) (int64, error) {
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return 0, fmt.Errorf("time %q: unix seconds or RFC 3339", s)
	}
	return t.Unix(), nil
}

func (s *FlowService) prefixes(list string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, e := range core.SplitList(list) {
		if p, err := netip.ParsePrefix(e); err == nil {
			out = append(out, p.Masked())
			continue
		}
		if a, err := netip.ParseAddr(e); err == nil {
			a = a.Unmap()
			out = append(out, netip.PrefixFrom(a, a.BitLen()))
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", e)
		cancel()
		if err != nil || len(ips) == 0 {
			return nil, fmt.Errorf("%q is not an address, a network or a name that resolves", e)
		}
		for _, a := range ips {
			a = a.Unmap()
			out = append(out, netip.PrefixFrom(a, a.BitLen()))
		}
	}
	return out, nil
}

// namedPortExpr is port= when one of its values is a name of the owner's own (settings.flow.services): that name means its
// protocol and port, not the port alone.  nil when no value is one.  The tree is what travels to the other nodes, so they need not
// know the names.
func (s *FlowService) namedPortExpr(val string) (*FlowExpr, error) {
	own := s.config().Services
	var kids []*FlowExpr
	var rest []string
	for _, e := range core.SplitList(val) {
		found := false
		for _, x := range own {
			if !strings.EqualFold(x.Name, e) {
				continue
			}
			proto, port, _, err := core.ParseFlowService(x.Service)
			if err != nil {
				continue
			}
			found = true
			kids = append(kids, &FlowExpr{Op: "term", Term: &FlowFilter{Ports: []uint16{port}, Protos: []uint8{proto}}})
		}
		// a number, or a built-in name (also when the owner uses the same name for another service)
		if _, err := parseFlowPorts(e); err == nil || !found {
			rest = append(rest, e)
		}
	}
	if len(kids) == 0 {
		return nil, nil
	}
	if len(rest) > 0 {
		ports, err := parseFlowPorts(strings.Join(rest, ","))
		if err != nil {
			return nil, err
		}
		kids = append(kids, &FlowExpr{Op: "term", Term: &FlowFilter{Ports: ports}})
	}
	if len(kids) == 1 {
		return kids[0], nil
	}
	return &FlowExpr{Op: "or", Kids: kids}, nil
}

func parseFlowPorts(list string) ([]uint16, error) {
	var out []uint16
	for _, e := range core.SplitList(list) {
		if n, err := strconv.Atoi(e); err == nil && n >= 0 && n <= 65535 {
			out = append(out, uint16(n))
			continue
		}
		found := false
		for p, name := range flowServiceNames {
			if strings.EqualFold(name, e) {
				out = append(out, p)
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("port %q: a number or a service name", e)
		}
	}
	return out, nil
}

func parseFlowProtos(list string) ([]uint8, error) {
	var out []uint8
	for _, e := range core.SplitList(list) {
		if n, err := strconv.Atoi(e); err == nil && n >= 0 && n <= 255 {
			out = append(out, uint8(n))
			continue
		}
		found := false
		for p, name := range flowProtoNames {
			if strings.EqualFold(name, e) {
				out = append(out, p)
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("protocol %q: tcp, udp, icmp, ... or a number", e)
		}
	}
	return out, nil
}

func parseUint32s(list string) ([]uint32, error) {
	var out []uint32
	for _, e := range core.SplitList(list) {
		e = strings.TrimPrefix(strings.ToUpper(e), "AS")
		n, err := strconv.ParseUint(e, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("%q is not a number", e)
		}
		out = append(out, uint32(n))
	}
	return out, nil
}

// parseFlowQuery turns the parameters of a request into a query.
var flowFilterKeys = []string{"exporter", "host", "src", "dst", "port", "proto", "interface", "as", "node", "vni", "vtep"}

// exporterTerm reads exporter=: an exporter's name, an address or a network, several separated by commas.
func (s *FlowService) exporterTerm(val string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, e := range core.SplitList(val) {
		if p, err := netip.ParsePrefix(e); err == nil {
			out = append(out, p.Masked())
			continue
		}
		if a, err := netip.ParseAddr(e); err == nil {
			a = a.Unmap()
			out = append(out, netip.PrefixFrom(a, a.BitLen()))
			continue
		}
		ps := s.exporterPrefixes(e)
		if len(ps) == 0 {
			return nil, fmt.Errorf("exporter %q: not the name of an exporter, an address or a network", e)
		}
		out = append(out, ps...)
	}
	return out, nil
}

// prefixesGlobs is prefixes for a list that may hold wildcards: 10.1.1.* becomes a prefix, the others (*.cox.net) stay patterns.
func (s *FlowService) prefixesGlobs(list string) ([]netip.Prefix, []string, error) {
	plain, ps, globs := splitGlobs(core.SplitList(list))
	if len(plain) > 0 {
		more, err := s.prefixes(strings.Join(plain, ","))
		if err != nil {
			return nil, nil, err
		}
		ps = append(ps, more...)
	}
	return ps, globs, nil
}

// filterTerm adds one filter, key=value, to f: the values (separated by commas) are alternatives.
func (s *FlowService) filterTerm(f *FlowFilter, key, val string) error {
	var err error
	switch key {
	case "exporter":
		ps, perr := s.exporterTerm(val)
		if perr != nil {
			return perr
		}
		f.Exporters = append(f.Exporters, ps...)
	case "host":
		f.Hosts, f.HostGlobs, err = s.prefixesGlobs(val)
	case "src":
		f.Src, f.SrcGlobs, err = s.prefixesGlobs(val)
	case "dst":
		f.Dst, f.DstGlobs, err = s.prefixesGlobs(val)
	case "port":
		f.Ports, err = parseFlowPorts(val)
	case "proto":
		f.Protos, err = parseFlowProtos(val)
	case "interface":
		f.Ifs, err = parseUint32s(val)
	case "as":
		f.AS, err = parseUint32s(val)
	case "node":
		f.Nodes, err = parseFlowNodes(val)
	case "vni":
		f.VNIs, f.AnyVNI, err = parseFlowVNIs(val)
	case "vtep":
		f.Vteps, err = s.prefixes(val)
	default:
		return fmt.Errorf("%s: not a filter (%s)", key, strings.Join(flowFilterKeys, ", "))
	}
	return err
}

// parseFlowExpr reads a filter with AND, OR and NOT: terms are name=value (host=10.0.0.5, port=443,53, exporter=sw1; several values
// are alternatives), a bare number is a port, anything else bare (address, prefix, name) is a host; ! or NOT in front of a term or a bracket negates it; AND binds tighter
// than OR; two terms side by side are joined by AND; brackets group.  host, src and dst take wildcards: 10.1.1.* (a prefix), *.cox.net (a name).  "host=10.0.0.5 AND !port=53", "(src=10.1.0.0/16 OR dst=10.1.0.0/16) port=443".
func (s *FlowService) parseFlowExpr(text string) (*FlowExpr, error) {
	var toks []string
	for i := 0; i < len(text); {
		c := text[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n':
			i++
		case c == '(' || c == ')' || c == '!':
			toks = append(toks, string(c))
			i++
		default:
			j := i
			for j < len(text) && !strings.ContainsRune(" \t\n()", rune(text[j])) {
				j++
			}
			toks = append(toks, text[i:j])
			i = j
		}
	}
	pos := 0
	peek := func() string {
		if pos < len(toks) {
			return toks[pos]
		}
		return ""
	}
	isOp := func(t, w string) bool {
		return strings.EqualFold(t, w) || (w == "and" && t == "&&") || (w == "or" && t == "||")
	}
	var parseOr func(depth int) (*FlowExpr, error)
	var parseNot func(depth int) (*FlowExpr, error)
	parseNot = func(depth int) (*FlowExpr, error) {
		if depth > maxExprDepth {
			return nil, fmt.Errorf("filter: too deeply nested")
		}
		t := peek()
		switch {
		case t == "":
			return nil, fmt.Errorf("filter: a term is missing at the end")
		case t == "!" || isOp(t, "not"):
			pos++
			k, err := parseNot(depth + 1)
			if err != nil {
				return nil, err
			}
			return &FlowExpr{Op: "not", Kids: []*FlowExpr{k}}, nil
		case t == "(":
			pos++
			e, err := parseOr(depth + 1)
			if err != nil {
				return nil, err
			}
			if peek() != ")" {
				return nil, fmt.Errorf("filter: a ) is missing")
			}
			pos++
			return e, nil
		case t == ")" || isOp(t, "and") || isOp(t, "or"):
			return nil, fmt.Errorf("filter: a term is missing before %q", t)
		}
		pos++
		key, val, ok := strings.Cut(t, "=")
		if !ok && strings.Trim(t, "0123456789,") == "" {
			// only digits (and commas): a port
			for _, e := range core.SplitList(t) {
				if n, err := strconv.Atoi(e); err != nil || n < 0 || n > 65535 {
					return nil, fmt.Errorf("filter: %q is not a port (0-65535)", e)
				}
			}
			key, val = "port", t
		} else if !ok {
			if !strings.Contains(t, "*") {
				if _, err := s.prefixes(t); err != nil {
					return nil, fmt.Errorf("filter: %q is not name=value, a number (a port) or an address", t)
				}
			}
			key, val = "host", t
		}
		if strings.EqualFold(key, "port") {
			e, err := s.namedPortExpr(val)
			if err != nil {
				return nil, fmt.Errorf("filter: %v", err)
			}
			if e != nil {
				return e, nil
			}
		}
		var f FlowFilter
		if err := s.filterTerm(&f, strings.ToLower(key), val); err != nil {
			return nil, fmt.Errorf("filter: %v", err)
		}
		if f.empty() {
			return nil, fmt.Errorf("filter: %q has no value", t)
		}
		return &FlowExpr{Op: "term", Term: &f}, nil
	}
	parseAnd := func(depth int) (*FlowExpr, error) {
		first, err := parseNot(depth)
		if err != nil {
			return nil, err
		}
		kids := []*FlowExpr{first}
		for {
			t := peek()
			if isOp(t, "and") {
				pos++
			} else if t == "" || t == ")" || isOp(t, "or") {
				break
			}
			k, err := parseNot(depth)
			if err != nil {
				return nil, err
			}
			kids = append(kids, k)
		}
		if len(kids) == 1 {
			return first, nil
		}
		return &FlowExpr{Op: "and", Kids: kids}, nil
	}
	parseOr = func(depth int) (*FlowExpr, error) {
		first, err := parseAnd(depth)
		if err != nil {
			return nil, err
		}
		kids := []*FlowExpr{first}
		for isOp(peek(), "or") {
			pos++
			k, err := parseAnd(depth)
			if err != nil {
				return nil, err
			}
			kids = append(kids, k)
		}
		if len(kids) == 1 {
			return first, nil
		}
		return &FlowExpr{Op: "or", Kids: kids}, nil
	}
	e, err := parseOr(0)
	if err != nil {
		return nil, err
	}
	if pos < len(toks) {
		return nil, fmt.Errorf("filter: unexpected %q", toks[pos])
	}
	return e, nil
}

func (s *FlowService) ParseFlowQuery(v url.Values, series bool) (FlowQuery, error) {
	q := FlowQuery{By: v.Get("by"), Metric: v.Get("metric")}
	if q.By == "" && !series {
		q.By = "conversation"
	}
	q.Limit, _ = strconv.Atoi(v.Get("limit"))
	fc := s.config()
	q.NoDedupe = !fc.DedupeOrDefault()
	switch strings.ToLower(v.Get("dedupe")) {
	case "":
	case "on", "1", "true", "yes":
		q.NoDedupe = false
	case "off", "0", "false", "no":
		q.NoDedupe = true
	default:
		return q, fmt.Errorf("dedupe: on or off")
	}
	now := time.Now()
	if v.Get("from") != "" || v.Get("to") != "" {
		var err error
		q.To = now.Unix()/60*60 + 60
		if v.Get("to") != "" {
			if q.To, err = parseFlowTime(v.Get("to")); err != nil {
				return q, err
			}
		}
		if v.Get("from") == "" {
			return q, fmt.Errorf("from: needed with to")
		}
		if q.From, err = parseFlowTime(v.Get("from")); err != nil {
			return q, err
		}
	} else {
		q.To = now.Unix()/60*60 + 60
		if strings.EqualFold(strings.TrimSpace(v.Get("range")), "all") { // as far back as the data of any node goes
			q.From = s.oldestAll()
			if q.From == 0 || q.To-q.From < 3600 {
				q.From = q.To - 3600
			}
		} else {
			d, err := parseFlowDuration(v.Get("range"))
			if err != nil {
				return q, err
			}
			q.From = q.To - int64(d/time.Second)
		}
	}
	if series {
		if st := v.Get("step"); st != "" {
			d, err := parseFlowDuration(st)
			if err != nil {
				return q, err
			}
			q.Step = int(d / time.Second)
		} else { // about 60 points
			q.Step = int((q.To-q.From)/60/60) * 60
			if q.Step < 60 {
				q.Step = 60
			}
		}
	}
	f := &q.Filter
	var named []*FlowExpr
	for _, key := range flowFilterKeys {
		if val := v.Get(key); val != "" {
			if key == "port" {
				e, err := s.namedPortExpr(val)
				if err != nil {
					return q, err
				}
				if e != nil {
					named = append(named, e)
					continue
				}
			}
			if err := s.filterTerm(f, key, val); err != nil {
				return q, err
			}
		}
	}
	if x := strings.TrimSpace(v.Get("filter")); x != "" {
		e, err := s.parseFlowExpr(x)
		if err != nil {
			return q, err
		}
		f.Expr = e
	}
	if len(named) > 0 {
		if f.Expr != nil {
			named = append(named, f.Expr)
		}
		f.Expr = named[0]
		if len(named) > 1 {
			f.Expr = &FlowExpr{Op: "and", Kids: named}
		}
	}
	liftVXLAN(f)
	return q, q.Validate()
}

// parseFlowVNIs reads vni=: VNI numbers (0 to 16777215), "none" for flows that are not VXLAN, "any" or * for every VXLAN flow;
// commas make alternatives.  The numbers come back in the key's form (VNI plus one).
func parseFlowVNIs(list string) ([]uint32, bool, error) {
	var out []uint32
	anyVNI := false
	for _, e := range core.SplitList(list) {
		switch strings.ToLower(e) {
		case "any", "*":
			anyVNI = true
			continue
		case "none":
			out = append(out, 0)
			continue
		}
		n, err := strconv.ParseUint(e, 10, 32)
		if err != nil || n > 0xffffff {
			return nil, false, fmt.Errorf("vni %q: a VNI (0 to 16777215), none or any", e)
		}
		out = append(out, uint32(n)+1)
	}
	if anyVNI && len(out) > 0 {
		return nil, false, fmt.Errorf("vni: any cannot be mixed with numbers or none")
	}
	return out, anyVNI, nil
}

// liftVXLAN moves the VXLAN lists from the top of a filter into its expression, ANDed with what is there: a node older than v66
// ignores lists it does not know (it would count everything), but refuses a term that is empty to it.
func liftVXLAN(f *FlowFilter) {
	if len(f.VNIs) == 0 && !f.AnyVNI && len(f.Vteps) == 0 {
		return
	}
	t := &FlowExpr{Op: "term", Term: &FlowFilter{VNIs: f.VNIs, AnyVNI: f.AnyVNI, Vteps: f.Vteps}}
	f.VNIs, f.AnyVNI, f.Vteps = nil, false, nil
	if f.Expr == nil {
		f.Expr = t
		return
	}
	f.Expr = &FlowExpr{Op: "and", Kids: []*FlowExpr{f.Expr, t}}
}

// ── answers for people ───────────────────────────────────────────────────────────────────────────────────────────

// flowAddrDims are the fields of a row that hold an address a DNS name is looked up for.
var flowAddrDims = []string{"src", "dst", "host", "a", "b", "vtep_a", "vtep_b"}

// dress puts names, shares and rates to the rows of a merged answer.
func (s *FlowService) dress(a *FlowAnswer, q FlowQuery) {
	secs := float64(q.To - q.From)
	var addrs []netip.Addr
	for _, r := range a.Rows {
		for _, k := range flowAddrDims {
			if x, err := netip.ParseAddr(r.Key[k]); err == nil {
				addrs = append(addrs, x)
			}
		}
		if x, err := netip.ParseAddr(r.Key["exporter"]); err == nil && s.exporterLabel(x) == "" {
			addrs = append(addrs, x) // an exporter that a network entry let in is named by its DNS name
		}
	}
	dns := s.Dns.names(addrs, 1500*time.Millisecond)
	totalM := metricOfRow(a.Total, q.Metric)
	own := map[string]string{}
	for _, x := range s.config().Services {
		own[x.Service] = x.Name
	}
	for i := range a.Rows {
		r := &a.Rows[i]
		names := map[string]string{}
		for _, k := range flowAddrDims {
			if x, err := netip.ParseAddr(r.Key[k]); err == nil {
				if n := dns[x]; n != "" {
					names[k] = n
				}
			}
		}
		if e, ok := r.Key["exporter"]; ok {
			if x, err := netip.ParseAddr(e); err == nil {
				// an entry for this one address names it; one for a network ("any", "branches") would give every exporter in it
				// the same name, so those are named by their DNS name, or not at all (the address shows)
				if n := s.exporterLabel(x); n != "" {
					names["exporter"] = n
				} else if n := dns[x]; n != "" {
					names["exporter"] = n
				}
			}
		}
		if e, ok := r.Key["exporter"]; ok {
			if ix, ok := r.Key["ifindex"]; ok {
				if x, err := netip.ParseAddr(e); err == nil {
					if n, err := strconv.ParseUint(ix, 10, 32); err == nil {
						if nm := s.Tmpls.ifName(x, uint32(n)); nm != "" {
							names["interface"] = nm
						}
					}
				}
			}
		}
		if p, ok := r.Key["proto"]; ok {
			n64, perr := strconv.ParseUint(p, 10, 8) // out of range or not a number: no name
			if perr == nil {
				names["proto"] = flowProtoName(uint8(n64))
			}
			if pt, ok := r.Key["port"]; ok && perr == nil {
				if pn, err := strconv.ParseUint(pt, 10, 16); err == nil {
					if svc := flowServiceName(own, uint8(n64), uint16(pn)); svc != "" {
						names["port"] = svc
					}
				}
			}
		}
		if len(names) > 0 {
			r.Names = names
		}
		if totalM > 0 {
			r.Share = float64(int(float64(metricOfRow(*r, q.Metric))/float64(totalM)*10000)) / 100
		}
		if secs > 0 {
			r.Bps = float64(int(float64(r.Bytes)*8/secs*10)) / 10
		}
	}
	if secs > 0 {
		a.Total.Bps = float64(int(float64(a.Total.Bytes)*8/secs*10)) / 10
	}
}

type FlowReply struct {
	From       int64        `json:"from"`
	To         int64        `json:"to"`
	By         string       `json:"by,omitempty"`
	Metric     string       `json:"metric"`
	Nodes      int          `json:"nodes"`
	NodeErrors []NodeError  `json:"node_errors,omitempty"`
	NodeMs     []NodeTime   `json:"node_ms,omitempty"` // how long each node took, slowest first (more than one node)
	Total      FlowRow      `json:"total"`
	Other      *FlowRow     `json:"other,omitempty"`
	Rows       []FlowRow    `json:"rows,omitempty"`
	Series     []FlowSeries `json:"series,omitempty"`
	Step       int          `json:"step_sec,omitempty"`
	Approx     bool         `json:"approximate,omitempty"`
	Cut        bool         `json:"lists_cut,omitempty"`
	DedupeCut  bool         `json:"dedupe_cut,omitempty"`
	Deduped    bool         `json:"deduplicated,omitempty"` // a flow several exporters reported is counted once (dedupe=off adds them)
	Resolution string       `json:"resolution,omitempty"`
	Note       string       `json:"note,omitempty"`
}

// ── MCP tools ────────────────────────────────────────────────────────────────────────────────────────────────────

var FlowReportProps = []core.McpProp{
	{Name: "range", Typ: "string", Desc: "How far back: 15m, 1h (default), 6h, 1d, 7d, 30d, 90d, 1y, or all (as far back as the data goes: the disk cap decides).  Or give from and to (unix seconds or RFC 3339)."},
	{Name: "from", Typ: "string", Desc: "Start of the range (instead of range)."},
	{Name: "to", Typ: "string", Desc: "End of the range, default now."},
	{Name: "metric", Typ: "string", Desc: "What to rank by: bytes (default), packets or flows.", Enum: []string{"bytes", "packets", "flows"}},
	{Name: "limit", Typ: "integer", Desc: "How many rows, default 20, at most 1000."},
	{Name: "exporter", Typ: "string", Desc: "Only flows seen by these exporters: exporter names (as on Configure ▸ Exporters), addresses or networks, comma separated."},
	{Name: "host", Typ: "string", Desc: "Only flows to or from these hosts: addresses, networks (10.1.0.0/16) or names, comma separated."},
	{Name: "src", Typ: "string", Desc: "Only flows from these hosts or networks."},
	{Name: "dst", Typ: "string", Desc: "Only flows to these hosts or networks."},
	{Name: "port", Typ: "string", Desc: "Only this service port (either side): a number or a name (https, dns, ssh, or one defined in Settings)."},
	{Name: "proto", Typ: "string", Desc: "Only this protocol: tcp, udp, icmp, gre, esp, ospf ... or a number."},
	{Name: "interface", Typ: "string", Desc: "Only flows in or out of this interface index (ifIndex), usually together with exporter."},
	{Name: "as", Typ: "string", Desc: "Only flows from or to this AS number."},
	{Name: "node", Typ: "string", Desc: "Only flows this cluster node received: its name or cluster address, * wildcards (flow2, flow*), comma separated."},
	{Name: "vni", Typ: "string", Desc: "Only VXLAN flows of these VNIs (comma separated), none for flows that are not VXLAN, any for every VXLAN flow."},
	{Name: "vtep", Typ: "string", Desc: "Only VXLAN flows through a tunnel with this endpoint (VTEP): addresses or networks."},
	{Name: "filter", Typ: "string", Desc: "Wildcards work in host, src and dst: 10.1.1.* (a /24), 10.1.*.* (a /16), *.example.com (DNS names). A filter with AND, OR, NOT (or !) and brackets, added to the filters above: terms are name=value (exporter, host, src, dst, port, proto, interface, as, node, vni, vtep; commas make alternatives; a bare number is a port, any other bare word a host). Example: (src=10.1.0.0/16 OR dst=10.1.0.0/16) AND port=443 AND !host=10.1.1.1."},
	{Name: "dedupe", Typ: "string", Desc: "on or off.  A flow that several exporters report (a path of switches, a switch and a firewall) is counted once, as the exporter that saw most of it reports it; off adds every exporter's report.  Default: the setting flow.dedupe (on).  Not applied when grouping by exporter or interface.", Enum: []string{"on", "off"}},
}

// buildReply asks the cluster and puts the answer in the form the API, the MCP tools and the CLI share.
func (s *FlowService) BuildReply(ctx context.Context, q FlowQuery) FlowReply {
	a, errs, n, times := s.Report(ctx, q)
	s.dress(&a, q)
	rep := FlowReply{From: q.From, To: q.To, By: q.By, Metric: core.FirstNonEmpty(q.Metric, "bytes"), Nodes: n, NodeErrors: errs, Total: a.Total,
		Rows: a.Rows, Series: a.Series, Step: q.Step, Approx: a.Approx, Cut: a.Cut, Deduped: a.Deduped, DedupeCut: a.DedupeCut, Resolution: a.Resolved}
	if n > 1 {
		rep.NodeMs = times
	}
	if a.Other.Flows > 0 {
		o := a.Other
		rep.Other = &o
	}
	switch {
	case len(errs) > 0:
		rep.Note = fmt.Sprintf("%d of %d nodes did not answer: what they hold is missing from the totals", len(errs), n)
	case a.DedupeCut:
		rep.Note = "deduplication weighed only each node's biggest 100000 flows: smaller ones seen by exporters on different nodes may be counted twice"
	case a.Approx:
		rep.Note = "hourly rollups were used for part of the range and they keep only the biggest keys: small entries are folded into 'other'"
	case a.Total.Flows == 0:
		rep.Note = "no flows in this range (see flow_status: is anything exporting here?)"
	}
	return rep
}

// oldestAll is the time of the oldest bucket on any node of the cluster (this node's when the others cannot be asked, or are of
// a version that does not report it).
func (s *FlowService) oldestAll() int64 {
	o := s.Store.oldest()
	if s.cl == nil || len(s.otherPeers()) == 0 {
		return o
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	sts, _ := s.AllStatus(ctx)
	for _, st := range sts {
		if st.Oldest > 0 && (o == 0 || st.Oldest < o) {
			o = st.Oldest
		}
	}
	return o
}
