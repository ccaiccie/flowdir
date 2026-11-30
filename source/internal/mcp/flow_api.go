package mcp

import (
	"net/url"

	"flowdir/internal/core"
	"flowdir/internal/flow"
)

func flowQS(c *mcpCtx, extra map[string]string) string {
	v := url.Values{}
	for _, p := range flow.FlowReportProps {
		if s := c.str(p.Name); s != "" {
			v.Set(p.Name, s)
		}
	}
	for _, k := range []string{"by", "step"} {
		if s := c.str(k); s != "" {
			v.Set(k, s)
		}
	}
	for k, x := range extra {
		v.Set(k, x)
	}
	return v.Encode()
}

// flowMCPTools are the flow tools, added to the list in mcp.go's init.
func flowMCPTools() []mcpTool {
	return []mcpTool{
		{name: "flow_top", title: "Flow report: top talkers",
			desc: "What the network carried, from the NetFlow, IPFIX and sFlow the cluster collects: the biggest entries by bytes, packets or flows over a range, grouped by `by`. " +
				"conversation (pairs of hosts, default), flow (source, destination, protocol and service port), src, dst, host (a host in either role), service (protocol and port), protocol, exporter, " +
				"interface (an exporter's interfaces, in and out, by ifIndex), src_as, dst_as, vni (VXLAN network identifier; none for traffic that is not VXLAN), vtep (VXLAN tunnels, by their pair of endpoints). " +
				"VXLAN is decoded where the exporter gives the packet (sFlow, or an IPFIX packet section): the flow is the tenant's inner one, its bytes without the encapsulation. Each row has bytes, packets, flows (sampling already applied), share_pct of everything that matched and the average bits per second, with names where known (device, DNS name, service). " +
				"The answer adds up every node; node_errors names a node that did not answer. Narrow with exporter, host, src, dst, port, proto, interface, as, node, vni and vtep. Hourly rollups answer long ranges and keep only the biggest keys (approximate says so).",
			noNode: true,
			props:  append([]core.McpProp{{Name: "by", Typ: "string", Desc: "Group by: conversation, flow, src, dst, host, service, protocol, exporter, interface, src_as, dst_as, vni, vtep.", Enum: flow.FlowGroupings}}, flow.FlowReportProps...),
			run: func(c *mcpCtx) (any, error) {
				b, err := c.get("/api/flow/report?" + flowQS(c, nil))
				return asAny(b), err
			}},
		{name: "flow_timeseries", title: "Flow report: traffic over time",
			desc: "Traffic over time: points of bytes, packets and flows for everything that matches, and, with `by`, for each of its biggest groups (the same groupings as flow_top). " +
				"step is the width of a point (default: about 60 points over the range; at least 1m; ranges that need hourly rollups give hourly points). Use it to see when something started, how a link filled up, or whether a host's traffic is steady.",
			noNode: true,
			props: append([]core.McpProp{
				{Name: "by", Typ: "string", Desc: "Also one series for each of the biggest of these groups.", Enum: flow.FlowGroupings},
				{Name: "step", Typ: "string", Desc: "Width of a point: 1m, 5m, 1h ..."},
			}, flow.FlowReportProps...),
			run: func(c *mcpCtx) (any, error) {
				b, err := c.get("/api/flow/report?" + flowQS(c, map[string]string{"series": "1"}))
				return asAny(b), err
			}},
		{name: "flow_exporters", title: "Flow exporters",
			desc:   "The exporters sending flows to the cluster: address, the name it was given on Configure ▸ Exporters, format (netflow5, netflow9, ipfix, sflow5), when first and last heard, datagrams and records, the sampling rate, and which node receives them.",
			noNode: true,
			run: func(c *mcpCtx) (any, error) {
				b, err := c.get("/api/flow/exporters")
				return asAny(b), err
			}},
		{name: "flow_status", title: "Flow collector status",
			desc:   "The state of the flow collector on every node: what it listens on, datagrams and records received, bad or refused packets, data that arrived before its template (no_template), flows over the key limit (overflow), what is stored and how many templates it knows.",
			noNode: true,
			run: func(c *mcpCtx) (any, error) {
				b, err := c.get("/api/flow/status")
				return asAny(b), err
			}},
	}
}
