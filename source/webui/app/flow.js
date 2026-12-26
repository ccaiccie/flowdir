"use strict";
// FlowDirector web GUI: the flow page.

// ── Flow, Monitor  (CLI: --flow, --flow-top; API: GET /api/flow/report) ──────────
// Where the traffic goes: a stacked chart of the biggest talkers over time, the ranked list under it (click an address, a service
// or an exporter to look at just that), and the exporters that are sending.  The numbers come from the whole cluster; each report
// is one call to /api/flow/report (flow_api.go).
VIEWS.flow = (() => {
  const SVGNS = "http://www.w3.org/2000/svg";
  const sv = (tag, attrs, ...kids) => {
    const el = document.createElementNS(SVGNS, tag);
    for (const [k, v] of Object.entries(attrs || {})) {
      if (v == null || v === false) continue;
      if (k.startsWith("on")) el.addEventListener(k.slice(2), v); else el.setAttribute(k, v);
    }
    for (const kid of kids.flat(Infinity)) if (kid != null) el.append(kid.nodeType ? kid : document.createTextNode(String(kid)));
    return el;
  };
  const RANGES = [["15m", "15 Min"], ["1h", "1 Hour"], ["6h", "6 Hours"], ["1d", "1 Day"], ["7d", "7 Days"], ["30d", "30 Days"], ["90d", "90 Days"], ["all", "All"]];
  const BYS = [["conversation", "Conversations"], ["host", "Hosts"], ["src", "Sources"], ["dst", "Destinations"], ["service", "Services"], ["protocol", "Protocols"],
    ["flow", "Flows"], ["exporter", "Exporters"], ["interface", "Interfaces"], ["vni", "VXLAN VNIs"], ["vtep", "VXLAN tunnels"]];
  const METRICS = [["bytes", "Bytes"], ["packets", "Packets"], ["flows", "Flows"]];
  const NEXT = { host: "conversation", src: "dst", dst: "src", conversation: "service", service: "host", protocol: "service", exporter: "host", interface: "host", vni: "conversation", vtep: "vni" };
  const TOP = 8;   // the groups the chart draws; the rest of the traffic is "Other"
  // what the page keeps when it is left and come back to
  const kept = { range: "15m", by: "conversation", metric: "bytes", filter: "" };
  // An address like #flow?filter=exporter%3D10.0.5.1&range=1h&by=host opens the page already set (a link from another page); unknown names and values are ignored.
  if (/^#flow\?/.test(location.hash)) {
    const q = new URLSearchParams(location.hash.slice(6));
    if (RANGES.some(([id]) => id === q.get("range"))) kept.range = q.get("range");
    if (BYS.some(([id]) => id === q.get("by"))) kept.by = q.get("by");
    if (METRICS.some(([id]) => id === q.get("metric"))) kept.metric = q.get("metric");
    if (q.get("filter")) kept.filter = q.get("filter").slice(0, 500);
  }

  const bytes = (v) => { let f = Number(v) || 0; for (const u of ["B", "KiB", "MiB", "GiB", "TiB", "PiB"]) { if (f < 1024 || u === "PiB") return (u === "B" ? f : f.toFixed(f < 10 ? 2 : 1)) + " " + u; f /= 1024; } return ""; };
  const bits = (v) => (v >= 1e9 ? (v / 1e9).toFixed(2) + " Gb/s" : v >= 1e6 ? (v / 1e6).toFixed(v >= 1e8 ? 0 : 2) + " Mb/s" : v >= 1e3 ? (v / 1e3).toFixed(v >= 1e5 ? 0 : 1) + " kb/s" : Math.round(v) + " b/s");
  const plain = (v, unit) => (v >= 1e6 ? (v / 1e6).toFixed(2) + " M" : v >= 1e3 ? (v / 1e3).toFixed(v >= 1e5 ? 0 : 1) + " k" : (v < 10 && v > 0 ? v.toFixed(1) : Math.round(v)) + " ") + unit;
  const count = (v) => (Number(v) || 0).toLocaleString();
  const niceMax = (v) => {
    if (v <= 0) return 1;
    const p = Math.pow(10, Math.floor(Math.log10(v)));
    for (const m of [1, 2, 2.5, 5, 10]) if (m * p >= v) return m * p;
    return 10 * p;
  };
  const stamp = (sec, long) => {
    const d = new Date(sec * 1000);
    const hm = d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hour12: false });
    return long ? d.toLocaleDateString([], { month: "short", day: "numeric" }) + " " + hm : hm;
  };
  const ago = (u) => { const s = Math.max(0, Math.floor(Date.now() / 1000 - u)); return s < 90 ? s + " s ago" : s < 5400 ? Math.round(s / 60) + " min ago" : s < 172800 ? Math.round(s / 3600) + " h ago" : Math.round(s / 86400) + " d ago"; };
  const metricOf = (r) => (kept.metric === "packets" ? r.packets : kept.metric === "flows" ? r.flows : r.bytes);
  const metricText = (v) => (kept.metric === "bytes" ? bytes(v) : count(v));
  const rateUnit = () => (kept.metric === "bytes" ? "b/s" : kept.metric === "packets" ? "pkt/s" : "flows/s");
  const rateText = (v) => (kept.metric === "bytes" ? bits(v) : plain(v, rateUnit()));
  const rowId = (g) => JSON.stringify(Object.keys(g || {}).sort().map((k) => [k, g[k]]));

  const SPAN = { "15m": 900, "1h": 3600, "6h": 6 * 3600, "1d": 86400, "7d": 7 * 86400, "30d": 30 * 86400, "90d": 90 * 86400 };   // not All: it is all there is
  let drag;   // the chart dragged through time (core.js)
  let tiles, chartBox, tableBox, rangeSel, metricSel, bySel, filterIn;
  let seq = 0, exporters = [], inflight = null, inflightKey = "", busyEl, busyText;
  let saved = [], savedBtn, saveBtn, savedMenu;   // the saved searches (settings.flow.saved, shared); the bookmark, the disk, the bookmark's list
  // A load that takes longer than BUSY_MS shows "Searching… N s" with Stop in the toolbar, and what it is replacing is dimmed until
  // the new answer comes in; a quick one shows nothing, so the page does not flicker (as on LogDirector's Logs page).
  const BUSY_MS = 700;
  let busyTimer = 0, busyTick = 0, busyFrom = 0;
  const dimmed = () => [tiles, chartBox, tableBox];
  const counting = () => { busyText.textContent = "Searching… " + Math.round((Date.now() - busyFrom) / 1000) + " s"; };
  const dim = () => { for (const b of dimmed()) { b.classList.add("qstale"); b.setAttribute("aria-busy", "true"); } };
  function busyStart(auto) {
    busyFrom = Date.now();
    if (busyTick) {   // already showing (a new filter while the last was still out): keep it up, count from now
      if (!auto) dim();
      counting(); clearInterval(busyTick); busyTick = setInterval(counting, 1000);
      return;
    }
    busyEnd();
    busyTimer = setTimeout(() => {
      busyEl.hidden = false; busyEl.classList.remove("stopped");
      if (!auto) dim();   // a refresh keeps its results bright: they are still right
      counting(); busyTick = setInterval(counting, 1000);
    }, BUSY_MS);
  }
  function busyEnd(stopped) {
    clearTimeout(busyTimer); clearInterval(busyTick); busyTimer = busyTick = 0;
    for (const b of dimmed()) if (b) { b.classList.remove("qstale"); b.removeAttribute("aria-busy"); }
    if (!busyEl) return;
    busyEl.hidden = !stopped;
    if (stopped) { busyEl.classList.add("stopped"); busyText.textContent = "Stopped"; }
  }
  // Stop: drop the report that is running (the nodes stop asking each other); what was shown before stays, and the next change loads again
  function stop() {
    if (!inflight) return;
    inflight.stopped = true; inflight.abort();
  }

  // a click adds a term to the filter (AND), and moves to the next level down
  function setFilters(next, by) {
    const term = Object.entries(next).map(([k, v]) => k + "=" + v).join(" AND ");
    const cur = kept.filter.trim();
    kept.filter = cur ? (/\b(or|\|\|)\b/i.test(cur) ? "(" + cur + ") AND " : cur + " AND ") + term : term;
    filterIn.value = kept.filter;
    if (by) { kept.by = by; bySel.value = by; }
    load();
  }
  // a click on an address, a service or an exporter: look at just that, and at the next level down
  const drill = (next) => setFilters(next, NEXT[kept.by]);

  function addr(row, key, filter) {
    const a = row.group[key], nm = (row.names || {})[key];
    return h("span", { class: "qaddr", oncontextmenu: rowMenu(netToolMenu(a)) }, h("button", { type: "button", class: "qlink mono", title: "Only " + a + " (right-click: Ping, Traceroute, Scan, Lookup, Whois)", onclick: () => drill({ [filter || "host"]: a }) }, a), nm ? h("span", { class: "muted small qname2", title: nm }, nm) : null);
  }
  const svcName = (row) => (row.names && row.names.port) || row.group.port;
  // a service is its protocol and port ("tcp/443"); in the report by service its name, if it has one, is a column of its own
  const svcId = (row) => ((row.names || {}).proto || row.group.proto) + "/" + row.group.port;
  // the Name cell of the report by service: double-click (or Enter) to name the service; Enter or leaving the box saves, Esc
  // cancels, an empty box takes the name away.  naming outlives a redraw of the table.
  let naming = null;
  function nameCell(x) {
    const id = svcId(x), nm = (x.names || {}).port || "";
    if (state.session && state.session.read_only) return nm;
    if (!naming || naming.id !== id) {
      const start = () => { naming = { id, value: nm, was: nm, err: "" }; draw(lastR); };
      return h("span", { class: "qsvcname", tabindex: "0", title: "Double-click to name", ondblclick: start, onkeydown: (e) => { if (e.key === "Enter") { e.preventDefault(); start(); } } }, nm);
    }
    const mine = naming;
    const done = () => { naming = null; draw(lastR); };
    const save = async () => {
      const name = mine.value.trim();
      if (mine.busy || naming !== mine) return;
      if (name === mine.was) { done(); return; }
      mine.busy = true;
      try {
        const r = await api("PUT", "/api/flow/services", { service: id, name });
        // the report on screen takes the new name at once (the built-in one when the name was taken away)
        for (const row of (lastR && lastR.rows) || []) if (svcId(row) === id) row.names = { ...row.names, port: name || r.builtin || undefined };
        if (naming === mine) done(); else draw(lastR);
      } catch (e) {
        mine.busy = false;
        if (e.message !== "unauthenticated" && naming === mine) { mine.err = e.message; draw(lastR); }
      }
    };
    const input = h("input", { type: "text", class: "qsvcin", value: mine.value, maxlength: "32", spellcheck: "false", autocomplete: "off", "aria-label": "Name of " + id,
      oninput: () => { mine.value = input.value; mine.err = ""; if (input.nextSibling) input.nextSibling.remove(); },
      onkeydown: (e) => { if (e.key === "Enter") { e.preventDefault(); save(); } else if (e.key === "Escape") { e.preventDefault(); done(); } },
      // a redraw takes the box away, which is not leaving it
      onblur: () => setTimeout(() => { if (input.isConnected && !mine.err) save(); }, 0) });
    setTimeout(() => { if (input.isConnected) input.focus(); }, 0);
    return h("span", {}, input, mine.err ? h("span", { class: "bad-text small" }, mine.err) : null);
  }
  function label(row) {
    const g = row.group, n = row.names || {};
    switch (kept.by) {
      case "conversation": return h("span", { class: "qconv" }, addr(row, "a"), h("span", { class: "muted" }, " ↔ "), addr(row, "b"));
      case "host": return addr(row, "host");
      case "src": return addr(row, "src", "src");
      case "dst": return addr(row, "dst", "dst");
      case "flow": return h("span", {}, addr(row, "src", "src"), h("span", { class: "muted" }, " → "), addr(row, "dst", "dst"), h("span", { class: "muted small" }, "  " + (n.proto || g.proto) + "/" + svcName(row)));
      case "service": return h("button", { type: "button", class: "qlink", title: "Only this service", onclick: () => drill({ port: g.port, proto: g.proto }) }, svcId(row));
      case "protocol": return h("button", { type: "button", class: "qlink", title: "Only this protocol", onclick: () => drill({ proto: g.proto }) }, n.proto || g.proto);
      case "exporter": return h("button", { type: "button", class: "qlink", title: "Only this exporter", onclick: () => drill({ exporter: g.exporter }) }, n.exporter || g.exporter, n.exporter ? h("span", { class: "muted small mono" }, " " + g.exporter) : null);
      case "interface": return h("button", { type: "button", class: "qlink", title: "Only this interface", onclick: () => drill({ exporter: g.exporter, interface: g.ifindex }) }, (n.exporter || g.exporter) + " ", h("span", { class: "muted small" }, (n.interface || "if " + g.ifindex) + " " + g.direction));
      case "vni": return g.vni === "none"
        ? h("button", { type: "button", class: "qlink muted", title: "Only traffic that is not VXLAN", onclick: () => drill({ vni: "none" }) }, "not VXLAN")
        : h("button", { type: "button", class: "qlink", title: "Only this VNI", onclick: () => drill({ vni: g.vni }) }, "VNI " + g.vni);
      case "vtep": return h("span", { class: "qconv" }, addr(row, "vtep_a", "vtep"), h("span", { class: "muted" }, " ⇄ "), addr(row, "vtep_b", "vtep"));
      default: return h("button", { type: "button", class: "qlink", title: "Only this AS", onclick: () => drill({ as: g.as }) }, "AS " + g.as);
    }
  }
  const labelText = (row) => {
    const g = row.group, n = row.names || {};
    switch (kept.by) {
      case "conversation": return g.a + " ↔ " + g.b;
      case "flow": return g.src + " → " + g.dst + " " + (n.proto || g.proto) + "/" + svcName(row);
      case "service": return svcId(row) + (n.port ? " " + n.port : "");
      case "protocol": return n.proto || g.proto;
      case "exporter": return n.exporter || g.exporter;
      case "interface": return (n.exporter || g.exporter) + " " + (n.interface || "if " + g.ifindex) + " " + g.direction;
      case "src_as": case "dst_as": return "AS " + g.as;
      case "vni": return g.vni === "none" ? "not VXLAN" : "VNI " + g.vni;
      case "vtep": return g.vtep_a + " ⇄ " + g.vtep_b;
      default: return g[kept.by] || "";
    }
  };

  // ── the chart: the biggest groups stacked, everything else grey on top ──
  function chart(r, rows) {
    const step = r.step_sec || 60;
    const tot = (r.series || []).find((s) => !s.group);
    const t0 = Math.floor(r.from / step) * step;
    const past = drag.moved();   // a past stretch is whole: drawn to its last full time slot, with data or without
    if (!past && (!tot || !(tot.points || []).length)) return h("div", { class: "empty" }, "No flows in this range.");
    // The axis ends at the last time slot that has data, and never on the slot still being filled (the current minute, hour …):
    // slots after the data, or half done, would draw as a fall to zero that never happened.
    const lastT = past ? r.to - step : Math.max(...tot.points.map((p) => p.t));
    const ts = [];
    for (let t = t0, now = Date.now() / 1000; t <= lastT && t + step <= now; t += step) ts.push(t);
    if (ts.length < 2) return h("div", { class: "empty" }, "Not enough data yet to draw a chart.");
    const idx = new Map(ts.map((t, i) => [t, i]));
    const val = (p) => (kept.metric === "packets" ? p.packets : kept.metric === "flows" ? p.flows : p.bytes * 8) / step;
    const fill0 = () => new Array(ts.length).fill(0);
    const totalV = fill0();
    for (const p of ((tot && tot.points) || [])) { const i = idx.get(p.t); if (i != null) totalV[i] = val(p); }
    const layers = rows.slice(0, TOP).map((row, k) => {
      const v = fill0();
      const s = (r.series || []).find((x) => x.group && rowId(x.group) === rowId(row.group));
      if (s) for (const p of (s.points || [])) { const i = idx.get(p.t); if (i != null) v[i] = val(p); }
      return { text: labelText(row), cls: "t" + (k + 1), v };
    });
    const rest = totalV.map((t, i) => Math.max(0, t - layers.reduce((a, l) => a + l.v[i], 0)));
    if (rest.some((x) => x > 0)) layers.push({ text: "Other", cls: "t-other", v: rest });
    const top = totalV.map((_, i) => layers.reduce((a, l) => a + l.v[i], 0));
    const max = niceMax(Math.max(...top));
    const W = Math.max(480, Math.round((chartBox.clientWidth || 794) - 34)), H = 250, L = axisMargin([0, 1, 2, 3, 4].map((g) => rateText((max * g) / 4)), 62), R = 12, T = 12, B = 28, pw = W - L - R, ph = H - T - B, n = ts.length;
    const x = (i) => L + (pw * i) / (n - 1);
    const y = (v) => T + ph - (ph * Math.min(v, max)) / max;
    const svg = sv("svg", { class: "qchart", viewBox: `0 0 ${W} ${H}`, role: "img", "aria-label": "Traffic over time" });
    for (let g = 0; g <= 4; g++) {
      const v = (max * g) / 4;
      svg.append(sv("line", { class: "qgrid", x1: L, x2: W - R, y1: y(v), y2: y(v) }), sv("text", { class: "qax", x: L - 6, y: y(v) + 4, "text-anchor": "end" }, rateText(v)));
    }
    const long = r.to - r.from > 20 * 3600;
    const times = chartWindow(svg, 0, H - B, W, B), lines = chartWindow(svg, L - 1, T - 3, pw + 2, ph + 6);   // what a drag moves
    chartSpan(svg, SPAN[kept.range] ? ts[n - 1] - ts[0] : 0, pw);
    // Labels sit on round clock times (every 2 minutes, 10 minutes, 3 hours, a day …), at most eight, so the gap between neighbours is always the same.
    const NICE = [60, 120, 300, 600, 900, 1800, 3600, 7200, 10800, 21600, 43200, 86400, 172800, 604800].filter((v) => v >= step && v % step === 0);
    const iv = NICE.find((v) => (ts[n - 1] - ts[0]) / v <= 7) || NICE[NICE.length - 1] || step;
    let tickAt = [];
    for (let i = 0; i < n; i++) { const d = new Date(ts[i] * 1000); if (((d.getHours() * 3600 + d.getMinutes() * 60 + d.getSeconds()) % iv === 0) && (iv < 86400 || (d.getHours() === 0 && d.getMinutes() === 0))) tickAt.push(i); }
    if (tickAt.length < 2) tickAt = [0, n - 1];
    for (const i of tickAt) {
      const xi = x(i);
      times.append(sv("text", { class: "qax", x: xi, y: H - 8, "text-anchor": xi < L + 22 ? "start" : xi > W - R - 22 ? "end" : "middle" }, stamp(ts[i], long)));
    }
    // each layer is the band between the layers below it and itself
    let below = fill0();
    for (const l of layers) {
      const upper = below.map((b, i) => b + l.v[i]);
      let d = "M" + x(0).toFixed(1) + "," + y(upper[0]).toFixed(1);
      for (let i = 1; i < n; i++) d += "L" + x(i).toFixed(1) + "," + y(upper[i]).toFixed(1);
      for (let i = n - 1; i >= 0; i--) d += "L" + x(i).toFixed(1) + "," + y(below[i]).toFixed(1);
      lines.append(sv("path", { class: "qarea " + l.cls, d: d + "Z" }));
      below = upper;
    }
    const cross = sv("line", { class: "qcross hidden", y1: T, y2: T + ph });
    const tip = sv("g", { class: "qtip hidden" });
    const rowsN = layers.length + 1;
    const tipBg = sv("rect", { class: "qtipbg", rx: 6, width: 330, height: 26 + 17 * rowsN });
    const tipHead = sv("text", { class: "qtiph", x: 10, y: 17 });
    const tipRows = layers.map((l, k) => sv("g", { transform: `translate(10 ${36 + 17 * k})` }, sv("rect", { class: l.cls + " sw", width: 10, height: 10, y: -9, rx: 2 }), sv("text", { class: "qtipt", x: 16, y: 0 }, "")));
    const tipTotal = sv("text", { class: "qtiph", x: 10, y: 36 + 17 * layers.length }, "");
    tip.append(tipBg, tipHead, ...tipRows, tipTotal);
    const hit = sv("rect", { class: "qhit", x: L, y: T, width: pw, height: ph,
      onmousemove: (e) => {
        const b = svg.getBoundingClientRect();
        const px = ((e.clientX - b.left) / b.width) * W;
        const i = Math.max(0, Math.min(n - 1, Math.round(((px - L) / pw) * (n - 1))));
        cross.setAttribute("x1", x(i)); cross.setAttribute("x2", x(i)); cross.classList.remove("hidden");
        tipHead.textContent = new Date(ts[i] * 1000).toLocaleString();
        layers.forEach((l, k) => { tipRows[k].lastChild.textContent = (l.text.length > 34 ? l.text.slice(0, 33) + "…" : l.text) + ": " + rateText(l.v[i]); });
        tipTotal.textContent = "Total: " + rateText(top[i]);
        const tx = x(i) > W / 2 ? x(i) - 340 : x(i) + 12;
        tip.setAttribute("transform", `translate(${tx} ${T + 6})`); tip.classList.remove("hidden");
      },
      onmouseleave: () => { cross.classList.add("hidden"); tip.classList.add("hidden"); } });
    svg.append(...(hoverOn ? [cross, hit, tip] : [sv("rect", { class: "qhit", x: L, y: T, width: pw, height: ph })]));   // Configure ▸ Settings ▸ General ▸ Flow ▸ Chart mouseover
    const csv = () => [["Time (UTC)", ...layers.map((l) => l.text + " (" + rateUnit() + ")"), "Total (" + rateUnit() + ")"],
      ...ts.map((t, i) => [csvIso(t), ...layers.map((l) => csvNum(l.v[i])), csvNum(top[i])])];
    return { svg, csv };
  }

  let lastR = null, lastW = 0, hoverOn = true, hoverAt = 0;
  function draw(r) {
    lastR = r; lastW = chartBox.clientWidth;
    const rows = r.rows || [];
    const t = r.total;
    const secs = Math.max(1, r.to - r.from);
    const live = exporters.filter((e) => e.last_seen >= r.from);
    const tile = (cls, label, value, sub) => h("div", { class: "qtile " + cls }, h("div", { class: "qv" }, value), h("div", { class: "qs" }, sub || " "), h("div", { class: "ql" }, label));
    clear(tiles).append(
      tile("t1", "Traffic", bytes(t.bytes), bits((t.bytes * 8) / secs) + " average"),
      tile("t2", "Packets", count(t.packets), plain(t.packets / secs, "pkt/s") + " average"),
      tile("t3", "Flows", count(t.flows), r.deduplicated ? "each counted once" : "every exporter's"),
      tile("t4", "Exporters", String(new Set(live.map((e) => e.addr)).size), "sent in this range"));
    const c = chart(r, rows);
    // with a middle (the filter box): three zones, the two sides of equal width, so the box stays where it is whatever the title,
    // the nodes' state or the CSV button beside it (that one hidden in place when there is nothing to save)
    const head = (title, extra, csv, mid) => mid
      ? h("header", { class: "bar qtopbar" }, h("span", { class: "qtb-left" }, h("h2", {}, tc(title)), extra), mid,
        h("span", { class: "qtb-right" }, csv ? csvButton(title, csv) : h("span", { class: "qinvis" }, csvButton(title, () => []))))
      : h("header", { class: "bar" }, h("h2", {}, tc(title)), extra, h("span", { class: "grow" }), csv ? csvButton(title, csv) : null);
    clear(chartBox).append(h("div", { class: "card" }, head("Traffic over time", null, c.csv),
      h("div", { class: "body" }, c.csv ? c.svg : c)));
    const nodeErr = (r.node_errors || []).length ? h("span", { class: "bad-text small", title: r.node_errors.map((e) => e.node + ": " + e.error).join("\n") }, " " + r.node_errors.length + " of " + r.nodes + " nodes did not answer") : null;
    // how many nodes answered, with how long each took on hover (as on Logs), then the report's note
    const times = r.node_ms || [];
    const nodeSt = !nodeErr && r.nodes > 1 && times.length ? h("span", { class: "muted small", title: times.map((x) => x.node + ": " + count(x.ms) + " ms").join("\n") }, " " + r.nodes + " nodes") : null;
    const note = r.note && !nodeErr ? h("span", { class: "muted small", title: r.note }, " ⓘ") : null;
    const byName = (BYS.find(([id]) => id === kept.by) || [, ""])[1];
    // a conversation is two addresses: two columns, so the addresses line up row under row (one column let the second start wherever the first ended)
    // a flow is two addresses and a service: three columns, so the service lines up row under row too
    const svcText = (x) => ((x.names || {}).proto || x.group.proto) + "/" + svcName(x);
    const svcCell = (x) => h("button", { type: "button", class: "qlink", title: "Only this service", onclick: () => drill({ port: x.group.port, proto: x.group.proto }) }, svcText(x));
    const cols = kept.by === "conversation" ? [["Host A", (x) => addr(x, "a"), (x) => x.group.a], ["Host B", (x) => addr(x, "b"), (x) => x.group.b]]
      : kept.by === "flow" ? [["Source", (x) => addr(x, "src", "src"), (x) => x.group.src], ["Destination", (x) => addr(x, "dst", "dst"), (x) => x.group.dst], ["Service", svcCell, svcText, "qc-svc"]]
      : kept.by === "service" ? [[byName, label, svcId, "qc-port"], ["Name", nameCell, (x) => (x.names || {}).port || ""]]
      : [[byName, label, labelText]];
    const csvRows = () => [[...cols.map((c) => c[0]), "Bytes", "Packets", "Flows", "Share (%)", "Average (bits/s)"],
      ...rows.map((x) => [...cols.map((c) => c[2](x)), x.bytes, x.packets, x.flows, csvNum(x.share_pct), csvNum(x.avg_bits_per_sec)])];
    const body = rows.length
      ? h("div", { class: "scroll" }, h("table", { class: "qflows" },   // fixed widths: the columns do not move from report to report
        h("thead", {}, h("tr", {}, h("th", {}, ""), ...cols.map((c) => h("th", { class: c[3] || null }, c[0])), h("th", { class: "num qc-bytes" }, "Bytes"), h("th", { class: "qc-share" }, "Share"), h("th", { class: "num qc-avg" }, "Average"), h("th", { class: "num qc-pkts" }, "Packets"), h("th", { class: "num qc-flows" }, "Flows"))),
        h("tbody", {}, rows.map((x, k) => {
          const share = h("span", { class: "qshare " + (k < TOP ? "t" + (k + 1) : "t-other") }, h("span", { class: "qfill" }));
          share.firstChild.style.width = Math.max(0, Math.min(100, x.share_pct || 0)) + "%";
          return h("tr", {}, h("td", {}, h("span", { class: "sw " + (k < TOP ? "t" + (k + 1) : "t-other") })),
            ...cols.map((c) => h("td", { class: "qnamec", title: c[2](x) }, c[1](x))),
            h("td", { class: "num" }, bytes(x.bytes)), h("td", { class: "qsharec" }, share, h("span", { class: "small" }, " " + (x.share_pct || 0).toFixed(1) + "%")),
            h("td", { class: "num" }, bits(x.avg_bits_per_sec || 0)), h("td", { class: "num" }, count(x.packets)), h("td", { class: "num" }, count(x.flows)));
        }),
        r.other ? h("tr", { class: "muted" }, h("td", {}, h("span", { class: "sw t-other" })), h("td", { colspan: cols.length > 1 ? String(cols.length) : null }, "Everything smaller"), h("td", { class: "num" }, bytes(r.other.bytes)), h("td", {}, ""), h("td", {}, ""), h("td", { class: "num" }, count(r.other.packets)), h("td", { class: "num" }, count(r.other.flows))) : null)))
      : h("div", { class: "empty" }, "No flows in this range.");
    // the filter box lives in this card's header, which is built again on every report: keep the cursor where it was
    const typingNow = document.activeElement === filterIn, at0 = filterIn.selectionStart, at1 = filterIn.selectionEnd;
    clear(tableBox).append(h("div", { class: "card" }, head("Top " + byName, [nodeErr, nodeSt, note], rows.length ? csvRows : null, h("span", { class: "qfiltbox" }, filterIn, savedBtn, saveBtn)), h("div", { class: "body flush" }, body)));
    if (typingNow) { filterIn.focus(); try { filterIn.setSelectionRange(at0, at1); } catch (_) { /* not a text box */ } }
  }

  // ── saved searches (settings.flow.saved, shared): the bookmark lists them and opens one, the disk names what the page shows; both
  // sit right after the filter box, the bookmark first (as on LogDirector's Logs page) ──
  const savedOf = () => ({ filter: kept.filter.trim(), range: kept.range, by: kept.by, metric: kept.metric });
  const DEF = { range: "15m", by: "conversation", metric: "bytes", filter: "" };
  const sameAs = (x) => { const c = savedOf(); return Object.keys(c).every((k) => (x[k] || DEF[k]) === c[k]); };
  function drawSaved() {
    if (!savedBtn) return;
    const cur = saved.find(sameAs);
    savedBtn.classList.toggle("cur", !!cur);   // a filled bookmark: what the page shows is a saved search
    savedBtn.title = cur ? "Saved search: " + cur.name : saved.length ? "Saved searches" : "No saved searches";
    saveBtn.title = cur ? "Rename or delete the saved search " + cur.name : "Save what the page shows, under a name every user sees";
    saveBtn.hidden = !!(state.session && state.session.read_only);
    if (savedMenu) openSavedMenu();   // open while the list changed: draw it again
  }
  // the list under the bookmark: name, and what it holds below it; ✓ on the one the page shows. Esc, a click elsewhere, the window
  // losing focus or changing size close it; up and down move through it.
  function closeSavedMenu(refocus) {
    if (!savedMenu) return;
    savedMenu.remove(); savedMenu = null;
    savedBtn.setAttribute("aria-expanded", "false");
    document.removeEventListener("click", savedMenuClick, true);
    document.removeEventListener("keydown", savedMenuKey, true);
    window.removeEventListener("blur", closeSavedMenuNow);
    window.removeEventListener("resize", closeSavedMenuNow);
    if (refocus && savedBtn.isConnected) savedBtn.focus();
  }
  const closeSavedMenuNow = () => closeSavedMenu(false);
  const savedMenuClick = (e) => { if (savedMenu && !savedMenu.contains(e.target) && !savedBtn.contains(e.target)) closeSavedMenu(false); };
  const savedMenuKey = (e) => {
    if (e.key === "Escape") { e.preventDefault(); closeSavedMenu(true); return; }
    if (e.key !== "ArrowDown" && e.key !== "ArrowUp") return;
    const items = [...savedMenu.querySelectorAll("button")];
    if (!items.length) return;
    e.preventDefault();
    const i = items.indexOf(document.activeElement);
    items[(i + (e.key === "ArrowDown" ? 1 : items.length - 1)) % items.length].focus();
  };
  function openSavedMenu() {
    const again = !!savedMenu;
    if (savedMenu) { savedMenu.remove(); savedMenu = null; }
    const cur = saved.find(sameAs);
    const list = saved.slice().sort((a, b) => a.name.localeCompare(b.name));
    savedMenu = h("div", { class: "cv-menu qsaved-menu", role: "menu", "aria-label": "Saved searches" }, list.length
      ? list.map((x) => h("button", { type: "button", role: "menuitemradio", "aria-checked": String(x === cur), class: x === cur ? "cur" : "",
        onclick: () => { closeSavedMenu(true); openSaved(x); } }, h("span", { class: "qsaved-name" }, x === cur ? "✓ " + x.name : x.name), h("span", { class: "muted small" }, savedText(x))))
      : [h("div", { class: "qsaved-none muted small" }, "No saved searches")]);
    document.body.append(savedMenu);
    const br = savedBtn.getBoundingClientRect(), r = savedMenu.getBoundingClientRect();
    savedMenu.style.left = Math.max(4, Math.min(br.right - r.width, window.innerWidth - r.width - 4)) + "px";   // right edge under the bookmark
    savedMenu.style.top = (br.bottom + r.height + 6 <= window.innerHeight ? br.bottom + 4 : Math.max(4, br.top - r.height - 4)) + "px";
    savedBtn.setAttribute("aria-expanded", "true");
    if (again) return;
    const first = savedMenu.querySelector("button.cur") || savedMenu.querySelector("button");
    if (first) first.focus();
    document.addEventListener("click", savedMenuClick, true);
    document.addEventListener("keydown", savedMenuKey, true);
    window.addEventListener("blur", closeSavedMenuNow);
    window.addEventListener("resize", closeSavedMenuNow);
  }
  function savedText(x) {
    const nm = (list, id, def) => (list.find((y) => y[0] === (id || def)) || [, id])[1];
    return [x.filter || "all traffic", nm(RANGES, x.range, "15m"), nm(BYS, x.by, "conversation"), nm(METRICS, x.metric, "bytes")].join(" · ");
  }
  async function loadSaved() {
    try { saved = (await api("GET", "/api/flow/saved")).saved || []; } catch (_) { saved = []; }
    drawSaved();
  }
  function openSaved(x) {
    kept.filter = x.filter || ""; kept.range = x.range || "15m"; kept.by = x.by || "conversation"; kept.metric = x.metric || "bytes";
    drag.reset();
    filterIn.value = kept.filter; rangeSel.value = kept.range; bySel.value = kept.by; metricSel.value = kept.metric;
    load();
  }
  function saveDialog() {
    kept.filter = filterIn.value.trim();   // what the box shows, even typed a moment ago
    const cur = saved.find(sameAs);
    const name = h("input", { type: "text", value: cur ? cur.name : "", placeholder: "backups at night", spellcheck: "false", autocomplete: "off", maxlength: "64" });
    const what = h("p", { class: "muted small" }, savedText(savedOf()));
    const hint = h("span", { class: "hint" });
    const err = h("span", { class: "bad-text" });
    const clash = () => saved.find((x) => x.name.toLowerCase() === name.value.trim().toLowerCase());
    const upd = () => { const c = clash(); hint.textContent = c && c !== cur ? "Replaces the saved search " + c.name + "." : c ? "Saves it again with what the page shows now." : ""; };
    name.oninput = upd; upd();
    const call = async (body, close) => {
      try { saved = (await api("PUT", "/api/flow/saved", body)).saved || []; drawSaved(); close(); }
      catch (e) { if (e.message !== "unauthenticated") err.textContent = e.message; }
    };
    dialog(cur ? "Saved search " + cur.name : "Save this search", (close) => {
      const form = h("form", { class: "qsaveform", onsubmit: (e) => {
        e.preventDefault();
        const n = name.value.trim();
        if (!n || n.length > 64) { err.textContent = "Name: 1 to 64 characters."; return; }
        call({ save: { name: n, ...savedOf() }, ...(cur && cur.name.toLowerCase() !== n.toLowerCase() ? { rename: cur.name } : {}) }, close);
      } },
      h("div", { class: "grid" }, h("label", { class: "f wide" }, "Name", name, hint)), what,
      h("div", { class: "toolbar right" }, err, h("span", { class: "grow" }),
        cur ? h("button", { type: "button", class: "btn danger", onclick: () => call({ delete: cur.name }, close) }, "Delete") : null,
        h("button", { type: "submit", class: "btn primary" }, "Save"), h("button", { type: "button", class: "btn", onclick: close }, "Cancel")));
      return [form];
    });
    name.focus();
  }

  // load: a new one drops the one still running (typing a filter starts one at every pause; over a long range each can take a while)
  async function load(auto) {
    const past = drag.moved();
    const p = new URLSearchParams({ by: kept.by, metric: kept.metric, ...(past ? { from: past.from, to: past.to } : { range: kept.range }), limit: "20", series: "1" });
    if (kept.filter.trim()) p.set("filter", kept.filter.trim());
    if (inflight && (auto || inflightKey === p.toString())) return;   // a refresh while one is out, or the same again: let it finish
    const my = ++seq;
    if (inflight) inflight.abort();
    const ctl = inflight = new AbortController();
    inflightKey = p.toString();
    drawSaved();
    busyStart(auto);
    if (Date.now() - hoverAt > 60000) {   // settings.flow.chart_hover, read again a minute after it was last read
      hoverAt = Date.now();
      try { hoverOn = (((((await api("GET", "/api/config")).config || {}).settings || {}).flow || {}).chart_hover) !== false; } catch (_) { /* it stays as it was */ }
    }
    try {
      const [rep, ex] = await Promise.all([api("GET", "/api/flow/report?" + p.toString(), undefined, false, false, ctl.signal), api("GET", "/api/flow/exporters", undefined, false, false, ctl.signal)]);
      if (my !== seq) return;
      exporters = (ex.data && ex.data.exporters) || [];
      setBad("");
      if (!drag.draw()) return;   // not from under the pointer
      draw(rep.data);
    } catch (e) {
      if (e.message === "unauthenticated" || e.name === "AbortError") return;
      // the box is in the list card's header: when no report has been drawn yet, give it a header to sit in
      if (!filterIn.isConnected) clear(tableBox).append(h("div", { class: "card" }, h("header", { class: "bar qtopbar" }, h("span", { class: "qtb-left" }, h("h2", {}, "Top")), h("span", { class: "qfiltbox" }, filterIn, savedBtn, saveBtn), h("span", { class: "qtb-right" }))));
      setBad(e.message);
    } finally { if (inflight === ctl) { inflight = null; busyEnd(ctl.stopped); } }
  }

  // live: the report follows the box a moment after the last key
  let typing = 0;
  function applyFilter(now) {
    clearTimeout(typing);
    const go = () => { if (filterIn.value.trim() !== kept.filter) { kept.filter = filterIn.value.trim(); load(); } };
    if (now) { kept.filter = filterIn.value.trim(); load(); }   // Enter: the report again even when the text is the same (the newest; as ↻)
    else typing = setTimeout(go, 350);
  }
  // a filter that is not understood is no text beside the box: the box turns red and says why when the mouse rests on it
  function setBad(msg) { filterIn.classList.toggle("qbad", !!msg); filterIn.title = msg || ""; filterIn.setAttribute("aria-invalid", msg ? "true" : "false"); }
  function press(map, id) { for (const [k, b] of map) b.setAttribute("aria-pressed", k === id ? "true" : "false"); }

  return {
    mount(main) {
      exporters = [];
      rangeSel = h("select", { "aria-label": "Time range", onchange: () => { kept.range = rangeSel.value; drag.reset(); load(); } }, RANGES.map(([id, text]) => h("option", { value: id }, text)));
      rangeSel.value = kept.range;
      metricSel = h("select", { "aria-label": "Measure", onchange: () => { kept.metric = metricSel.value; load(); } }, METRICS.map(([id, text]) => h("option", { value: id }, text)));
      metricSel.value = kept.metric;
      bySel = h("select", { "aria-label": "Group by", onchange: () => { kept.by = bySel.value; load(); } }, BYS.map(([id, text]) => h("option", { value: id }, text)));
      bySel.value = kept.by;
      filterIn = h("input", { type: "text", class: "qfilter", placeholder: "10.1.*.* AND !port=53   *.example.com", "aria-label": "Filter", spellcheck: "false", autocomplete: "off",
        oninput: () => applyFilter(false), onkeydown: (e) => { if (e.key === "Enter") applyFilter(true); } });
      if (state.prefill.flow != null) { kept.filter = state.prefill.flow; state.prefill.flow = null; }   // sent here from the Topology page: one exporter's traffic
      filterIn.value = kept.filter;
      // a floppy disk and a bookmark, drawn in the text colour (as on LogDirector's Logs page)
      const disk = sv("svg", { class: "qsave-ico", viewBox: "0 0 16 16", "aria-hidden": "true", focusable: "false" },
        sv("path", { d: "M2.5 1.5h9l3 3v9a1 1 0 0 1-1 1h-11a1 1 0 0 1-1-1v-11a1 1 0 0 1 1-1z" }),
        sv("path", { d: "M4.5 1.5v4h6v-4" }), sv("rect", { x: "4.5", y: "9", width: "7", height: "5.5", rx: ".5" }));
      saveBtn = h("button", { type: "button", class: "qsave", "aria-label": "Save search", onclick: saveDialog }, disk);
      const mark = sv("svg", { class: "qsave-ico qmark", viewBox: "0 0 16 16", "aria-hidden": "true", focusable: "false" }, sv("path", { d: "M4 2.5h8v11.5l-4-3-4 3z" }));
      savedBtn = h("button", { type: "button", class: "qsave", "aria-label": "Saved searches", "aria-haspopup": "menu", "aria-expanded": "false",
        onclick: () => { if (savedMenu) closeSavedMenu(true); else openSavedMenu(); } }, mark);
      tiles = h("div", { class: "qtiles" }); chartBox = h("div", {}); tableBox = h("div", {});
      // the chart is drawn at the width it has, so its text stays the size of the page's text; drawn again when that width changes
      if (window.ResizeObserver) { let tm = 0; new ResizeObserver(() => { clearTimeout(tm); tm = setTimeout(() => { if (lastR && !drag.hold() && Math.abs(chartBox.clientWidth - lastW) > 24) draw(lastR); }, 150); }).observe(chartBox); }
      busyText = h("span", {});
      busyEl = h("span", { class: "qbusy", role: "status", hidden: true }, h("span", { class: "qspin", "aria-hidden": "true" }), busyText,
        h("button", { type: "button", class: "qstop", title: "Stop this report; what was shown before stays", "aria-label": "Stop report", onclick: stop }, "✕"));
      // a circular arrow: the same report again, for the newest (the page does not reload by itself; as on LogDirector's Logs page)
      const again = sv("svg", { class: "qsave-ico qagain", viewBox: "0 0 16 16", "aria-hidden": "true", focusable: "false" },
        sv("path", { d: "M13.5 8a5.5 5.5 0 1 1-1.6-3.9" }), sv("path", { d: "M12.2 1.6v2.9h-2.9" }));
      const refreshBtn = h("button", { type: "button", class: "qsave qrefresh", title: "Report again for the newest", "aria-label": "Refresh", onclick: () => load() }, again);
      drag = dragRange({ secs: () => SPAN[kept.range] || 0, snap: (s) => flowPast.snap(s), load: () => load(), now: () => load() });
      drag.attach(chartBox);
      flowPast.learn({ first: () => drag.first(() => (kept.range === "15m" ? Math.max(flowPast.oldest, flowPast.minutes()) : flowPast.oldest)) });   // a quarter of an hour needs the minutes
      const bar = h("div", { class: "toolbar qbar" },
        rangeSel, bySel, metricSel, refreshBtn, drag.at, busyEl);
      main.append(bar, tiles, h("div", { class: "hosttables flowwide" }, chartBox, tableBox));
      load();
      loadSaved();
    },
    // No reload on a timer: the report changes only when you change the range, grouping, measure or filter, press ↻, or Enter in
    // the filter box.
    async poll() {},
    leave() { if (inflight) inflight.abort(); inflight = null; busyEnd(); closeSavedMenu(false); },
  };
})();
