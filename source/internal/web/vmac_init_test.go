package web

import (
	"flowdir/internal/core"
)

func init() { core.VmacAutoOff.Store(true) }
