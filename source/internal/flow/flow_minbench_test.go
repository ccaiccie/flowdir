package flow

import (
	"math/rand"
	"net/netip"
	"testing"
	"time"
)

// fillMinutes puts n minute buckets of keysPer keys each (a busy collector at the per-minute key cap), conversations recurring
// across minutes as real traffic does.
func fillMinutes(s *FlowStore, n, keysPer int) (from, to int64) {
	base := time.Now().Add(-time.Duration(n+5) * time.Minute).Truncate(time.Hour).Unix()
	r := rand.New(rand.NewSource(1))
	s.mu.Lock()
	defer s.mu.Unlock()
	for m := 0; m < n; m++ {
		ts := base + int64(m)*60
		b := &flowBucket{TS: ts, M: make(map[flowKey]flowVal, keysPer)}
		for i := 0; i < keysPer; i++ {
			j := r.Intn(keysPer * 2)
			k := flowKey{Exp: netip.AddrFrom4([4]byte{192, 0, 2, byte(1 + j%4)}), InIf: uint32(j % 48), OutIf: uint32(j % 47),
				Src: netip.AddrFrom4([4]byte{10, byte(j >> 16), byte(j >> 8), byte(j)}), Dst: netip.AddrFrom4([4]byte{172, 16, byte(j % 200), byte(j % 251)}),
				SPort: uint16(1024 + r.Intn(60000)), DPort: uint16([]int{443, 80, 22, 53, 3306}[j%5]), Proto: 6}
			b.M[k] = flowVal{uint64(1500 * (1 + r.Intn(100))), uint64(1 + r.Intn(100)), 1}
		}
		s.min[ts] = b
	}
	return base, base + int64(n)*60
}

func benchMin(b *testing.B, by string, step int, dedupe bool) {
	s := newTestFlowSvc().Store
	from, to := fillMinutes(s, 15, 100000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		q := FlowQuery{From: from, To: to, By: by, Step: step, NoDedupe: !dedupe, Limit: 20}
		if dedupe {
			q.Losers = chooseLosers([]FlowDigest{s.Digest(q)})
		}
		s.Query(q)
	}
}

func BenchmarkMin15ConvNoSeries(b *testing.B)        { benchMin(b, "conversation", 0, false) }
func BenchmarkMin15ConvSeries(b *testing.B)          { benchMin(b, "conversation", 60, false) }
func BenchmarkMin15ConvSeriesDedupe(b *testing.B)    { benchMin(b, "conversation", 60, true) }
func BenchmarkMin15HostSeriesDedupe(b *testing.B)    { benchMin(b, "host", 60, true) }
func BenchmarkMin15ServiceSeriesDedupe(b *testing.B) { benchMin(b, "service", 60, true) }
