package flow

import (
	"encoding/binary"
)

// VXLAN (RFC 7348): an Ethernet frame carried in UDP between two tunnel endpoints (VTEPs), with an 8-byte header that holds the
// 24-bit VXLAN network identifier (VNI).  A flow exporter in the underlay sees the tunnel: UDP from one VTEP to another, port 4789.
// What a person wants to know is what is inside, so where the packet itself is at hand (an sFlow sampled header, an IPFIX
// dataLinkFrameSection or ipHeaderPacketSection) the inner frame is decoded and the flow is the inner one, with the VNI and the
// two VTEPs kept beside it.  An exporter that only says the VNI (IPFIX layer2SegmentId) gets its VNI recorded on the flow it reports.
//
// Everything here reads bytes that came off the wire: every read is bounds-checked and nothing panics (TestDecodersNeverPanic).

// vxlanPort is a UDP destination port VXLAN is sent to: 4789 (IANA) and 8472 (the Linux kernel's first default, still flannel's).
func vxlanPort(p uint16) bool { return p == 4789 || p == 8472 }

const vxlanHdr = 8

// parsed is a decoded packet header and where its parts start in the bytes given.
type parsed struct {
	f       FlowRec
	ip      int // where the (outer) IP header starts
	inner   int // VXLAN: where the inner Ethernet frame starts (0: not VXLAN, or the inner frame was not decoded)
	innerIP int // VXLAN: where the inner IP header starts
}

// parseFrame reads an Ethernet frame header: VLAN tags, IPv4 or IPv6, and the TCP or UDP ports.  depth is 0 for the outer frame;
// a VXLAN frame inside it is read at depth 1 and not looked into again.
func parseFrame(h []byte, depth int) (parsed, bool) {
	if len(h) < 14 {
		return parsed{}, false
	}
	et := binary.BigEndian.Uint16(h[12:])
	off := 14
	for et == 0x8100 || et == 0x88a8 { // VLAN tags
		if len(h) < off+4 {
			return parsed{}, false
		}
		et = binary.BigEndian.Uint16(h[off+2:])
		off += 4
	}
	return parseL3(h, off, et, depth)
}

// parseIPSection reads a header that starts at the IP header (IPFIX ipHeaderPacketSection).
func parseIPSection(h []byte) (parsed, bool) {
	if len(h) < 1 {
		return parsed{}, false
	}
	switch h[0] >> 4 {
	case 4:
		return parseL3(h, 0, 0x0800, 0)
	case 6:
		return parseL3(h, 0, 0x86dd, 0)
	}
	return parsed{}, false
}

// parseL3 reads the IP header that starts at h[off:] (EtherType et) and what follows it.
func parseL3(h []byte, off int, et uint16, depth int) (parsed, bool) {
	p := parsed{ip: off}
	f := &p.f
	b := h[off:]
	l4off := -1
	switch et {
	case 0x0800:
		if len(b) < 20 {
			return p, false
		}
		ihl := int(b[0]&0x0f) * 4
		if b[0]>>4 != 4 || ihl < 20 || len(b) < ihl {
			return p, false
		}
		f.Tos, f.Proto = b[1], b[9]
		f.Src, f.Dst = addrOf(b[12:16]), addrOf(b[16:20])
		if binary.BigEndian.Uint16(b[6:])&0x1fff == 0 { // not a later fragment
			l4off = off + ihl
		}
	case 0x86dd:
		if len(b) < 40 {
			return p, false
		}
		f.Tos = uint8(binary.BigEndian.Uint16(b) >> 4)
		f.Proto = b[6]
		f.Src, f.Dst = addrOf(b[8:24]), addrOf(b[24:40])
		l4off = off + 40
	default:
		return p, false
	}
	if l4off < 0 {
		return p, true
	}
	l4 := h[l4off:]
	if (f.Proto == 6 || f.Proto == 17) && len(l4) >= 4 {
		f.SrcPort, f.DstPort = binary.BigEndian.Uint16(l4), binary.BigEndian.Uint16(l4[2:])
		if f.Proto == 6 && len(l4) >= 14 {
			f.TCPFlags = l4[13]
		}
	}
	if depth == 0 && f.Proto == 17 && vxlanPort(f.DstPort) && len(l4) >= 8+vxlanHdr && l4[8]&0x08 != 0 { // the I flag: a valid VNI
		v := l4[8:]
		vni := uint32(v[4])<<16 | uint32(v[5])<<8 | uint32(v[6])
		at := l4off + 8 + vxlanHdr
		if in, ok := parseFrame(h[at:], 1); ok {
			inner := in.f
			inner.VNI, inner.VtepSrc, inner.VtepDst = vni+1, f.Src, f.Dst
			return parsed{f: inner, ip: off, inner: at, innerIP: at + in.ip}, true
		}
		// the inner frame is cut off or is not IP (ARP, say): the tunnel's own flow, marked with its VNI
		f.VNI, f.VtepSrc, f.VtepDst = vni+1, f.Src, f.Dst
	}
	return p, true
}

// vxlanSection applies a packet section an IPFIX or NetFlow v9 record carried (frame: dataLinkFrameSection, else
// ipHeaderPacketSection).  When the packet is VXLAN, the record is the tunnel's: it becomes the flow inside, and the octets lose
// the encapsulation of every packet (they count from the outer IP header).  A section that is not VXLAN changes nothing.
func vxlanSection(f *FlowRec, sec []byte, frame bool) {
	var p parsed
	var ok bool
	if frame {
		p, ok = parseFrame(sec, 0)
	} else {
		p, ok = parseIPSection(sec)
	}
	if !ok || p.f.VNI == 0 {
		return
	}
	in := p.f
	f.VNI, f.VtepSrc, f.VtepDst = in.VNI, in.VtepSrc, in.VtepDst
	if p.inner == 0 { // only the tunnel: keep the record's own flow
		return
	}
	f.Src, f.Dst, f.SrcPort, f.DstPort, f.Proto, f.Tos = in.Src, in.Dst, in.SrcPort, in.DstPort, in.Proto, in.Tos
	f.TCPFlags = in.TCPFlags // of the sampled packet: the record's own flags are the outer UDP's (none)
	pk := f.Packets
	if pk == 0 {
		pk = 1
	}
	if over := uint64(p.innerIP - p.ip); f.Bytes > pk*over {
		f.Bytes -= pk * over
	}
}

// layer2SegmentId (IPFIX 351) holds the segment type in its top 8 bits: 0x01 is a 24-bit VXLAN VNI.
func vxlanSegment(seg uint64) (uint32, bool) {
	if seg>>56 != 0x01 {
		return 0, false
	}
	return uint32(seg & 0xffffff), true
}
