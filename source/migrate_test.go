package main

import (
	"path/filepath"
	"testing"

	"flowdir/internal/core"
)

func TestDefaultLocations(t *testing.T) {
	if core.ConfPath != "/var/lib/flowdir/flowdir.conf" || filepath.Dir(core.ConfPath) != defaultStateDir {
		t.Fatalf("the config lives in the state directory: %s vs %s", core.ConfPath, defaultStateDir)
	}
	if core.StatusSocket != "/run/flowdir/flowdir.sock" {
		t.Fatalf("socket: %s", core.StatusSocket)
	}
}
