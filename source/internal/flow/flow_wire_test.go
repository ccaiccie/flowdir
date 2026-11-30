package flow

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"reflect"
	"testing"
)

// A node gets the losers of its own exporters; one whose exporters are not known gets them all.
func TestLosersForOnlyTheNodesExporters(t *testing.T) {
	a, b := netip.MustParseAddr("192.0.2.1"), netip.MustParseAddr("192.0.2.2")
	all := []flowLoser{{1, a}, {2, b}, {3, a}}
	if got := losersFor(all, map[netip.Addr]struct{}{a: {}}, true); !reflect.DeepEqual(got, []flowLoser{{1, a}, {3, a}}) {
		t.Errorf("exporter a: %v", got)
	}
	if got := losersFor(all, map[netip.Addr]struct{}{}, true); len(got) != 0 {
		t.Errorf("no exporters: %v", got)
	}
	if got := losersFor(all, nil, false); !reflect.DeepEqual(got, all) {
		t.Errorf("unknown: %v", got)
	}
}

// A big reply is gzipped when the asker takes gzip, a small one or one to an asker that does not is sent as it is; what arrives
// decodes to the same reply.
func TestFlowReplyGzip(t *testing.T) {
	big := FlowDigest{}
	for i := 0; i < 5000; i++ {
		big.Ents = append(big.Ents, digestEnt{H: uint64(i) * 0x9e3779b97f4a7c15, Exp: netip.MustParseAddr("192.0.2.1"), B: uint64(i), P: 1})
	}
	for _, c := range []struct {
		rep    flowQueryReply
		accept string
		gz     bool
	}{{flowQueryReply{Digest: &big}, "gzip", true}, {flowQueryReply{Digest: &big}, "", false}, {flowQueryReply{Digest: &FlowDigest{}}, "gzip", false}} {
		rw := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/cluster/flow/query", nil)
		if c.accept != "" {
			r.Header.Set("Accept-Encoding", c.accept)
		}
		writeFlowReply(rw, r, c.rep)
		var rd io.Reader = rw.Body
		if gz := rw.Header().Get("Content-Encoding") == "gzip"; gz != c.gz {
			t.Fatalf("accept %q, %d entries: gzip %v", c.accept, len(c.rep.Digest.Ents), gz)
		} else if gz {
			zr, err := gzip.NewReader(rw.Body)
			if err != nil {
				t.Fatal(err)
			}
			rd = zr
		}
		var back flowQueryReply
		if err := json.NewDecoder(rd).Decode(&back); err != nil || len(back.Digest.Ents) != len(c.rep.Digest.Ents) {
			t.Fatalf("decoded %d entries, err %v", len(back.Digest.Ents), err)
		}
	}
	// and Go's own client, as a v66 node asks, unpacks it by itself
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { writeFlowReply(rw, r, flowQueryReply{Digest: &big}) }))
	defer srv.Close()
	resp, err := http.Post(srv.URL, "application/json", bytes.NewReader(nil))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var back flowQueryReply
	if err := json.NewDecoder(resp.Body).Decode(&back); err != nil || len(back.Digest.Ents) != 5000 || !resp.Uncompressed {
		t.Fatalf("client: %d entries, uncompressed by the transport %v, err %v", len(back.Digest.Ents), resp.Uncompressed, err)
	}
}
