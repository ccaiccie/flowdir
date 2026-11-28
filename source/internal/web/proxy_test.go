package web

import (
	"testing"
)

// the Flow page asks the node picked in the top bar: its calls must be relayable
func TestProxyRelaysFlowCalls(t *testing.T) {
	for _, p := range []string{"/api/flow/report?by=host&range=1h", "/api/flow/exporters", "/api/flow/status"} {
		if err := ProxyAllowed("GET", p); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}
