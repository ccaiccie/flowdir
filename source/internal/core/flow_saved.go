package core

import (
	"fmt"
	"strings"
)

const (
	MaxFlowSaved     = 200
	maxFlowSavedName = 64
)

// FlowSavedCfg is one saved report of the Flow page (settings.flow.saved, shared by every user): what its query string holds.  The
// filter is checked by the flow service when it is saved (the web API); here only what core can check.
type FlowSavedCfg struct {
	Name   string `json:"name"`
	Filter string `json:"filter,omitempty"`
	Range  string `json:"range,omitempty"`  // 15m, 1h, 6h, 1d, 7d, 30d, 90d or all (default 15m)
	By     string `json:"by,omitempty"`     // the grouping (default conversation)
	Metric string `json:"metric,omitempty"` // bytes (default), packets or flows
	Who    string `json:"saved_by,omitempty"`
	At     int64  `json:"at,omitempty"` // when (Unix seconds)
}

var flowSavedRanges = map[string]bool{"15m": true, "1h": true, "6h": true, "1d": true, "7d": true, "30d": true, "90d": true, "all": true}
var flowSavedMetrics = map[string]bool{"bytes": true, "packets": true, "flows": true}

// Validate checks a saved report's name, sizes, range and measure.
func (a FlowSavedCfg) Validate() error {
	n := strings.TrimSpace(a.Name)
	if n == "" || len(n) > maxFlowSavedName || n != a.Name {
		return fmt.Errorf("flow: a saved search needs a name of 1 to %d characters, without spaces at either end", maxFlowSavedName)
	}
	if len(a.Filter) > 2000 || len(a.By) > 32 || len(a.Who) > 128 {
		return fmt.Errorf("flow: saved search %s: too long", n)
	}
	if a.Range != "" && !flowSavedRanges[a.Range] {
		return fmt.Errorf("flow: saved search %s: range %q is not one of 15m, 1h, 6h, 1d, 7d, 30d, 90d, all", n, a.Range)
	}
	if a.Metric != "" && !flowSavedMetrics[a.Metric] {
		return fmt.Errorf("flow: saved search %s: measure %q is not bytes, packets or flows", n, a.Metric)
	}
	return nil
}

// ValidateFlowSaved checks the list: each entry, the count, and no name twice (case ignored).
func ValidateFlowSaved(list []FlowSavedCfg) error {
	if len(list) > MaxFlowSaved {
		return fmt.Errorf("flow: at most %d saved searches", MaxFlowSaved)
	}
	seen := map[string]bool{}
	for _, a := range list {
		if err := a.Validate(); err != nil {
			return err
		}
		k := strings.ToLower(a.Name)
		if seen[k] {
			return fmt.Errorf("flow: saved search name %q is used twice", a.Name)
		}
		seen[k] = true
	}
	return nil
}

// ChangeFlowSaved saves a (replacing the one of its name, or the one named rename when the name changes) or, with a nil, deletes del.
// It answers with the new list and a note for the configuration history.
func ChangeFlowSaved(list []FlowSavedCfg, a *FlowSavedCfg, rename, del string) ([]FlowSavedCfg, string, error) {
	out := append([]FlowSavedCfg(nil), list...)
	find := func(n string) int {
		for i, x := range out {
			if strings.EqualFold(x.Name, n) {
				return i
			}
		}
		return -1
	}
	if a == nil {
		i := find(strings.TrimSpace(del))
		if i < 0 {
			return nil, "", fmt.Errorf("no saved search is named %q", del)
		}
		name := out[i].Name
		return append(out[:i], out[i+1:]...), "flow: saved search " + name + " deleted", nil
	}
	old := find(a.Name)
	if rename != "" && !strings.EqualFold(rename, a.Name) {
		if old >= 0 {
			return nil, "", fmt.Errorf("a saved search is already named %q", out[old].Name)
		}
		old = find(rename)
	}
	if old >= 0 {
		out[old] = *a
		return out, "flow: saved search " + a.Name + " changed", nil
	}
	if len(out) >= MaxFlowSaved {
		return nil, "", fmt.Errorf("at most %d saved searches: delete one first", MaxFlowSaved)
	}
	return append(out, *a), "flow: saved search " + a.Name + " saved", nil
}
