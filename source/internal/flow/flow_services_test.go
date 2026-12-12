package flow

import (
	"context"
	"net/url"
	"testing"

	"flowdir/internal/core"
)

// port=NAME of an own name means that protocol and port only, in the filter box and the port parameter; built-in names still work.
func TestFlowServiceNameFilter(t *testing.T) {
	cfg := &core.FlowConfig{Services: []core.FlowServiceCfg{{Service: "tcp/8443", Name: "myapp"}, {Service: "udp/9000", Name: "myapp"}}}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	dc := core.NewDaemonConfig()
	dc.Settings.Flow = cfg
	s := &FlowService{sup: core.NewSupervisor(context.Background(), dc), Dns: NewFlowDNS()}
	for _, v := range []url.Values{{"filter": {"port=MyApp"}}, {"port": {"myapp"}}, {"filter": {"port=myapp,https"}}, {"port": {"myapp"}, "filter": {"proto=tcp"}}} {
		v.Set("range", "1h")
		q, err := s.ParseFlowQuery(v, false)
		if err != nil || q.Filter.Expr == nil || len(q.Filter.Ports) != 0 {
			t.Fatalf("%v: %v %+v", v, err, q.Filter)
		}
	}
	if _, err := s.ParseFlowQuery(url.Values{"range": {"1h"}, "filter": {"port=nothing"}}, false); err == nil {
		t.Fatal("an unknown name was accepted")
	}
	// a row is called by the owner's name before the built-in one
	own := map[string]string{"tcp/443": "web"}
	if a, b, c := flowServiceName(own, 6, 443), flowServiceName(own, 17, 443), flowServiceName(own, 1, 0); a != "web" || b != "https" || c != "" {
		t.Fatalf("names: %q %q %q", a, b, c)
	}
}
