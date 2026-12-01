package core

import (
	"math"
	"testing"
)

func TestGoMemLimit(t *testing.T) {
	const gb = 1 << 30
	if got := goMemLimit(0, 90); got != math.MaxInt64 {
		t.Errorf("unknown memory: %d, want no limit", got)
	}
	if got, want := goMemLimit(3*gb, 0), int64(3*gb/100*70); got != want {
		t.Errorf("default cap: %d, want %d", got, want)
	}
	if got, want := goMemLimit(3*gb, 50), int64(3*gb/100*50); got != want {
		t.Errorf("50%% cap: %d, want %d", got, want)
	}
	if got, want := goMemLimit(3*gb, 100), int64(3*gb/100*92); got != want {
		t.Errorf("100%% cap is held at 97%%: %d, want %d", got, want)
	}
}

func TestRollupMemPctLeavesRoomUnderTheCap(t *testing.T) {
	for capPct, want := range map[int]int{0: 50, 70: 50, 50: 30, 30: 15, 10: 5, 1: 1, 100: 72} {
		if got := RollupMemPct(capPct); got != want {
			t.Errorf("rollup share of a %d %% cap is %d, want %d", capPct, got, want)
		}
		if RollupMemPct(capPct) > ProcMemPct(capPct) {
			t.Errorf("rollup share above the process share at %d", capPct)
		}
	}
}
