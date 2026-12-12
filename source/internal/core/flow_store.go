package core

import (
	"fmt"
	"net/netip"
	"path/filepath"
	"strings"
)

// The flow store of one node: rollups, not raw flows.
//
// Every flow is added to the one-minute bucket of the time it ended, under a key of the exporter, both addresses, the
// service port, the protocol, the two interfaces and the two AS numbers.  The client's ephemeral port is dropped from the key
// (see normPorts): that is what keeps the number of keys at the number of conversations, not the number of connections.
// A bucket holds at most MaxKeys keys; a flow past that is added to one per-exporter "other" entry and counted (overflow), so a
// scan or a flood can use up no more than a bucket's worth of memory.
//
// A finished hour is compacted into an hourly bucket that keeps the HourTopK biggest keys (by bytes) and folds the rest into
// the same per-exporter "other" entries.  Minute buckets are kept MinuteHours, hourly ones HourDays (default: until the disk cap removes the oldest file).  Closed minutes are
// appended to files in the state directory (m-*.gob) and hourly buckets are written whole (h-*.gob), and both are read again
// at start, so a restart keeps the history.  A flow that arrives more than two minutes late is added in memory only.
//
// Flows are disjoint between nodes (an exporter's traffic is received by the node its packets reach), so the answers of the
// nodes add up: a cluster-wide report is the sum of the nodes' reports, with nothing counted twice.

// FlowConfig is settings.flow.  It is shared: every node collects the same way.  A pointer in Settings with omitempty, so a
// cluster that never used it has no "flow" key and its settings hash is unchanged.
type FlowConfig struct {
	Enabled bool `json:"enabled"`
	// Ports: NetFlow v5/v9 (default 2055), IPFIX (4739) and sFlow (6343).  0 = the default; -1 = not listened on.
	NetFlowPort int `json:"netflow_port,omitempty"`
	IPFIXPort   int `json:"ipfix_port,omitempty"`
	SFlowPort   int `json:"sflow_port,omitempty"`
	// Exporters are the senders accepted (everything else is dropped before a byte is decoded): a name and an address.  The
	// address is an IPv4 or IPv6 address, a network (10.9.0.0/16) or a host name that DNS resolves.  The name is what the
	// reports and the exporter= filter call it; a network's name stands for every address in it.
	Exporters []FlowExporterCfg `json:"exporters,omitempty"`
	// Caps (shared): the flow folder may use this percentage (0 = the default, 90) of the volume it is on, and the rollups this
	// percentage (0 = the default, 70) of the machine's memory (the cgroup limit when that is smaller).  At a cap the oldest
	// files, or the oldest buckets in memory, go first.  Each node applies them to its own volume and memory.
	DirMaxPercent int `json:"dir_max_percent,omitempty"`
	MemMaxPercent int `json:"mem_max_percent,omitempty"`
	// Limits.
	MaxKeys     int `json:"max_keys,omitempty"`      // per minute bucket; default 100000
	MinuteHours int `json:"minute_hours,omitempty"`  // minute buckets are kept this long; default 6
	HourDays    int `json:"hour_days,omitempty"`     // hourly buckets are kept this long; default 0: until the disk cap removes them
	HourTopK    int `json:"hour_top_keys,omitempty"` // keys kept per hourly bucket; default 20000
	// Dedupe: a flow that several exporters on its path all report is counted once in a report (see flow_query.go).  Absent = on;
	// false turns it off.  A report can ask either way with its own dedupe parameter.
	Dedupe *bool `json:"dedupe,omitempty"`
	// ChartHover: the Flow page's chart shows the values under the pointer.  Absent = on; false turns it off.  Only the page reads it.
	ChartHover *bool `json:"chart_hover,omitempty"`
	// Saved are the Flow page's saved searches (flow_saved.go), shared by every user.
	Saved []FlowSavedCfg `json:"saved,omitempty"`
	// Services are the owner's own names for protocol/port pairs (flow_services.go); they go before the built-in ones.
	Services []FlowServiceCfg `json:"services,omitempty"`
	// Replicate keeps a copy of every node's closed minutes on the next node, so one node's history survives its loss.  Not built yet.
}

// FlowExporterCfg is one entry of settings.flow.exporters.
type FlowExporterCfg struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	Disabled bool   `json:"disabled,omitempty"` // kept in the list, but its packets are refused
}

// on is whether the collector listens: settings.flow.enabled, or as soon as there is an exporter (the GUI has no switch for it).
func (c FlowConfig) On() bool { return c.Enabled || len(c.Exporters) > 0 }

func (c *FlowConfig) Clone() *FlowConfig {
	if c == nil {
		return nil
	}
	d := *c
	d.Exporters = append([]FlowExporterCfg(nil), c.Exporters...)
	if len(d.Exporters) == 0 {
		d.Exporters = nil
	}
	if c.Dedupe != nil {
		v := *c.Dedupe
		d.Dedupe = &v
	}
	if c.ChartHover != nil {
		v := *c.ChartHover
		d.ChartHover = &v
	}
	d.Saved = append([]FlowSavedCfg(nil), c.Saved...)
	if len(d.Saved) == 0 {
		d.Saved = nil
	}
	d.Services = append([]FlowServiceCfg(nil), c.Services...)
	if len(d.Services) == 0 {
		d.Services = nil
	}
	return &d
}

// dedupe is whether reports count a flow once when several exporters report it (on unless turned off).
func (c *FlowConfig) DedupeOrDefault() bool { return c == nil || c.Dedupe == nil || *c.Dedupe }

func (c *FlowConfig) MaxKeysOrDefault() int     { return OrDef(c.MaxKeys, 100000) }
func (c *FlowConfig) MinuteHoursOrDefault() int { return OrDef(c.MinuteHours, 6) }

// hourKeep is how long an hourly bucket is kept, in seconds; 0 is for ever (the disk cap, and the memory cap, decide).
func (c *FlowConfig) HourKeep() int64        { return int64(c.HourDays) * 86400 }
func (c *FlowConfig) HourTopKOrDefault() int { return OrDef(c.HourTopK, 20000) }

func OrDef(v, d int) int {
	if v <= 0 {
		return d
	}
	return v
}

func (c *FlowConfig) port(v, def int) int {
	switch {
	case v < 0:
		return 0
	case v == 0:
		return def
	}
	return v
}

func (c *FlowConfig) Ports() (nf, ipfix, sf int) {
	return c.port(c.NetFlowPort, 2055), c.port(c.IPFIXPort, 4739), c.port(c.SFlowPort, 6343)
}

// Validate refuses what cannot work.
func (c *FlowConfig) Validate() error {
	if c == nil {
		return nil
	}
	for _, p := range []int{c.NetFlowPort, c.IPFIXPort, c.SFlowPort} {
		if p > 65535 {
			return fmt.Errorf("flow: port %d", p)
		}
	}
	if c.DirMaxPercent < 0 || c.DirMaxPercent > 100 {
		return fmt.Errorf("flow: the disk cap is 1 to 100 percent (0 = the default, 90)")
	}
	if c.MemMaxPercent < 0 || c.MemMaxPercent > 100 {
		return fmt.Errorf("flow: the memory cap is 1 to 100 percent (0 = the default, 70)")
	}
	seen := map[string]bool{}
	for i, e := range c.Exporters {
		e.Name, e.Address = strings.TrimSpace(e.Name), strings.TrimSpace(e.Address)
		if e.Name == "" || e.Address == "" {
			return fmt.Errorf("flow: exporter %d needs a name and an address", i+1)
		}
		if len(e.Name) > 64 || strings.ContainsAny(e.Name, " \t,=()!&|") {
			return fmt.Errorf("flow: exporter name %q: up to 64 characters, no spaces or any of , = ( ) ! & |", e.Name)
		}
		if err := checkExporterAddr(e.Address); err != nil {
			return fmt.Errorf("flow: exporter %s: %v", e.Name, err)
		}
		if seen[strings.ToLower(e.Name)] {
			return fmt.Errorf("flow: exporter name %q is used twice", e.Name)
		}
		seen[strings.ToLower(e.Name)] = true
	}
	if c.MaxKeys < 0 || c.MinuteHours < 0 || c.HourDays < 0 || c.HourTopK < 0 || c.MaxKeys > 5000000 || c.HourTopK > 1000000 {
		return fmt.Errorf("flow: a limit is out of range")
	}
	if err := validateFlowServices(c.Services); err != nil {
		return err
	}
	return ValidateFlowSaved(c.Saved)
}

// validFlowDir checks flow_dir: empty (the default), or an absolute path that is not the root.
func validFlowDir(d string) error {
	if d == "" {
		return nil
	}
	if strings.ContainsRune(d, 0) || !filepath.IsAbs(d) || filepath.Clean(d) == "/" {
		return fmt.Errorf("flow_dir: %q must be an absolute path to a folder (not /)", d)
	}
	return nil
}

const DefaultMemPct = 70

// checkExporterAddr accepts an address, a network or a host name (letters, digits, dots and hyphens).
func checkExporterAddr(a string) error {
	if _, err := netip.ParsePrefix(a); err == nil {
		return nil
	}
	if _, err := netip.ParseAddr(a); err == nil {
		return nil
	}
	if len(a) > 253 || strings.Trim(strings.ToLower(a), "abcdefghijklmnopqrstuvwxyz0123456789.-_") != "" || strings.HasPrefix(a, ".") || strings.HasPrefix(a, "-") {
		return fmt.Errorf("%q is not an address, a network or a host name", a)
	}
	return nil
}
