package core

import (
	"math"
	"os"
	"runtime/debug"
)

// ProcMemPct is the share of the machine's memory the whole flowdir process may use: the Memory cap (capPct, 0 = the default),
// at most 92 %, so a setting of 100 still leaves the system some room.  Before v75 this was the rollups' share and the process was
// given 5 points more, so the default "70 %" let flowdir use 75 % (and 100 % up to 97 %), plus whatever else the host runs.
func ProcMemPct(capPct int) int {
	if capPct <= 0 {
		capPct = DefaultMemPct
	}
	if capPct > 92 {
		capPct = 92
	}
	return capPct
}

// RollupMemPct is the flow rollups' share: the process's share less the room reports need for the hours they read from files and
// the rest of the process (20 points, or half the cap when the cap is under 40, so a small cap still keeps something in memory).
func RollupMemPct(capPct int) int {
	p := ProcMemPct(capPct)
	room := 20
	if p/2 < room {
		room = p / 2
	}
	return p - room
}

// goMemLimit is the soft limit given to Go's garbage collector, in bytes: the Memory cap (ProcMemPct), so the collector works
// harder as the process nears it instead of letting a big report push it past.  The rollups' cap is RollupMemPct below it,
// checked once a minute; the gap is the room reports have.  0 total (the memory is not known) is no limit.
func goMemLimit(total uint64, capPct int) int64 {
	if total == 0 {
		return math.MaxInt64
	}
	return int64(total / 100 * uint64(ProcMemPct(capPct)))
}

// applyGoMemLimit sets the limit, unless the operator set GOMEMLIMIT in the environment.
func ApplyGoMemLimit(total uint64, capPct int) {
	if os.Getenv("GOMEMLIMIT") != "" {
		return
	}
	debug.SetMemoryLimit(goMemLimit(total, capPct))
}
