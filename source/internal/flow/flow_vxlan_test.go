package flow

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"encoding/json"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The wire layouts here are built by hand from RFC 7348 (VXLAN), RFC 7011 (IPFIX) and the sFlow v5 specification.

var (
	tVtepA = netip.MustParseAddr("192.0.2.11")
	tVtepB = netip.MustParseAddr("192.0.2.12")
)

// innerFrame is a tenant's frame: Ethernet (with one VLAN tag when tagged), IPv4 tHostA -> tHostB, TCP 50000 -> 443, flags PSH+ACK.
func innerFrame(tagged bool) []byte {
	var h bytes.Buffer
	h.Write(make([]byte, 12))
	if tagged {
		be16(&h, 0x8100)
		be16(&h, 100)
	}
	be16(&h, 0x0800)
	h.Write([]byte{0x45, 0x10, 0, 40, 0, 0, 0, 0, 64, 6, 0, 0})
	h.Write(tHostA.AsSlice())
	h.Write(tHostB.AsSlice())
	be16(&h, 50000)
	be16(&h, 443)
	h.Write(make([]byte, 8))
	h.WriteByte(0x50)
	h.WriteByte(0x18)
	h.Write(make([]byte, 6))
	return h.Bytes()
}

// vxlanIP is an outer IPv4 header, UDP to port dport and a VXLAN header (flags, VNI) around inner, from the IP header on.
func vxlanIP(vtepA, vtepB netip.Addr, dport uint16, flags byte, vni uint32, inner []byte) []byte {
	var h bytes.Buffer
	if vtepA.Is4() {
		h.Write([]byte{0x45, 0, 0, 0, 0, 0, 0x40, 0, 64, 17, 0, 0})
		h.Write(vtepA.AsSlice())
		h.Write(vtepB.AsSlice())
	} else {
		h.Write([]byte{0x60, 0, 0, 0, 0, 0, 17, 64})
		h.Write(vtepA.AsSlice())
		h.Write(vtepB.AsSlice())
	}
	be16(&h, 61234) // the source port a VTEP derives from the inner flow
	be16(&h, dport)
	be16(&h, uint16(8+8+len(inner)))
	be16(&h, 0)
	h.Write([]byte{flags, 0, 0, 0, byte(vni >> 16), byte(vni >> 8), byte(vni), 0})
	h.Write(inner)
	return h.Bytes()
}

func vxlanFrame(vtepA, vtepB netip.Addr, dport uint16, flags byte, vni uint32, inner []byte) []byte {
	var h bytes.Buffer
	h.Write(make([]byte, 12))
	if vtepA.Is4() {
		be16(&h, 0x0800)
	} else {
		be16(&h, 0x86dd)
	}
	h.Write(vxlanIP(vtepA, vtepB, dport, flags, vni, inner))
	return h.Bytes()
}

// sflowWith is an sFlow v5 datagram with one flow sample whose raw packet header is hdr.
func sflowWith(hdr []byte, frameLen, rate uint32) []byte {
	var rec bytes.Buffer
	be32(&rec, 1)
	be32(&rec, frameLen)
	be32(&rec, 0)
	be32(&rec, uint32(len(hdr)))
	rec.Write(hdr)
	for rec.Len()%4 != 0 {
		rec.WriteByte(0)
	}
	var smp bytes.Buffer
	for _, v := range []uint32{1, 0x11, rate, 1000, 0, 5, 6, 1, 1} {
		be32(&smp, v)
	}
	be32(&smp, uint32(rec.Len()))
	smp.Write(rec.Bytes())
	var d bytes.Buffer
	be32(&d, 5)
	be32(&d, 1)
	d.Write([]byte{192, 0, 2, 1})
	for _, v := range []uint32{0, 1, 1000, 1, 1} {
		be32(&d, v)
	}
	be32(&d, uint32(smp.Len()))
	d.Write(smp.Bytes())
	return d.Bytes()
}

func decodeOne(t *testing.T, c *flowTemplates, b []byte) FlowRec {
	t.Helper()
	recs, err := c.DecodeFlow(tExp, b, tNow)
	if err != nil || len(recs) != 1 {
		t.Fatalf("decode: %v %+v", err, recs)
	}
	return recs[0]
}

func TestVXLANSFlowInnerFlow(t *testing.T) {
	c := NewFlowTemplates()
	for _, tagged := range []bool{false, true} {
		hdr := vxlanFrame(tVtepA, tVtepB, 4789, 0x08, 5001, innerFrame(tagged))
		r := decodeOne(t, c, sflowWith(hdr, 1550, 100))
		if r.Src != tHostA || r.Dst != tHostB || r.SrcPort != 50000 || r.DstPort != 443 || r.Proto != 6 || r.TCPFlags != 0x18 || r.Tos != 0x10 {
			t.Errorf("tagged=%v: the inner flow %+v", tagged, r)
		}
		if r.VNI != 5002 || r.VtepSrc != tVtepA || r.VtepDst != tVtepB {
			t.Errorf("tagged=%v: VNI %d, VTEPs %v %v", tagged, r.VNI, r.VtepSrc, r.VtepDst)
		}
		over := uint64(14 + 20 + 8 + 8) // what the encapsulation adds: outer Ethernet, IPv4, UDP, VXLAN
		if r.Bytes != (1550-over)*100 || r.Packets != 100 || r.InIf != 5 {
			t.Errorf("tagged=%v: bytes %d packets %d (want %d)", tagged, r.Bytes, r.Packets, (1550-over)*100)
		}
	}
	// an IPv6 underlay and the Linux port
	v6a, v6b := netip.MustParseAddr("2001:db8::11"), netip.MustParseAddr("2001:db8::12")
	r := decodeOne(t, c, sflowWith(vxlanFrame(v6a, v6b, 8472, 0x08, 0, innerFrame(false)), 1570, 1))
	if r.Src != tHostA || r.VNI != 1 || r.VtepSrc != v6a || r.VtepDst != v6b || r.Bytes != 1570-(14+40+8+8) {
		t.Errorf("IPv6 underlay, VNI 0: %+v", r)
	}
}

func TestVXLANWhatIsNotDecoded(t *testing.T) {
	c := NewFlowTemplates()
	// the inner frame cut off (a short sampled header): the tunnel's own flow, with its VNI
	full := vxlanFrame(tVtepA, tVtepB, 4789, 0x08, 7000, innerFrame(false))
	r := decodeOne(t, c, sflowWith(full[:14+20+8+8+10], 1550, 1))
	if r.Src != tVtepA || r.Dst != tVtepB || r.DstPort != 4789 || r.VNI != 7001 || r.Bytes != 1550 {
		t.Errorf("cut inner frame: %+v", r)
	}
	// the I flag not set: not a valid VXLAN header, so plain UDP
	r = decodeOne(t, c, sflowWith(vxlanFrame(tVtepA, tVtepB, 4789, 0x00, 7000, innerFrame(false)), 1550, 1))
	if r.Src != tVtepA || r.VNI != 0 || r.VtepSrc.IsValid() {
		t.Errorf("no I flag: %+v", r)
	}
	// another port: plain UDP
	r = decodeOne(t, c, sflowWith(vxlanFrame(tVtepA, tVtepB, 4790, 0x08, 7000, innerFrame(false)), 1550, 1))
	if r.Src != tVtepA || r.VNI != 0 {
		t.Errorf("port 4790: %+v", r)
	}
	// VXLAN in VXLAN: one level is opened, the next is the inner flow (UDP to 4789) of the outer VNI
	inner := vxlanFrame(tHostA, tHostB, 4789, 0x08, 9, innerFrame(false))
	r = decodeOne(t, c, sflowWith(vxlanFrame(tVtepA, tVtepB, 4789, 0x08, 8, inner), 1600, 1))
	if r.Src != tHostA || r.DstPort != 4789 || r.VNI != 9 || r.VtepSrc != tVtepA {
		t.Errorf("nested: %+v", r)
	}
	// a non-IP inner frame (ARP): the tunnel, marked
	arp := append(make([]byte, 12), 0x08, 0x06)
	arp = append(arp, make([]byte, 28)...)
	r = decodeOne(t, c, sflowWith(vxlanFrame(tVtepA, tVtepB, 4789, 0x08, 42, arp), 92, 1))
	if r.Src != tVtepA || r.VNI != 43 {
		t.Errorf("ARP inside: %+v", r)
	}
}

// ipfixVXLAN is an IPFIX template (id 300) and one record of the tunnel's own flow: src/dst IPv4, ports, protocol, octets and packets,
// then the extra field (id, length; 0xFFFF variable) with value.
func ipfixVXLAN(extraID, extraLen uint16, value []byte, octets, packets uint64) []byte {
	var ts bytes.Buffer
	fields := [][2]uint16{{8, 4}, {12, 4}, {7, 2}, {11, 2}, {4, 1}, {1, 8}, {2, 8}, {extraID, extraLen}}
	be16(&ts, 2)
	be16(&ts, uint16(4+4+4*len(fields)))
	be16(&ts, 300)
	be16(&ts, uint16(len(fields)))
	for _, f := range fields {
		be16(&ts, f[0])
		be16(&ts, f[1])
	}
	var ds bytes.Buffer
	ds.Write(tVtepA.AsSlice())
	ds.Write(tVtepB.AsSlice())
	be16(&ds, 61234)
	be16(&ds, 4789)
	ds.WriteByte(17)
	binary.Write(&ds, binary.BigEndian, octets)
	binary.Write(&ds, binary.BigEndian, packets)
	if extraLen == 0xFFFF {
		ds.WriteByte(byte(len(value)))
	}
	ds.Write(value)
	var data bytes.Buffer
	be16(&data, 300)
	be16(&data, uint16(4+ds.Len()))
	data.Write(ds.Bytes())
	return ipfixMessage(ts.Bytes(), data.Bytes())
}

func TestVXLANIPFIXSections(t *testing.T) {
	c := NewFlowTemplates()
	// dataLinkFrameSection (315): the record is the tunnel; it becomes the flow inside, and the 10 packets lose 20+8+8+14 bytes each
	frame := vxlanFrame(tVtepA, tVtepB, 4789, 0x08, 5001, innerFrame(false))
	r := decodeOne(t, c, ipfixVXLAN(315, 0xFFFF, frame, 1500, 10))
	if r.Src != tHostA || r.Dst != tHostB || r.DstPort != 443 || r.Proto != 6 || r.VNI != 5002 || r.VtepSrc != tVtepA || r.VtepDst != tVtepB {
		t.Errorf("frame section: %+v", r)
	}
	if r.Bytes != 1500-10*50 || r.Packets != 10 {
		t.Errorf("frame section bytes %d packets %d", r.Bytes, r.Packets)
	}
	// ipHeaderPacketSection (313): from the outer IP header on
	r = decodeOne(t, c, ipfixVXLAN(313, 0xFFFF, vxlanIP(tVtepA, tVtepB, 4789, 0x08, 5001, innerFrame(true)), 1500, 10))
	if r.Src != tHostA || r.VNI != 5002 || r.Bytes != 1500-10*(50+4) {
		t.Errorf("IP section (inner VLAN tag): %+v", r)
	}
	// a section that is not VXLAN changes nothing
	r = decodeOne(t, c, ipfixVXLAN(315, 0xFFFF, innerFrame(false), 1500, 10))
	if r.Src != tVtepA || r.DstPort != 4789 || r.VNI != 0 || r.Bytes != 1500 {
		t.Errorf("a plain section: %+v", r)
	}
	// layer2SegmentId (351) alone: the record's own flow, with its VNI; a segment type that is not VXLAN is ignored
	r = decodeOne(t, c, ipfixVXLAN(351, 8, binary.BigEndian.AppendUint64(nil, 0x01<<56|5001), 1500, 10))
	if r.Src != tVtepA || r.VNI != 5002 || r.Bytes != 1500 || r.VtepSrc.IsValid() {
		t.Errorf("segment id: %+v", r)
	}
	r = decodeOne(t, c, ipfixVXLAN(351, 8, binary.BigEndian.AppendUint64(nil, 0x02<<56|5001), 1500, 10))
	if r.VNI != 0 {
		t.Errorf("an NVGRE segment id was taken as VXLAN: %+v", r)
	}
}

// vxlanRec is a decoded VXLAN flow: tenant src -> dst on port, in VNI vni, through the tunnel a -> b.
func vxlanRec(src, dst string, port uint16, vni uint32, a, b netip.Addr, bytes_ uint64, at time.Time) FlowRec {
	f := rec(src, dst, 50000, port, 6, bytes_, at)
	f.VNI, f.VtepSrc, f.VtepDst = vni+1, a, b
	return f
}

func TestVXLANQueries(t *testing.T) {
	s := newTestFlowSvc()
	at := time.Now().Add(-2 * time.Minute)
	s.Store.Add(vxlanRec("10.10.0.1", "10.10.0.2", 443, 5001, tVtepA, tVtepB, 1000, at))
	s.Store.Add(vxlanRec("10.10.0.2", "10.10.0.1", 443, 5001, tVtepB, tVtepA, 500, at)) // the same tunnel, the other way
	s.Store.Add(vxlanRec("10.20.0.1", "10.20.0.2", 22, 6000, tVtepA, netip.MustParseAddr("192.0.2.13"), 300, at))
	s.Store.Add(vxlanRec("10.30.0.1", "10.30.0.2", 53, 0, tVtepA, tVtepB, 7, at)) // VNI 0 is a VNI
	s.Store.Add(rec("10.1.1.1", "10.1.1.2", 50000, 80, 6, 40, at))                // not VXLAN
	ask := func(v url.Values) FlowAnswer {
		t.Helper()
		v.Set("range", "15m")
		q, err := s.ParseFlowQuery(v, false)
		if err != nil {
			t.Fatalf("%v: %v", v, err)
		}
		if len(q.Filter.VNIs)+len(q.Filter.Vteps) != 0 || q.Filter.AnyVNI {
			t.Fatalf("%v: the VXLAN lists were not moved into the expression: %+v", v, q.Filter)
		}
		b, _ := json.Marshal(q) // the trip a peer's copy makes
		var q2 FlowQuery
		if err := json.Unmarshal(b, &q2); err != nil || q2.Validate() != nil {
			t.Fatalf("%v: lost on the wire: %v %v", v, err, q2.Validate())
		}
		return s.Store.Query(q2)
	}
	rows := func(a FlowAnswer) map[string]uint64 {
		m := map[string]uint64{}
		for _, r := range a.Rows {
			m[rowKey(r.Key)] = r.Bytes
		}
		return m
	}
	a := ask(url.Values{"by": {"vni"}})
	if m := rows(a); m["vni=5001|"] != 1500 || m["vni=6000|"] != 300 || m["vni=0|"] != 7 || m["vni=none|"] != 40 || a.Total.Bytes != 1847 {
		t.Errorf("by vni: %v total %d", m, a.Total.Bytes)
	}
	a = ask(url.Values{"by": {"vtep"}})
	if m := rows(a); len(m) != 2 || m["vtep_a=192.0.2.11|vtep_b=192.0.2.12|"] != 1507 || m["vtep_a=192.0.2.11|vtep_b=192.0.2.13|"] != 300 {
		t.Errorf("by vtep (VXLAN only, either direction one tunnel): %v", m)
	}
	for _, c := range []struct {
		v    url.Values
		want uint64
	}{
		{url.Values{"vni": {"5001"}}, 1500},
		{url.Values{"vni": {"5001,6000"}}, 1800},
		{url.Values{"vni": {"0"}}, 7},
		{url.Values{"vni": {"none"}}, 40},
		{url.Values{"vni": {"any"}}, 1807},
		{url.Values{"vni": {"*"}}, 1807},
		{url.Values{"vtep": {"192.0.2.13"}}, 300},
		{url.Values{"vtep": {"192.0.2.0/24"}}, 1807},
		{url.Values{"vni": {"5001"}, "port": {"443"}}, 1500},
		{url.Values{"vni": {"5001"}, "vtep": {"192.0.2.13"}}, 0}, // both must hold
		{url.Values{"vni": {"6000"}, "filter": {"port=22 OR port=443"}}, 300},
		{url.Values{"filter": {"vni=5001 OR vni=none"}}, 1540},
		{url.Values{"filter": {"!vni=any"}}, 40},
		{url.Values{"filter": {"vtep=192.0.2.12 AND port=53"}}, 7},
	} {
		if got := ask(c.v).Total.Bytes; got != c.want {
			t.Errorf("%v: %d, want %d", c.v, got, c.want)
		}
	}
	for _, bad := range []url.Values{{"vni": {"16777216"}}, {"vni": {"x"}}, {"vni": {"any,5"}}, {"vtep": {"not an address"}}, {"filter": {"vni=-1"}}} {
		bad.Set("range", "15m")
		if _, err := s.ParseFlowQuery(bad, false); err == nil {
			t.Errorf("%v was taken", bad)
		}
	}
}

// A node older than v66 does not know the VXLAN fields: with the lists in the expression it refuses the term, and does not count
// everything as it would if they were at the top of the filter.
func TestVXLANFilterOlderNodeRefuses(t *testing.T) {
	s := newTestFlowSvc()
	q, err := s.ParseFlowQuery(url.Values{"vni": {"5001"}, "port": {"443"}, "range": {"15m"}}, false)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(q)
	var m map[string]any
	json.Unmarshal(b, &m)
	strip(m) // what an older build's types keep of it
	b, _ = json.Marshal(m)
	var old FlowQuery
	if err := json.Unmarshal(b, &old); err != nil {
		t.Fatal(err)
	}
	if err := old.Validate(); err == nil || !strings.Contains(err.Error(), "empty term") {
		t.Errorf("an older node took the query: %v", err)
	}
	if !strings.Contains(string(b), `"ports":[443]`) {
		t.Errorf("the other terms stay where they were: %s", b)
	}
	for _, by := range []string{"vni", "vtep"} {
		if !validFlowBy(by) {
			t.Errorf("by=%s is not valid here", by)
		}
	}
}

func strip(v any) {
	switch t := v.(type) {
	case map[string]any:
		delete(t, "vnis")
		delete(t, "any_vni")
		delete(t, "vteps")
		for _, x := range t {
			strip(x)
		}
	case []any:
		for _, x := range t {
			strip(x)
		}
	}
}

// By VNI and by tunnel, a flow is not deduplicated: the leaf's bare copy would otherwise win and land under "none".
func TestVXLANNotDedupedByVNI(t *testing.T) {
	for _, by := range []string{"vni", "vtep"} {
		if dedupes(FlowQuery{By: by}) {
			t.Errorf("by=%s deduplicates", by)
		}
	}
	if !dedupes(FlowQuery{By: "conversation"}) {
		t.Error("by=conversation no longer deduplicates")
	}
	// the inner flow and its bare copy are the same flow to the deduplication
	a := flowKey{Src: tHostA, Dst: tHostB, SPort: 0, DPort: 443, Proto: 6, VNI: 5002, VtepA: tVtepA, VtepB: tVtepB}
	b := flowKey{Src: tHostA, Dst: tHostB, SPort: 0, DPort: 443, Proto: 6, Exp: tVtepA}
	if tupleHash(a) != tupleHash(b) {
		t.Error("the VXLAN copy of a flow hashes differently from the bare one")
	}
}

// The VXLAN fields survive a store's hourly file and a restart; a file written by v65 (no VXLAN fields) still loads.
func TestVXLANStorePersistsAndReadsOldFiles(t *testing.T) {
	dir := t.TempDir()
	s := testStore(dir)
	at := tNow.Add(-3 * time.Hour)
	s.Add(vxlanRec("10.10.0.1", "10.10.0.2", 443, 5001, tVtepA, tVtepB, 1000, at))
	s.Add(rec("10.1.1.1", "10.1.1.2", 50000, 80, 6, 40, at))
	s.Maintain()
	s.flushAll()
	s.Close()
	s2 := testStore(dir)
	s2.Load()
	q := FlowQuery{From: tNow.Add(-4 * time.Hour).Unix(), To: tNow.Unix(), By: "vni"}
	a := s2.Query(q)
	got := map[string]uint64{}
	for _, r := range a.Rows {
		got[r.Key["vni"]] = r.Bytes
	}
	if got["5001"] != 1000 || got["none"] != 40 {
		t.Fatalf("after a restart: %v", got)
	}

	// a v65 hour file: the key as it was then
	type oldKey struct {
		Exp          netip.Addr
		Src, Dst     netip.Addr
		SPort, DPort uint16
		Proto        uint8
		InIf, OutIf  uint32
		SrcAS, DstAS uint32
	}
	type oldEntry struct {
		K oldKey
		V flowVal
	}
	type oldRec struct {
		TS      int64
		Entries []oldEntry
		Trunc   int
	}
	var raw bytes.Buffer
	ts := at.Unix() / 3600 * 3600
	if err := gob.NewEncoder(&raw).Encode(oldRec{TS: ts, Entries: []oldEntry{{oldKey{Exp: tExp, Src: tHostA, Dst: tHostB, DPort: 443, Proto: 6}, flowVal{777, 7, 1}}}}); err != nil {
		t.Fatal(err)
	}
	var n int
	readFlowRecs(bytes.NewReader(raw.Bytes()), func(r flowFileRec) {
		n++
		if len(r.Entries) != 1 || r.Entries[0].K.Src != tHostA || r.Entries[0].K.VNI != 0 || r.Entries[0].K.VtepA.IsValid() || r.Entries[0].V.Bytes != 777 {
			t.Errorf("a v65 record: %+v", r)
		}
	})
	if n != 1 {
		t.Errorf("a v65 file gave %d records", n)
	}
	// and the other way: a v65 build reads a v66 record, leaving the VXLAN fields out
	path := filepath.Join(t.TempDir(), "h.gob")
	if err := writeGobFile(path, flowFileRec{TS: ts, Entries: []flowEntry{{flowKey{Exp: tExp, Src: tHostA, VNI: 5002, VtepA: tVtepA}, flowVal{5, 1, 1}}}}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	raw2, err := lzUnframe(binary.LittleEndian.Uint32(b[len(flowMagic):]), b[len(flowMagic)+12:])
	if err != nil {
		t.Fatal(err)
	}
	var old oldRec
	if err := gob.NewDecoder(bytes.NewReader(raw2)).Decode(&old); err != nil || len(old.Entries) != 1 || old.Entries[0].K.Src != tHostA {
		t.Errorf("a v65 build reading a v66 record: %v %+v", err, old)
	}
}
