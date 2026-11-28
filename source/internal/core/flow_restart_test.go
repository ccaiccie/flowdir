package core

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestChartHoverSetting(t *testing.T) {
	var on, off FlowConfig
	if err := json.Unmarshal([]byte(`{"enabled":true}`), &on); err != nil || on.ChartHover != nil {
		t.Fatalf("absent should stay nil: %v %v", err, on.ChartHover)
	}
	if err := json.Unmarshal([]byte(`{"enabled":true,"chart_hover":false}`), &off); err != nil || off.ChartHover == nil || *off.ChartHover {
		t.Fatalf("false not read: %v", err)
	}
	b, _ := json.Marshal(on)
	if strings.Contains(string(b), "chart_hover") {
		t.Fatalf("the default must not be written: %s", b)
	}
}
