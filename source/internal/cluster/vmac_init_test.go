package cluster

import (
	"flowdir/internal/core"
)

func init() { core.VmacAutoOff.Store(true) }
