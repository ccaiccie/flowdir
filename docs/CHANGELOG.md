# Changelog

## [v100] - 2026-12-29 — Contents first in the README

### Changed
- README: the table of contents comes right after the introduction, before **Features**, and lists every section.

### Verified
- The order and the links of the table of contents, and the build for linux/amd64. No code changed.

## [v99] - 2026-12-29 — A list of the features in the README

### Added
- README: a **Features** section near the top, with everything FlowDirector does in short lines, grouped, with links to the details.

### Verified
- The features against the program's menus, settings, alert rules, MCP tools and help; every link inside the README; `gofmt`, `go vet`, `go test ./...` and the builds for linux/amd64 and arm64. No code changed.

## [v98] - 2026-12-28 — The sign-in box shakes everywhere

### Fixed
- The sign-in box did not shake after a wrong password in a browser that asks for less motion, as it does when the animations of the desktop are off. It shakes there too.

### Verified
- `gofmt`, `go vet`, the tests of the main package and of the web server, builds for linux/amd64, arm64, arm, 386 and riscv64, `node --check`, and the sign-in page in Chrome, with and
  without less motion asked for.

### Not verified
- Firefox.

## [v97] - 2026-12-28 — Where the sign-in page says it failed

### Changed
- *Login failed*, and what else the sign-in page has to say, is under the box and not in it. The box does not move when it comes.

### Verified
- `gofmt`, `go vet`, the tests of the main package and of the web server, builds for linux/amd64, arm64, arm, 386 and riscv64, `node --check`, and the sign-in page in Chrome.

## [v96] - 2026-12-28 — Login failed

### Changed
- A refused sign-in says **Login failed** and no more. The reason is in the log, as before.

### Verified
- `gofmt`, `go vet`, the tests of the main package and of the web server, builds for linux/amd64, arm64, arm, 386 and riscv64.

## [v95] - 2026-12-28 — Product names, the short ones

### Changed
- The short names of DNSDirector, NTPDirector and NetworkDirector, and those written with a space, are gone too: every text says the one name.

### Added
- The sign-in window shakes when the name or the password is wrong, but not where the system asks for less motion.

### Verified
- `gofmt`, `go vet`, `go test ./...`, builds for linux/amd64, arm64, arm, 386 and riscv64, `node --check`, and the sign-in page in Chrome.

## [v94] - 2026-12-28 — Product names

### Changed
- The products are called **DNSDirector**, **NTPDirector** and **NetworkDirector** everywhere, not by their longer names, older entries here included.

### Removed
- The line *Sign in with your system account* on the sign-in page.

### Verified
- `gofmt`, `go vet`, `go test ./...`, builds for linux/amd64, arm64, arm, 386 and riscv64, `node --check`, and the sign-in page in Chrome.

## [v93] - 2026-12-27 — No secrets in the change summaries

### Fixed
- The one-line summary of a configuration change, in Operate ▸ History and in the log, could show a secret or the start of one: the LDAP bind
  password, a single sign-on client secret, the mail password or the address of a webhook in the alert settings. It now says only that it changed,
  and shows the host alone of a web address. Summaries and log lines kept from before are not rewritten.

### Verified
- `gofmt`, `go vet`, `go test -race ./...`, `CGO_ENABLED=0` vet; builds for linux/amd64, arm64, arm, 386 and riscv64. The summary itself in a unit test.

## [v92] - 2026-12-26 — Dates after the refresh button

### Changed
- Flows: the dates of a dragged chart, and Now, stand to the right of the refresh button, so the menus keep their places when they appear.

### Verified
- `gofmt`, `go vet`, `go test ./internal/web ./internal/core`, `node --check`; seen in Chromium. The full race tests were run on v91; only the order of
  the bar and one sentence of the help changed since.

## [v91] - 2026-12-26 — Drag the charts back in time

### Added
- Drag a chart to the right to look further back, and to the left to come forward again. The range keeps its length and all charts of the page
  move together; the dates and a **Now** link stand beside the range. It stops at now and at the oldest numbers kept, and stays where it was
  left until Now or another range is picked. With Custom the two date fields move.
- Monitor ▸ Node. `/api/host` answers with `oldest`, of any node when it is the cluster's.
- Flows: the chart, with the tiles and the list. Minutes are kept for 6 hours (`minute_hours`) and whole hours after that, so a stretch that
  starts before them is moved to the nearest whole hour, and 15 minutes goes no further back than the minutes. All cannot be dragged.
- Monitor ▸ Exporters: the four charts and the tiles.
- Monitor ▸ MCP: the two charts, with the tiles and the tables. `GET /api/mcpusage?window=…&to=UNIX` is a window that ends then; the answer has
  `oldest`. The hours are kept for 8 days.

### Changed
- Monitor ▸ Node and Exporters show at most two charts to a line.

### Verified
- `gofmt`, `go vet`, `go test -race ./...`, `CGO_ENABLED=0` vet; builds for linux/amd64, arm64, arm, 386 and riscv64. `node --check` and ESLint
  `no-undef` over the scripts.
- In Chromium with the daemon running and a PAM sign-in, on a wide screen in the dark theme, with made-up history given to the page: each page
  above dragged back, dragged forward to now, and brought back with Now.

### Not verified
- Touch screens; more than one node; weeks of real history.

## [v90] - 2026-12-24 — Ctrl-click a chevron: all of them

### Added
- Ctrl-click (⌘-click on a Mac) on a chevron opens or closes all of them: the headings of the sidebar, and the cards and lines of a page that
  fold. The one clicked says which way. The sidebar then keeps all headings open from page to page, until a heading is clicked without Ctrl.

### Verified
- `gofmt`, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0` vet and tests; builds for linux/amd64, arm64, arm, 386 and riscv64
  (cross-builds have no PAM; only the native amd64 build does). `node --check` and ESLint `no-undef` over the scripts.
- In Chromium with the daemon running and a PAM sign-in: the sidebar and the cards of Configure ▸ Web GUI.

### Not verified
- ⌘-click on a Mac; more than one node.

## [v89] - 2026-12-21 — The GUI on the gateways' addresses, and one sign-in for the cluster

### Added
- The gateways' addresses (each VIP, further address and anycast address, port 443 by default: `settings.mcp_port`) serve the
  GUI as well as `/mcp`. Configure ▸ Web GUI ▸ "Also on the gateways' addresses" (`web.gateway_gui`, shared, on by default)
  turns it off. **This exposes the GUI, its API and `/metrics` (under its own access rules) on those addresses after the
  upgrade.** The GUI stays on its own port on the nodes' addresses.
- A sign-in holds on every node. Sign-in, sign-out and use of a session (at most once a minute) are sent to the other nodes
  over the cluster's signed channel; a node handed a cookie it does not know asks the others once. Only the hash of the
  cookie travels. TCP connection state is not shared.

### Changed
- `TestMCPListenersFollowTheConfig` expects the GUI on a gateway address unless `web.gateway_gui` is false.
- Older versions refuse a config file that contains `gateway_gui` (saving the Web GUI page writes it): remove the key before
  going back.

### Verified
- gofmt, build, vet, race tests, vet and tests with cgo off, cross-builds for amd64, arm64, arm, 386, riscv64, `node --check`.
- Two daemons with real PAM on 127.0.0.1: a sign-in on one worked on the other, also after the other restarted with no saved
  sessions; signing out on the second ended it on both.
- One daemon with a gateway on 127.0.0.60 (lo): console, sign-in and API on `https://VIP/`; Chromium, light and dark,
  including unticking the new box (the VIP then answered 404).

### Not verified
- A failover of a real VIP between separate hosts, anycast over BGP/OSPF, IPv6, single sign-on and LDAP across nodes, and a
  rolling update from v88.

## [v88] - 2026-12-17 — BFD by address family, for BGP and OSPF

### Changed
- **The BFD list on Configure ▸ Anycast ▸ BGP is IPv4, IPv6, Both or None** (was Yes or No): it picks which neighbors, by
  their address, get BFD. `--bfd` takes the same words; `yes` and `no` still work. A node set to No stays None, one set to
  Yes stays Both.
- **Configure ▸ Anycast ▸ OSPF has a BFD list too: IPv4 (OSPFv2), IPv6 (OSPFv3), Both or None.** BFD was always on; Both is
  the default. New `--ospf-bfd` takes the same words.
- A config set to IPv4 or IPv6 (either protocol), or OSPF set to None, is refused by older versions: set Both (BGP: Both or
  None) before going back.

### Fixed
- `--bgp` and `--ospf` commands that put a setting back to its default (`--bfd both`, a `-` value) saved it but printed the
  old value.

### Verified
- gofmt, build, vet, race tests, vet and tests with cgo off, five cross-compiles, `node --check`.
- Chromium on a live daemon with real PAM and FRR 8.4.4, started on a config with BGP BFD set to No: each choice on both tabs
  left just those BFD lines in FRR's running configuration; the CLI and the help panel.

### Not verified
- With a BGP or OSPF neighbor: no BFD session was brought up.

## [v87] - 2026-12-12 — Your own service names

### Added
- Flows, grouped by service: double-click a **Name** cell (or press Enter on it) to name that protocol and port. Enter or clicking elsewhere saves, Esc cancels, an empty box goes back to the built-in name. Read-only users cannot.
- Configure ▸ Settings ▸ General ▸ Flow ▸ **Service names**: the same list as a table.
- The names are shared by the cluster (`settings.flow.services`), go before the built-in ones in Flows, `--flow-top` and the MCP flow tools, and work as `port=NAME` in the filter (that protocol and port only). `PUT /api/flow/services`.
- A name is up to 32 letters, digits, `.`, `_`, `+` or `-`, and not only digits. At most 500.

### Changed
- A configuration that holds service names is refused by v86 and older (they reject unknown keys). Name services after every node runs v87. A configuration without names is written as before.

### Verified
- `gofmt -l .`, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0` vet and test, cross-compiles for linux amd64, arm64, arm, 386 and riscv64 (cgo off, so the PAM stub), `node --check`. New tests for saving, refusing bad entries, the CSRF check and the filter.
- One real daemon with a PAM sign-in, NetFlow v5 test packets and headless Chromium (dark): naming by double-click, clearing, Esc, a refused name, the filter by name, editing in Settings, `--flow-top`.

### Not verified
- With two or more nodes, over MCP (including the hidden-words masking of names), as a read-only user, or in the light theme for the new editing box.

## [v86] - 2026-12-12 — Services: port and name in separate columns

### Changed
- Flows, grouped by service: a service with no name showed its port twice (`42044 udp/42044`, `0 icmp/0`). The **Services** column now shows protocol and port only (`udp/42044`, `icmp/0`, `tcp/443`), and the name (`https`) has its own **Name** column, empty when there is none. The CSV has the same two columns; the chart's mouseover reads `tcp/443 https`.

### Verified
- `gofmt -l .`, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0` vet and test, cross-compiles for linux amd64, arm64, arm, 386 and riscv64 (cgo off, so the PAM stub), `node --check`.
- Headless Chromium, light and dark, with a mocked API: the two columns for two unnamed services and one named.

### Not verified
- Through a real PAM sign-in and against a live collector.

## [v85] - 2026-12-11 — Flows opens set from the address

### Added
- `#flow?filter=exporter%3D10.0.5.1&range=1h&by=host&metric=bytes` opens Flows with that filter, range, grouping and measure already set, so a page elsewhere can link to one device's flows. Unknown names and values are ignored; the page behaves as before when the address has no query.

### Verified
- `node --check`; a browser run that opened the address and saw the filter box, menus and the request carry the values.

### Not verified
- Through a real login: the login form is drawn by the page itself, so the address is kept, but this was not run against a real sign-in.

## [v84] - 2026-12-07 — CodeQL alert: TSIG key-file path

### Changed
- A TSIG key-file path with `..` anywhere in it is now refused, including in a file name such as `k..key` (before, only a `..` path element was). This is the form of the check CodeQL's path-injection query recognizes (alert #10). It does not limit which absolute path an administrator can name.
- Alerts #8, #9 and #11 are not changed in code: skipping the LDAP certificate check is an administrator's setting, and the TLS check tool accepts any certificate and TLS 1.0 on purpose so it can report on them.

### Verified
- `gofmt -l .`, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0` vet and test, cross-compiles for linux amd64, arm64, arm, 386 and riscv64 (cgo off, so the PAM stub).

### Not verified
- CodeQL was not run here: whether GitHub closes alert #10 on the next scan is not confirmed.

## [v83] - 2026-12-07 — Backups leave out the collected flows

### Changed
- The nightly (and manual) backup no longer packs the collected flows. It walked the whole state directory, which holds the flow store in `flow/` by default. The `flow` folder is now skipped (with its `templates.json`, which exporters fill again), and so are rollup files anywhere else in the state directory (a `flow_dir` set inside it). A `flow_dir` outside the state directory was never backed up.
- Backups already on the servers are unchanged and go as newer ones push them past **Keep**. Restoring one made by v82 or earlier still puts its flows back in place of the node's current ones.

### Verified
- `gofmt -l .`, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0` vet and test, cross-compiles for linux amd64, arm64, arm, 386 and riscv64 (cgo off, so the PAM stub), `node --check webui/help.js`. New `TestBackupLeavesOutTheCollectedFlows` packs and unpacks an archive from a state directory holding flows.

### Not verified
- A real backup to an SFTP server from a running cluster.

## [v82] - 2026-12-04 — upgrades no longer need a reboot when the Go toolchain gets killed

- A node could fail an update with "go build failed: signal: terminated" a few seconds into the build (seen with the snap-packaged Go) and keep failing until rebooted. The updater now retries the build up to 3 times when the toolchain dies from a signal; real compile errors and the timeout still fail at once.
- The build runs in its own process group, and a non-snap Go is preferred over /snap/bin/go. The failure message names the Go binary used.

## [v81] - 2026-12-03 — An exporter that several gateways hear is reported from the one you are at

An exporter that sends to more than one gateway (a switch with a collector at each site) is heard by a node of each of them. A report made on a node that is at one of those gateways now counts the exporter only from the nodes that heard it on such a gateway: from Noida, a switch that phx and noid both hear is noid's flows, not phx's and not the two added up (the deduplication keeps one exporter's count of a flow, so it did not remove the same exporter on two nodes). Each node says which gateways heard each exporter (it already did, for the Topology page); the node that asks tells the others which exporters to leave out, by a not-term added to the filter, and for the first round of a deduplicated report too. The Node picker therefore chooses the view. A node at none of the exporter's gateways, an exporter one gateway hears, and a node that cannot say where it heard it keep counting as before, and a report that names nodes itself (node=) is not narrowed. Which exporters each node hears is asked of the cluster once in twenty seconds.

A node that leaves an exporter out does not count the "other" remainder line of its reports either (an expression never matches it).

## [v80] - 2026-12-03 — The GUI is compressed on its way to the browser

The GUI's answers to a browser are compressed with gzip when the browser says it takes it (every browser does): the page, its scripts and styles (about a megabyte in all) and the JSON of the API. Archives, images, event streams, a range of a file and answers with no body are sent as they are. Nothing to configure.

## [v79] - 2026-12-02 — Topology: Paste anycast on a gateway

Right-click an anycast address ▸ Copy ▸ Anycast address / All anycast addresses, then right-click another gateway ▸ *Paste* ▸ the same two choices. The paste was written but the gateway's menu did not list it.

## [v78] - 2026-12-02 — Drag the exporters on the topology map again

**The Exporters can be dragged again on Topology.** Their squares were always drawn by name. Drag one to another place and the order is saved with the gateway (`device_order`, the addresses, shared by the cluster); the dashed outline shows where it will land and Escape puts it back. Exporters not in the saved order come after it, by name. Dragging is off while the filter is used or the small squares are shown. Checked: the order list (test) and the scripts' syntax; not driven in a browser.

## [v77] - 2026-12-02 — The dashboard look on every page

The web UI now looks like the indir dashboard: rounded cards with the gradient line on top, stat tiles with the corner disc, and a hero ring and tiles on Alerts, Capture, Cluster, Gateways, Log, Nodes, Node, Scheduler, Updates, Users, History and the Anycast pages, with the shared page kit (`app/kit.js`) and the Dashboard styles. The Flow and Exporters pages keep their layout; their tiles and charts take the new look from the styles. No daemon behaviour changed.

Verified: every `app/*.js` passes `node --check`; Alerts and Exporters rendered in headless Chrome against stub data; go vet and go test pass; builds for amd64, arm64, arm, 386 and riscv64.

Not verified: the Flow page was not rendered (its data was not stubbed); the other ported pages were not screenshotted; a live node; the ring behaviour in a real browser. Not changed: Settings and Host pages. Not ported (indir-only): topology Recheck and the combined filter/search box.

## [v76] - 2026-12-01 — The cluster no longer splits when the primary's host is renamed

### Fixed
- **The cluster split when the primary node's host was renamed.** Members are known by name.
  - The renamed primary moved its own address to the new name. The other nodes learned the new name as a peer, but went on following the old one, which named no member any more.
  - Every node then logged "reports primary … promote exactly one node to resolve" every 5 seconds. Settings sync on the replicas failed with "the primary … is not a known peer" until a node was promoted by hand.
  - Now, when a member comes back under a new name with the same node ID and it was the primary, it stays the primary under the new name.
  - A replica that is already stuck repairs itself on the next sync, with no promotion needed. This happens only when the address it follows names no member, and a member at the same epoch says it is itself the primary. A real split between two members is still left to the operator.
  - Seen on InsightDirector (indir v39) after mondir1 and mondir2 were renamed indir1 and indir2. The cluster code is the same here.

### Verified
- `TestRenamedPrimaryIsFollowed` covers:
  - The rename carries the primary along.
  - A stuck replica follows the member that claims to be primary.
  - A claim is not followed if it comes from another epoch or from a node that is not a member.
  - A real conflict between two members is not touched.
- `gofmt`, `go build`, `go vet ./...`, `go test -race ./...`, and `node --check` of every script.

### Not verified
- On a renamed cluster of this product: the test reproduces the state found on the indir cluster.

## [v75] - 2026-11-30 — The Memory cap is flowdir's whole memory, not only its rollups

### Changed
- **Configure ▸ Settings ▸ Flow ▸ Memory cap now limits the whole flowdir process.** Before, it limited only the flow rollups held in memory, and Go's memory limit was set 5 points above it: the default 70 % let flowdir hold 75 %, and 100 % let it hold 97 %, with what else the host runs on top. LogDirector had the same design and a cluster showed hosts at 90–93 % with the cap at 50 % (fixed there in its v69). Now Go's memory limit is the cap (`ProcMemPct`, at most 92), and the rollups get the cap less the room reports need (`RollupMemPct`: 20 points, or half the cap when it is under 40). At the default, 70, flowdir stays under 70 % and keeps up to 50 % of rollups in memory (was up to 70 %, with flowdir up to 75 %); older buckets leave memory sooner and are read from their files when a report reaches back to them. The setting keeps its name and key (`settings.flow.mem_max_percent`), so no configuration changes.
- The field has a hint, and the help says what the cap covers and that what else the host runs comes on top (on a ZFS root, the ARC, which `free` counts as used).

### Added
- **Troubleshooting bundle, `system/system.txt`: "memory: where it goes".** Go's memory limit, the rollups' size in memory against their cap and how many buckets were dropped to stay under it, the Go heap (in use, taken from the OS, given back, GC cycles) and the ZFS ARC's size and maximum (`/proc/spl/kstat/zfs/arcstats`).

### Verified
- `TestGoMemLimit` (the Go limit is the cap: 70 % by default, 50 at 50, held at 92) and `TestRollupMemPctLeavesRoomUnderTheCap` (50 at the default, 30 at 50, 15 at 30, 5 at 10, 72 at 100; never above the process share). The store's cap test now expects the rollups' share.
- The new bundle section run in the sandbox (no ZFS there: it says "none").
- `gofmt`, `go vet ./...`, `go test -race ./...`, `CGO_ENABLED=0 go vet/test`, `node --check` of the changed scripts, `GOOS=linux` builds for amd64, arm64, arm, 386, riscv64.

### Not verified
- Not run on a live cluster: how far memory falls depends on the flow volume and the reports asked for.
- The ARC line was not checked against a real ZFS host.

## [v74] - 2026-11-30 — Right-click an exporter ▸ Flows

### Added
- **Flows** is the first item of an exporter's right-click menu, above Ping, Traceroute, Scan, Lookup and Whois: on Topology (full-size and small squares) and on Monitor ▸ Exporters. It opens the Flows page filtered to that exporter (`exporter=<address>`), as a left-click on a Topology square already did. The address is used, not the entry's name, so a network entry such as `any` still narrows to the one device.
- Help for Topology mentions it.

### Verified
- Headless Chromium on Monitor ▸ Exporters with mocked data: the menu reads Flows, Ping, Traceroute, Scan, Lookup, Whois; choosing Flows opens the Flows page with `exporter=10.128.254.128` in the filter box and asks for the report with that filter. No script errors.
- `node --check` of the changed scripts; `gofmt`, `go vet ./...`, `go test -race ./...`.

### Not verified
- The Topology menu was not driven in a browser (it needs a live gateway layout); it uses the same `goFlow` handler as the left-click there.

## [v73] - 2026-11-30 — Exporters told apart in reports; Flows in three columns

### Fixed
- **Every exporter was called "any".** An exporter entry for a network (`any` = `0.0.0.0/0`, or `branches` = `10.20.0.0/16`) gave its name to every exporter in it, so **Top Exporters** read "any 10.128.242.169", "any 10.128.242.88", … and **Top Interfaces** read "any if 32 in", "any if 8 out", … with no way to tell which router an interface was on. Now a report uses an entry's name only when the entry is for that one address (`exporterLabel`); an exporter let in by a network entry is shown by its DNS name, or by its address when it has none. Filters are unchanged: `exporter=any` still means every exporter in that entry. **Monitor ▸ Exporters** and Topology are unchanged.
- `--flow-top --by interface` on the command line printed "if N" even when the exporter had sent the interface's name; it prints the name now, as the GUI does.

### Changed
- **Flows (group by flow) has Source, Destination and Service columns**, as Conversations has Host A and Host B. The protocol/port no longer trails whichever address ended last; it lines up row under row and is clickable (only this service). The CSV export has the same three columns.
- Help for Configure ▸ Exporters says how a network entry is shown in reports.

### Verified
- `TestExporterLabelOnlyForOneAddress`: a `/32` or `/128` entry names its exporter; `0.0.0.0/0` and a `/16` entry name none (the address or DNS name shows), and those exporters are still accepted.
- Flows table rendered in headless Chromium (dark and light) against mocked report data: three columns, aligned; no script errors.
- `gofmt`, `go vet ./...`, `go test -race ./...` (native, with PAM), `CGO_ENABLED=0 go vet/test`, `node --check` of the changed scripts, `GOOS=linux` builds for amd64, arm64, arm, 386, riscv64.

### Not verified
- Not run against real exporters or a live cluster; the DNS names shown depend on the PTR records of the exporters' addresses.
- Interface names still only come from exporters that send them (IPFIX/NetFlow v9 options with interfaceName or interfaceDescription). An exporter that does not shows "if N".

## [v72] - 2026-11-30 — Reports over lossy links: kept connections, a lost answer asked for again

### Changed
- **Connections between nodes are kept open** (`clusterpin.go`, as LogDirector's since its v41). Every call to another node opened a new TCP and TLS connection and closed it after, so each report round paid two extra round trips before the far node read the question, and on a lossy link a lost handshake packet cost 1 s, then 3 s, before anything else happened. Now one transport per peer address, pinned fingerprint and own identity keeps up to 8 idle connections for 90 s. Every connection is still made by the pinned dial and checked against the pinned certificate; a kept connection is never shared between fingerprints or identities. A node keeps an idle peer connection 2 minutes (was 30 s). A call sent on a kept connection the peer has just closed is sent again once on a new one (`X-Idempotency-Key`, the request's signed nonce, so the peer acts on it at most once), and what a caller leaves unread of a reply is drained so the connection can be used again.
- **A node's answer lost on a bad link is asked for once more** (`CallRetry`). A search or report asks every node and waits for each; on a lossy link a connection was sometimes reset, cut short or lost in its handshake, and that node was left out ("N of M nodes did not answer") though it was fine. Now, when that happens before half the node's time is used, the question is asked again once, after a 250 ms pause, with the time that is left. The questions only read, so asking twice does no harm. An answer from the node, even a refusal, is not asked again, nor is a call that failed late (slow, not lost): there would be no time for it.

### Verified
- `TestPinnedClientKeepsConnection`: 5 calls use one connection (plus the one that learns the certificate); another own identity opens its own; another fingerprint is refused.
- `TestPinnedClientAfterThePeerClosed`: a peer that closes idle connections sooner than this node keeps them (as a node before v72 does, at 30 s) still gets every call, on a new connection; so a cluster in the middle of the rolling update to v72 is fine.
- The lossy-link fetch test cuts every connection now: with connections kept, one uncut connection would carry the whole fetch.
- `TestCallRetryOnALostConnection`: through a link that drops the first connection, `Call` fails and `CallRetry` gets the answer; a refusal from the peer is not asked again; a call with too little time left is not asked again.
- `gofmt`, `go vet ./...`, `go test -race ./...`, `node --check` of every script; the archive extracts and builds with the updater's own command.

## [v71] - 2026-11-30 — Re-release of v70

### Changed
- No code changes from v70. Only the version number is new, so a cluster on v70 can try the update: the nodes fetch v71 from each other in pieces, and a node that has just restarted shows the others as "checking…" for a moment, not as down.

## [v70] - 2026-11-30 — The other nodes no longer show as down right after an update

### Changed
- **The other nodes no longer all show as down right after an update.** A node that had just restarted into a new version waited one sync interval before asking the others how they were, and until then its Upgrade, Cluster and Topology pages showed every other node as **NO** / "not answering". The others were fine; this node had simply not asked yet. Now:
  - The first round goes out as soon as the node starts, not after an interval, so it knows how the others are within a second or two.
  - Until a node has had its first answer from another one, that one shows as **checking…** (Upgrade and Cluster pages, the node picker) and grey "checking…" on Topology, never as down. A node that is asked and does not answer shows as down, as before.

### Verified
- `TestRestartedNodeChecksBeforeSayingDown`: right after a restart the others are "checking" on the Upgrade and Cluster pages, not down; with a 2-minute sync interval the first round still brings them back within moments (the test fails when the first round waits for the interval); a node that is asked and does not answer is down.
- `gofmt`, `go vet ./...`, `go test -race ./...`, `node --check` of every script; the archive extracts and builds with the updater's own command.

## [v69] - 2026-11-30 — Re-release of v68

### Changed
- No code changes from v68. Only the version number is new, so a cluster on v68 can try the new update fetch: the nodes fetch v69 from each other in pieces, in the background (Update ▸ Nodes shows "fetching v69 N%").

## [v68] - 2026-11-30 — Updates fetched in pieces, saved searches on the Flow page; the Top header and the Traceroute popup hold still

### Added
- **Saved searches on the Flow page** (`flow_saved.go`), as on LogDirector's Logs page. The bookmark right after the filter box lists them and opens one (filled when the page shows a saved search); the disk beside it saves what the page shows (filter, range, grouping and measure) under a name. With a saved search open, the disk's dialog renames or deletes it. They are kept in `settings.flow.saved`, so every user and node sees the same list; up to 200. A filter the reports would refuse is refused when it is saved. Read-only users can open them but not save or delete. API: `GET` and `PUT /api/flow/saved`.

### Changed
- **A new release reaches every node over a lossy link** (`srcfetch.go`). A node that took the new source from another one asked for the whole archive in one request, with 60 s (and only 40 s of its update turn) to get it. A link that drops packets cut or stalled that one transfer, the node marked the version as failed, and the cluster held the rolling update. Now:
  - A node starts fetching a newer release as soon as another node offers it, in the background, without waiting for its turn. By its turn the release is usually already there.
  - It fetches the archive in 256 KB pieces (`POST /cluster/source/chunk`). Each piece has 30 s and 4 tries. A round that gives up is tried again after 5 s, then up to 1 min, from where it stopped: what has arrived is kept in a part file in the state directory (`update/fetch/`), so nothing is fetched twice, even after a restart.
  - Any node that has the same release can serve the next pieces (the archive's SHA-256 is the same on all of them, `GET /cluster/source/info`), so a bad link to one node is worked around.
  - The whole archive is checked against its SHA-256 before it is staged.
  - When its turn comes and the release is not all there yet, the node waits ("fetching vN from the other nodes") instead of failing, and the nodes after it do not wait for a node that is still fetching.
  - Update ▸ Nodes and `--update-status` show "fetching vN 42%" (and "trying again: …" after a failed round).
  - From a node older than this one (no pieces), it still takes the whole archive, now with 5 minutes.
- **The Top card's header holds still.** The filter box sat between two spacers, so it moved whenever the title (Top Conversations, Top VXLAN Tunnels…), the nodes' state or the CSV button changed. The header now has three zones with fixed widths: the box (and the bookmark and disk) stays where it is, and a long title or state is cut short.
- **Right-click ▸ Traceroute:** the **Close** button stays inside the popup in a short window. The hops table scrolls instead, and Close has the focus when the popup opens, so Esc or Enter closes it.

### Verified
- Tests (`fetch_test.go`) through a proxy that cuts connections: the old whole pull fails where the pieces get through; a link that cuts most connections still delivers the release byte for byte; a stopped fetch resumes where it stopped; a wrong SHA-256 is refused; a dead node is skipped for the next one; a node older than this one is fetched from whole; the background fetch starts by itself and the rolling order does not wait for a node that is fetching.
- `TestFlowSavedSearchesWeb`: save, list, a bad filter, range, grouping or measure refused, rename, rename onto a taken name refused, delete, without the CSRF token refused.
- Live, two nodes with 15% of the packets from one dropped: the second node fetched the next release in the background, in pieces, while the first updated, then updated from its own copy after the soak.
- In Chromium on a live node: save a search, the bookmark fills, a change empties it, open it from the list, delete it. The Top header at 950 to 1600 px wide with four groupings, with and without rows: the filter box and its buttons do not move.
- `gofmt`, `go vet ./...`, `go test -race ./...`, `node --check` of every script.

### Not verified
- A real lossy WAN link. The test machine has no `tc netem`, and on loopback even 15% packet loss (dropped with iptables) did not break the old whole-archive transfer, so the live run could not show the old failure. The proxy tests above do: they cut connections the way a lossy link does, and the old transfer fails there while the pieces get through.
- The nodes running v67 and older still use the whole-archive pull when they fetch from each other. The pieces start helping from the update *after* this one (a v68 node fetching v69). This update itself still goes out the old way to the nodes that fetch it from others: if a node fails it, `--update` on that node with the archive gets it there.


## [v67] - 2026-11-30 — Faster flow reports on busy collectors, fewer "context deadline exceeded"; the Traceroute popup fits

### Changed
- **A report with a chart is made in two passes when the range is in memory** (`flow_query.go`, `seriesOf` in `flow_qpar.go`). The first pass adds up the groups as a report without a chart would, with the compact maps; the second builds the per-minute series of only the groups the answer carries (limit × 3). One pass kept a series for every group, about a million of them for a busy 15 minutes by conversation, to send 60. The Flows page always asks for the chart, so this is every report it makes. Ranges with hours only on disk still take one pass (two would read the files twice).
- **The cluster asks the other nodes first, then answers itself while they work** (`fan`, `flow_cluster.go`). It answered itself first, so every round took this node's time plus the slowest other node's; a deduplicated report has two rounds.
- **Fewer nodes left out of a report with "context deadline exceeded":**
  - A node has 20 s to answer each round of a report over up to 6 hours (was 10 s). A whole report can take up to 50 s (was 30 s) before it gives up on a node.
  - A cluster reply over 32 KB is sent gzipped when the asker takes gzip. Go's client asks for it by itself and unpacks it, so a v66 node asking a v67 one gets it too, and a v66 node answers as before. A dedupe digest is up to 100,000 entries, several MB of JSON, and each round opens a new connection, which across a WAN link has to ramp its send window up from the start.
  - The second round sends each node only the losers of its own exporters (from the exporter list the report already asks every node for). Every node was sent the losers of every exporter in the cluster. A node whose exporters are not known still gets them all. The message's form is unchanged.
- **The dedupe digest is cheaper** (`digestRefs`, `digestOut`): the counts are kept in the map and not behind a pointer per flow (a million allocations), the map's key holds no pointer (the garbage collector no longer scans it), and its biggest 100,000 are picked by selection, not by sorting all of them. What goes over the wire is unchanged, so v66 and v67 nodes work together.
- Rows with the same count are ordered by every field of the group, not only by address, so the order (and which of two equal groups is cut at the limit) is the same on every run. Services and interfaces came out in map order.
- **Right-click ▸ Traceroute:** the hops have their own table (the name, then the address under it) in a wider popup, and the table scrolls sideways in a narrow window. It used the Flows table, whose fixed columns were at least 62rem wide in a 34rem popup: long hop names ran over Loss and Sent, and Last to Worst were cut off. The mtr text that repeated the hops folds away under "Raw output".

### Verified
- gofmt, `go vet ./...`, `go test -race -count=1 ./...`, and `node --check` of every script.
- New tests: `TestSeriesTwoPassSameAnswer` gives the same answer from one pass and from two, for every grouping, for minute and hour buckets, two steps each, with no filter and two filters, with dedupe losers. It found the unstable order of equal rows, which is fixed.
- Benchmarks (`flow_minbench_test.go`), one node, 15 minutes at the per-minute key cap (100,000 keys a minute), 2 cores:

  | Query | v66 | v67 |
  |---|---|---|
  | by conversation, chart | 2.05 s | 0.83 s |
  | by conversation, chart, dedupe | 3.18 s | 1.80 s |
  | by host, chart, dedupe | 4.55 s | 2.07 s |
  | by service, chart, dedupe | 1.77 s | 1.41 s |

- **A live two-node cluster** fed by IPFIX: two exporters, one to each node, sending the same 100,000 conversations a minute for 5 minutes (1,000,000 records, deduplicated to 500,000 flows). The Flows page's query (`by=conversation&range=15m&series=1`) took 1.4–1.6 s on v66 and 1.0–1.2 s on v67 once warm, with the same totals. Both nodes shared one 2-core machine, so asking the nodes in parallel could not show its full gain.
- New tests: `TestLosersForOnlyTheNodesExporters`; `TestFlowReplyGzip` (gzipped only when big and asked for, decodes the same, and Go's plain client unpacks it as a v66 node would); the timeouts in `TestRangeScaledTimeouts`.
- On the live cluster, the same report gave the same totals with both nodes on v67, both on v66, and each mixed way (a v67 node asking a v66 one and the reverse).
- The Traceroute popup in headless Chromium, light and dark, with 12 hops and long names: the table fits the popup at 1280 px, no hop name reaches the Loss column, it scrolls at 700 px; Ping is unchanged.

### Not verified
- Whether the lbuch nodes timed out from their own work or from the WAN link: neither was measured on them. If a node still does not answer within 20 s, the report's node times show how long each one took.
- Your cluster's numbers: the gain depends on how many keys a minute your nodes hold and how many nodes and exporters there are. The report's node times (the count beside the results) show where the time goes.

## [v66] - 2026-11-30 — VXLAN: the traffic inside the tunnels, by VNI and by tunnel

### Added
- **VXLAN decoding (`internal/flow/flow_vxlan.go`).** A sampled packet to UDP 4789 or 8472 whose VXLAN header has the I flag is decoded down to the inner Ethernet frame. The flow is stored as the inner one, with its VNI and its outer source and destination (the VTEPs).
  - **sFlow v5:** from the raw packet header record. The frame length loses the outer 50 bytes (70 over IPv6), so bytes are the tenant's.
  - **IPFIX / NetFlow v9:** from `dataLinkFrameSection` (IE 315) or `ipHeaderPacketSection` (IE 313) when the exporter sends them. Octets lose the outer headers, packets times the overhead. Where the exporter sends only `layer2SegmentId` (IE 351, VXLAN type), the VNI is recorded on the outer flow.
  - A tunnel packet whose inner frame is cut off by the sample size keeps the outer flow, tagged with its VNI and VTEPs.
  - Inner VLAN tags are followed. Tunnels inside tunnels are not decoded.
- **Group by `vni`** (VXLAN VNIs; traffic not in VXLAN is one row, "not VXLAN") and **`vtep`** (VXLAN tunnels: a pair of VTEPs, both directions together).
- **Filters `vni=`** (numbers, `none` for traffic not in VXLAN, `any` for all of it) and **`vtep=`** (addresses or prefixes, either end of the tunnel). They work with every grouping, so `vni=5001&by=conversation` is the hosts talking inside VNI 5001.
- In the GUI, Flows has the two groupings; a VNI drills to its conversations, a tunnel to its VNIs. `--flow-top` has a VNI column and VTEP A / VTEP B columns. MCP `flow_top` lists both groupings and filters. README, help and CLAUDE.md describe them.

### Changed
- A flow store record carries the VNI and the VTEPs. Files written before v66 read as traffic not in VXLAN, and v65 reads v66 files (it ignores the new fields).
- `by=vni` and `by=vtep` are not deduplicated across exporters: the same packet seen at two switches may sit in different tunnels. The other groupings still deduplicate on the inner flow.

### Rolling update
- A v65 node asked for `by=vni`, `by=vtep`, `vni=` or `vtep=` refuses ("by: one of …" / "filter: an empty term") and is listed as not answering. It never counts all its traffic as matching. Queries without them merge as before.

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64, and `node --check` of every script.
- New tests (`flow_vxlan_test.go`, `flow_cli_vxlan_test.go`): sFlow inner flow, VNI, VTEPs and byte counts, tagged inner frames, IPv6 underlay; what is not decoded (no I flag, other port, truncated inner frame, tunnel in tunnel); IPFIX with IE 315, 313 and 351; queries by VNI and tunnel with every filter form; a v65-style peer refusing the new filter; no dedup by VNI; the store keeping the fields and reading pre-v66 files both ways; CLI columns for every grouping. The decoder fuzz test has five VXLAN seeds.
- The VXLAN tests fail when the decoder is broken (checked by breaking it, then restoring it).
- **A live two-node cluster fed real sFlow and IPFIX datagrams over UDP:** inner flows 10.10.0.1 → 10.10.0.2 https (2.9 MiB, VNI 5001) and 10.20.0.1 → 10.20.0.2 ssh (268.6 KiB, VNI 6000) by sFlow on node 1; 10.30.0.1 → 10.30.0.2 mysql (14.2 KiB = 15000 − 10 × 50, VNI 7000) by IPFIX on node 2, merged into node 1's answer. `vni=`, `vtep=` and `vni=none` gave the expected rows; `--flow-top by=vni` and `by=vtep` printed the right columns. Node 2's VXLAN data survived a restart.
- With node 2 on an older release, the VXLAN queries listed it as not answering and plain queries merged both nodes.

### Not verified
- Real switches' sFlow and IPFIX: the datagrams were built to RFC 7348, sFlow v5 and RFC 7011/5476 by a test script. Whether a given switch exports IE 315/313/351 is up to the switch.
- An IPv6 underlay in a live run (unit tests only).
- The GUI in a browser: the Flows page changes passed `node --check` and the GUI tests, but were not clicked through.

## [v65] - 2026-11-30 — MCP: `get_host_stats`, every node's CPU, memory and disks

### Added
- **A new read-only MCP tool, `get_host_stats` (`internal/mcp/mcphost.go`).** It gives the machine under every cluster node, as Monitor ▸ Host shows it.
  - For each node: CPU in use across all cores (`cpu_pct`), cores, load average, memory and swap, the busiest disk's I/O time, every filesystem and every interface. These are flowdir's own 10-second samples of `/proc`.
  - For each node, the average and peak of CPU and memory over `range` (15m, 1h, 6h, 1d, 7d or 30d; default 1h).
  - The answering node reads its own figures and asks each other reachable node for its own through `/api/proxy`, as the GUI's node picker does. Each node has 8 s to answer. A node that is down is `reachable: false`; one that does not answer has `error`.
  - `now` at the top is the answering node's reading. It has the same shape as `get_host_stats` on the other directors, so NetworkDirector's driver reads it unchanged (its `device_resources`, from netdir v252).
  - Before, an MCP caller could not see CPU at all: `flow_status` gives the collector's own memory and disk against its caps, not the host's.
- The tool takes no `node`, like every other tool: a `node` argument is still refused.
- README, CLAUDE.md and the MCP help topic list it.

### Changed
- `get_host_stats` was dropped from the MCP endpoint in v1, with the rest of flowdir's own state. It is back as a read of the hosts only. Configuration, alerts, schedules, updates, LLDP and logs are still not available over MCP.

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64, and `node --check` of every script.
- New tests:
  - `TestMCPHostStats`: on a node with no cluster, the error before the first sample; then one entry with `now` holding `cpu_pct` (0 to 100), `cores`, `load`, `mem_*`, `swap_total`, `fs` and `ifaces` as lists; the averages and peaks; the default range; a bad range refused.
  - `TestHostSeriesAvgPeak`: points with no data (-1) are skipped, an idle 0 counts, rounding to 2 places.
  - `requireGateTools` now requires `get_host_stats`, and refuses it with a `node` argument.
- **A real node, then a real two-node cluster joined with a join code, with an MCP key, over `/mcp` with curl:**
  - One node: real `/proc` figures (2 cores, `cpu_pct` 0.3, memory 5.8 %, three filesystems, four interfaces).
  - Two nodes: each node answered for both, with itself as `this_node`.
  - With node 2 stopped, node 1 answered with node 2 as `reachable: false` and no reading.
- NetworkDirector v252's `flowdir` driver, through its `devprobe -op resources`, read this node's answer, by default and with the option `node`.

### Not verified
- Nodes on separate machines. Both test nodes ran on one host, so their figures were the same. Which node answered was shown by `this_node` and by stopping one.
- A node that is reachable but does not answer within 8 s (the `error: no answer in time` path). This is covered by code reading only.

## [v64] - 2026-11-29 — Flows: the node count and ⓘ beside Top, as on Logs

### Added
- **The Top card's header on Flows says how many nodes answered (*2 nodes*), as the Messages card does in LogDirector.**
  - Hover it for how long each node took, slowest first. This shows a slow node or a slow link.
  - When nodes fail, it reads *1 of 2 nodes did not answer* in red, with each node's error on hover, as before.
  - The count is shown only in a cluster.
- **The report's ⓘ (rollups used, deduplication cut short, no flows in this range) moved from the Traffic over time header to beside the count**, where LogDirector has it. The note is about the whole report, the table included.
  - It is not shown when nodes did not answer, since the red text says that already.
- **API and MCP: the flow report has `node_ms`, `[{node, ms}]`, in a cluster.**
  - It is each node's time, with this node named by its cluster address like the others.
  - When deduplication asks the nodes twice, both rounds are added up.
- Help: Flows says what the count and the ⓘ show.

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64, and `node --check` of every script.
- New tests:
  - `TestFlowNodeTimesAddUpOverRounds`: times are added per node over the rounds, slowest first.
  - `TestFlowReportNodeTimesOnlyInACluster`: a one-node report has no `node_ms`, and the fan still times this node.
- **A real two-node cluster (joined with a join code), Flows in Chromium, light and dark:**
  - *Top Conversations  2 nodes ⓘ*, with the tooltip `127.0.0.1:12202: 2 ms` / `127.0.0.1:12201: 0 ms`.
  - With `port=9`, which matches nothing, the ⓘ read "no flows in this range…".
  - The Traffic over time header had no ⓘ.
  - With node 2 stopped: *1 of 2 nodes did not answer* in red, with the connection error on hover, and no count or ⓘ.

### Not verified
- A deduplicating report across nodes with several exporters, where the two rounds are added up. This is covered by the unit test only.

## [v63] - 2026-11-29 — Anycast: one eye beside a password, not two

### Fixed
- **The BGP neighbor Password and OSPF Key boxes on the Anycast page had two eye buttons that did the same thing.**
  - The page drew its own 👁 button (`withEye` in `anycast.js`), and the GUI-wide eye that every password box gets was added next to it.
  - The page's own button is gone, so only the GUI-wide eye is left, the same as every other password box.
  - Its unused CSS (`.pwwrap`, `.pweye`) is removed too.
  - This is the same change as LogDirector's v61.

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64, and `node --check` of every script.
- Nothing else uses `withEye`, `.pwwrap` or `.pweye`.

### Not verified
- The Anycast page in a browser. The boxes are plain password inputs now, which the GUI-wide eye decorates on every other page.

## [v62] - 2026-11-29 — Settings: a table row is not saved half-filled while you are still in it

### Fixed
- **Typing a name in a new table row and pressing Tab showed a red "Not saved: … needs a name and an address" straight away**, before you could type the address. Every change in a settings table saved as soon as a box was left, even when the focus only moved to the next box in the same row.
  - A row still missing a field (the same test that shades it as incomplete) now waits while the focus is in that row.
  - When the focus leaves the row, it saves. If a field is still missing then, the message says what is missing, as before.
  - A complete row still saves as soon as a box is left.
  - This is the same fix as LogDirector's v60.
- Help: the Configure topics say a table row missing a field waits until you leave the row.

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64, and `node --check` of every script.
- **Configure ▸ Exporters in Chromium, against a real daemon with real PAM:**
  - Add row, then the name, then Tab: nothing was saved and no message appeared. (v61 saved and showed the message at this point.)
  - The address, then Tab to Accept: it saved, with no message.
  - Leaving the row: nothing more was saved.
  - A second row left with only a name: the message "exporter 2 needs a name and an address" appeared once the row was left.
  - The file held the first exporter only.

### Not verified
- Tables other than Exporters. They use the same code, and the row test is each table's own "incomplete" check.


## [v61] - 2026-11-29 — Flows: no automatic reload, a ↻ button instead; the relay never hands back a cut answer

### Changed
- **The Flows page no longer reloads every 15 seconds.** The report changes only when you change the range, grouping, measure or filter, press **↻**, or press Enter in the filter box. This is the same as LogDirector's Logs page in its v59.
- **↻ next to the range, grouping and measure menus** runs the same report again, with the same range, grouping, measure and filter. It is drawn in the muted text colour and lights up on hover (the `.qsave` icon-button style, from LogDirector).
- **Enter in the filter box now always runs the report again**, even when the text has not changed. Before, it did nothing unless the text had changed. Typing still waits for a pause and runs only on a change.
- Help: the Flows topic says the page does not reload by itself, and how to get the newest. The sentence about the 15-second refresh is gone.

### Fixed
- **The relay between nodes (`/cluster/proxy`, behind the Node picker) cut an answer at 8 MB without a word.** It now never hands back a cut answer. An answer over its limit is refused with a plain reason, "larger than 24 MB, too large to pass through another node". The limit is now 24 MB, which is what fits in the 33 MB the asking node reads back, after base64 (`maxRelayAnswer` in `proxy.go`).
  - A Flows report is a few kilobytes, so this had not been seen here. In LogDirector, a cut answer turned its Logs page's filter red with half a JSON line.

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64, and `node --check` of every script.
- New test, `TestProxyRefusesAnAnswerTooLargeToRelay`:
  - An answer of exactly 24 MB is relayed whole; one byte more is refused with the reason.
  - A full 24 MB relayed answer fits what `cluster.Call` reads.
- **Two real nodes joined into a cluster, with real PAM and NetFlow v5 on each.** The Flows page in Chromium, grouped by host, on node 1's own view (light) and with the Node picker on node 2 (dark, through the relay):
  - No report ran in 40 s left alone.
  - ↻ ran one report and kept the grouping.
  - Enter in an unchanged filter box ran one.
  - The rows came through the relay whole.
  - The toolbar was checked in both themes, hover included.

### Not verified
- An answer over 24 MB through the relay, end to end. Nothing in FlowDirector's GUI asks for that much; the unit test covers the refusal.

## [v60] - 2026-11-29 — Flows: the columns keep their width

### Fixed
- **The Flows table changed its column widths to fit whatever the report held.** A new filter, grouping, measure or refresh made the columns jump. The table now uses fixed layout with set widths: the colour swatch 2.1rem, Bytes 7rem, Share 11rem, Average 8.5rem, Packets 7rem, Flows 6rem. The name column takes the rest; for conversations, Host A and Host B split it evenly.
- A longer name or address is cut with "…", and the whole of it is in the tooltip; clicking still filters by the whole value. A flow's `src → dst proto/port` wraps rather than being cut.
- The table keeps a minimum width of 62rem, so two IPv4 addresses fit side by side; a narrower window scrolls it sideways. The same change was made to LogDirector's Logs page in its v58.

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64, and `node --check` of every script.
- **A real daemon with real PAM**, fed NetFlow v5 flows of 80 B, 400 B and 3.7 GiB (987,654,321 packets) between short and long IPv4 addresses. In Chromium (light and dark, 1400 and 1000 px wide), the column widths were measured:
  - Every column kept its width, to the pixel, across the filters `port=443`, `port=8443` and `port=53`. It held too across the Bytes and Packets measures.
  - Switching the grouping (conversations, hosts, services, flows, protocols) changes only the number of name columns, two for conversations and one otherwise. The number columns stay the same.
  - No number overflowed its column. At 1000 px both full IPv4 addresses of a conversation fit.

### Not verified
- Full IPv6 conversations. Two full addresses side by side do not fit at most window widths, so they are cut, with the whole address in the tooltip. NetFlow v5 has no IPv6, and the sandbox has no IPv6.

## [v59] - 2026-11-29 — Flows: "Searching… N s" with Stop, ported from LogDirector

### Added
- **A Flows report that takes more than a moment (0.7 s) shows "Searching… N s" and a red ✕ next to the menus.** Long ranges (hours read from their files for the first time) and the two rounds of deduplication across the cluster can take a minute or more. Before, the page showed the old report with no sign that anything was happening. Now:
  - The tiles, the chart and the list dim while the report loads. The headers and the filter box stay bright.
  - **✕** stops the report: the browser drops the request, and the node stops asking the others, since those calls follow the request. What was shown before stays, and the indicator says *Stopped*.
  - Changing the range, grouping, measure or filter while a report is running drops it and starts the new one. Before, the old one ran on to the end and its answer was thrown away.
  - Asking for the same report again lets the running one finish.
  - The refresh every 15 seconds is skipped while a report is out. When the refresh itself is slow it shows the counter without dimming, because the results on screen are still right.
  - Leaving the page drops a report that is still running.
- The code, styles and wording are LogDirector's (Logs page): `busyStart`/`busyEnd`/`stop` in `webui/app/flow.js`, and the `.qbusy`/`.qspin`/`.qstop`/`.qstale` styles. A quick report shows nothing, so the page does not flicker.
- `api()` in `core.js` takes an abort signal as its sixth argument; existing callers are unchanged. `selectTab` calls a page's `leave()` when one exists, as in LogDirector.
- Help: the Flows topic describes the indicator and Stop.

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64, and `node --check` of every script.
- **A real daemon with real PAM and NetFlow v5 test flows, in Chromium (light and dark).** To make reports slow on demand, the browser held `/api/flow/report` back for 4 s.
  - A fast load showed nothing.
  - 0.3 s into a slow one there was still nothing; at 2.3 s the page showed "Searching… 2 s" with ✕, and the three result areas were dimmed.
  - ✕ dropped the request (`net::ERR_ABORTED`), showed *Stopped*, undimmed, and left the earlier rows.
  - A second filter typed while one was out dropped the first and counted again from 0. When it finished, the indicator went away and its single row was drawn.
  - Leaving the page mid-report dropped the request.

### Not verified
- That a node stops working on its share when the request is dropped mid-report. The fan-out uses the request's context, so calls to other nodes are cancelled. A node already reading its own store finishes that read. This was not measured with a really slow store here.

## [v58] - 2026-11-28 — an exporter shows only under the gateway it was heard on; node= in the Flows and Topology filters

### Fixed
- **Topology drew every exporter under every gateway that shares an anycast address.** Several gateways (one per site) may carry the same anycast address, so "sent to 192.0.2.53" did not say which gateway heard it, and the exporter appeared under all of them. The collector now records the interface each datagram arrived on (`IP_PKTINFO`/`IPV6_PKTINFO`), not just the address. Each exporter now carries `gateways`: the gateways this node heard it on in the last 15 minutes. For an anycast address the gateway is chosen in this order: one that holds the address here, then one whose interface (or its `flowdirN.M` virtual-MAC interface) the datagram came in on, then one whose VIP subnet holds the address. Topology draws the exporter only under those gateways. A reply from an older node has no `gateways`, and those exporters are placed as before (`internal/flow/flow_gateways.go`, ported from LogDirector).

### Added
- **`node=` in the Flows filter, the report API and the MCP flow tools**: only the flows that cluster node received. It takes a node's name or its cluster address (`node=flow2`, `node=10.0.0.2:8444`, `node=10.0.0.2`), `*` wildcards and commas, and works with `AND`, `OR`, `NOT` like the other terms. There is also a `node` URL key and MCP property. A flow record does not carry the node, but each node's store holds only what that node received. So each node first replaces every `node=` term with true or false for itself and simplifies the filter (`internal/flow/flow_node.go`; the shared tree is not changed). A filter that is then true throughout is no filter: the node answers as it would unfiltered, its "everything smaller" entry included. A filter that is then false throughout gets an empty answer from that node. This covers reports, the deduplication round and the one-exporter check.
- **`node=` in the Topology page's Filter exporters box**: only the exporters a node of that name or cluster address heard (`*` wildcards), with `and`, `or`, `not`. Each exporter entry now also carries `node_addr`, the cluster address of the node that heard it.
- Help: the Flows filter's `node` term; the Topology filter's `node=`; the anycast placement.

### Compatibility
- An older node does not know `node=`. It sees an empty term and refuses the query, so it shows up in `node_errors` and never counts its flows wrongly.

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64, and `node --check` of every script.
- New tests:
  - `TestFlowGatewaysAnycastSharedBySites` and `TestFlowExportersCarryGateways` (gateway choice, anycast shared by two sites).
  - `TestFlowNodeTermResolvesPerNode`: names and wildcards; `and`/`or`/`not` simplifying to true, to false and to a remaining term; the caller's tree left unchanged.
  - `TestFlowNodeURLKeyAndBadValue`.
- **Two real daemons joined into a cluster**, with real PAM. Both have the host name `vm`, so the cluster address told them apart. Node 1 got NetFlow v5 for 10.1.1.1 → 443/tcp and node 2 got NetFlow v5 for 10.2.2.2 → 53/udp; queries were asked from both nodes, with `--flow-top`:
  - `node=127.0.0.1:12201` gave only node 1's flow, `node=127.0.0.1:12202` and the URL key `node=` gave only node 2's, and `node=vm` gave both.
  - `node=*:12202 or port=443` gave both, `not node=*12201` gave node 2's, and `node=nope` and `node=…12201 and port=53` gave nothing.
  - `node=bad name` was refused with the parser's message.
  - The Flows page in Chromium (light and dark) gave the same: the rows, tiles and chart followed the filter, and a bad value turned the box red with the reason.
- **Topology in Chromium (light and dark)**: a gateway on a veth, with NetFlow sent to its VIP. Node 1 held the VIP, so the exporter appeared under it. In the Filter exporters box:
  - `node=*12201`, `node=127.0.0.1`, `node=vm` and `netflow5 and node=127.0.0.1:12201` kept it.
  - `node=*12202` and `not node=*12201` hid it.
  - `node_addr` was present in `/api/flow/exporters` from both nodes.
- The daemon started on `testdata/v1_config.json`.

### Not verified
- Anycast placement across two real sites on separate hosts. The two daemons here share one host and cannot both hold one anycast address, so the unit tests cover the anycast choice. No IPv6 in the sandbox, so `IPV6_PKTINFO` was not exercised live.
- A mixed cluster with a v57 node: that the old node refuses a `node=` query rests on the existing empty-term check, not a live run.

## [v57] - 2026-11-28 — the Go code is split into packages, and the GUI into one script per page

### Changed
- **The Go code is now six packages instead of one.** Before, about 285 files were one `package main`, where any file could reach into any other. Now each package imports only the ones below it:
  - `internal/core`: configuration (the flow settings too), the gateway engines, supervisor, certificates, backups, updates, captures and shared helpers (24,795 lines, 332 tests).
  - `internal/cluster`: the signed, pinned node channel, joining, the election, shared settings and rolling updates (5,192 lines, 41 tests).
  - `internal/flow`: the collector, covering the listeners, NetFlow/IPFIX/sFlow decoding, templates, the store and its rollups, queries and reports, and its answers to the other nodes (5,746 lines, 58 tests).
  - `internal/web`: the management GUI, sign-in, sessions and the relay (3,126 lines, 19 tests).
  - `internal/mcp`: the MCP endpoint and its flow tools (1,752 lines, 19 tests).
  - `main` in `source/`: the CLI, the management layer (`Mgmt`), the status server, alerts and the scheduler (10,717 lines, 199 tests that need a whole node).
- **Lower packages no longer reach up.** Before the move, each place where lower code used higher code was replaced with an interface or a hook. These are the same as in FileDirector v120:
  - the cluster uses `ClusterHost`, which `Mgmt` fills in;
  - the web server uses `WebHost` and `StatusHost`;
  - the layers above hand the cluster what they answer on the cluster port (`Cluster.SetRoutes`; each call adds to the earlier ones);
  - MCP attaches itself to the web server's `/mcp` (`SetMCP`);
  - the gateway and anycast uptime bookkeeping moved into the cluster.
- **Two changes for the collector:**
  - The collector's peer answers (`/cluster/flow/templates`, `/cluster/flow/query`) were methods of the cluster. They are now the collector's own (`flowPeerRoutes`), given to the cluster when the node starts.
  - The collector is given the cluster and the state directory instead of the whole management layer.
- **How the move was done.** A tool driven by the type checker moved each declaration, exported the 607 names used across packages, and qualified every use. Struct fields that became exported got `json:"-"`, so no JSON reply, config file or cluster message changed. Four `FlowConfig` getters were renamed (`maxKeys()` → `MaxKeysOrDefault()` and the like) because exporting them would have clashed with the fields of the same name. `go:embed` cannot reach above its directory, so `embed.go` in `source/` embeds `webui/` and `VERSION` and hands them down.
- **`webui/app.js` (6,137 lines) is now 23 scripts in `webui/app/`:**
  - `core.js` holds what every page uses: state, the API, the drawing helpers, the shell and sign-in.
  - There is one file per page: `flow.js` (Flows), `topology.js`, `gateways.js`, `settings.js`, `exporters.js`, `cluster.js` and the rest.
  - `boot.js` comes last.
  - They are classic scripts sharing one scope, in the same order as before, so nothing runs differently.
  - The server answers `/app/<name>.js` with the version filled in for the reload-after-upgrade check; `/app.js` is gone.
- Tests that read Go or GUI source by name (the op names, routes, help coverage, hints, the weak-key list) now read every file of that name in the tree, or the scripts `index.html` loads.
- CLAUDE.md describes the new layout and how to add a page.

### Emptied (kept, never deleted)
- 170 `.go` files in `source/` whose code moved into `internal/` now hold only `package main` and a comment naming where the code went. `webui/app.js` is emptied the same way. They are kept so a tree copied over an older one still builds.

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64. The same 668 tests ran before and after the split.
- `node --check` of every script, plus an eslint pass over the 23 scripts, each seeing what the others declare: no undefined or twice-declared name.
- **Three real daemons with real PAM**, joined into a cluster. Only node 2 could hold the flow ports, since they share one host, so it was the collector:
  - NetFlow v9 records sent to node 2 showed in `--flow-top` on nodes 1 and 3 with the right totals, and node 2's template reached every node. Both go over the collector's peer routes, which are now registered through `SetRoutes`.
  - On a replica, MCP `initialize`, `tools/list` (6 tools), `flow_top`, `flow_status` and `list_nodes` worked.
  - The node relay (`/api/proxy`) worked, and a shared-settings edit sent through it reached all three nodes, recorded as `fdtest via 127.0.0.1:…`.
  - `--cluster-promote` worked.
  - `--update-upload` and `--update-push all` of this tree: every node built the new layout from source, restarted and confirmed v57.
- **Chromium, light and dark:**
  - all 26 pages load with no script error;
  - the help panel opens;
  - the Flows page draws the chart and the table from node 2's data;
  - the virtual-MAC **Test** popup and the Topology tooltip from v56 still work.

### Not verified
- Several collectors at once. With three nodes on one host only one can listen on the flow ports. The answers of several nodes are added up by the same code path that was tested, against one node with data and two without.

## [v56] - 2026-11-28 — the virtual-MAC Test button and tooltip work; empty placeholders removed

### Fixed
- **The Test button on Monitor ▸ Gateways threw an error and did nothing.** It called `vmacTestPopup`, which was defined nowhere. It now opens a popup titled "Virtual MAC test · <gateway>". The popup runs the test on the node picked in the Node menu (`POST /api/vmactest`), which takes a few seconds, then shows:
  - the result: *Delivered*, *NOT delivered* or *Inconclusive*;
  - one line for each address family;
  - when the result is *NOT delivered*, a hint to turn on real MAC addresses.
  
  A failure shows as plain red text. This is the same fix as FileDirector v121.
- **The gateway's tooltip on Topology threw an error** whenever the node had a test result (which it has from the test that runs when a gateway starts), because `vmacLine` was defined nowhere. Now the tooltip ends with, for example, "Virtual MACs: test inconclusive (tested 19s ago) — …". A *NOT delivered* result is not repeated, because the status line already says it.
- **Help text left from NTPDirector:**
  - Monitor ▸ Gateways said each node answers "NTP" on the address. It now says the node's MCP and web listener does, which is what the Service column shows.
  - The certificate help said the certificate is used for NTS (Configure ▸ NTP ▸ Security), a page flowdir does not have. It now says the MCP listener on each gateway address uses it.
- In `clusternet.go`, a variable named `ntpUp` (from the same fork) is now `serviceUp`. Nothing behaves differently.

### Changed
- The help for Monitor ▸ Gateways now explains the Test button and its three results, and lists `flowdir --test-vmac --group 100`.

### Removed
- **Every empty placeholder file, a one-time exception approved by the owner** to the rule that a file is never deleted from the tree. That is 165 files, each holding nothing but `package` and a comment (and in `devprobe`, an empty `main` and `{}`):
  - 33 in `source/`;
  - the whole `source/device/` package (130 files);
  - `source/tools/devprobe/` (2).
- `source/` goes from 467 files to 302. Nothing in the code, the scripts or the docs referred to them.

### Upgrading to this version
- **The Upgrade page, `--update-upload` and `--update-push`** unpack each release into a fresh directory, so nothing is left behind.
- **By hand, with `install.sh`:** extract into an empty directory. Extracting over an older tree also builds while the files left behind are these empty placeholders.
- **The never-delete rule in CLAUDE.md is unchanged.**

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` and `CGO_ENABLED=0 go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64, `node --check` of every script.
- **A real daemon with real PAM** and a gateway whose interface is missing, so the real result is *Inconclusive*. In Chromium, light and dark:
  - **Test** opens the popup with that result, and Close closes it;
  - the Topology tooltip shows the line;
  - all 26 pages load with no script error, and the help panel opens.

### Not verified
- The *Delivered* and *NOT delivered* results in the popup. They need a router on a real network, which the sandbox does not have.

## [v55] - 2026-11-28 — MCP: list_nodes on a node with no cluster

### Fixed
- **`list_nodes` on a node that is not in a cluster** said `primary: false`, `paused: false` and `addr: ""`, while `get_topology` called the same node the primary and showed it paused. The MCP layer built that node with only its name filled in (`mcpCtx.peers`, `mcp.go`). It now reports it as the primary of a cluster of one (`role: "primary"`, `primary: true`), with its real pause (Operate ▸ Node) and update state, and no `addr` (it has no cluster address). In a cluster nothing changes.

### Changed
- `list_nodes` gives each node a `role` (`primary` or `replica`), as its description already said; `primary` stays for callers that read it. `addr` is left out for a node that is not in a cluster; the description says so.

### Added
- `TestMCPListNodesStandalone`: primary, role, no `addr`, and a pause seen as `get_topology` sees it. It fails on v54.

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go vet ./...` and `go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64 (cross builds use the PAM stub; only amd64 is built with PAM).
- `initialize`, `tools/list` and every tool's `tools/call` were read through the test server before and after the change, for read-only and read-write callers.

### Not verified
- `list_nodes` in a real multi-node cluster (no live daemons run; the cluster path is unchanged and covered by the existing tests).
- No GUI change; not opened in a browser.

## [v54] - 2026-11-26 — BGP: AS Prepend from 0 to 8, and BFD on or off

### Changed
- **AS Prepend is a drop-down from 0 to 8** (Anycast ▸ BGP, was a tick box that prepended three times). **0 (off)** is the default; 1 to 8 add the local AS that many more times to every anycast announcement (`set as-path prepend ASN …` in both outbound route-maps), so several backup nodes can be given an order. Kept as `as_prepend_count` in the node's config, written only when not 0: a config that does not use it stays readable by v53 and before, but one that does is refused by them (they refuse keys they do not know), so update every node you set it on before going back. A config with the old `"as_prepend": true` reads as 3 (what on did) and is written back with the new key only. CLI: `--as-prepend 0-8` (`on` and `off` still work, as 3 and 0); `--bgp` prints the number.
- `--bgp` and the other BGP commands print the daemon's answer fresh: a setting the answer leaves out (because it is the default) no longer shows the value from before the change.

### Added
- **BFD: Yes or No**, beside AS Prepend. **Yes** (the default, as before) runs BFD to every neighbor (`neighbor … bfd`); **No** leaves those lines out of `frr.conf`, for a router that does not run BFD. Kept as `bfd_off`, written only when No (the same rule for older versions as above); the earlier `bfd` key does not turn it off. CLI: `--bfd yes|no`; `--bgp` says *BFD on every neighbor* or *BFD off*.
- Help ▸ Anycast: both fields, the backup steps and the command line.
- Both apply when saved: `frr.conf` is rewritten and FRR reloaded, with the BGP sessions kept (no daemon is switched on or off). Without `frr-reload.py` (package `frr-pythontools`) FRR is restarted instead, as for any BGP change, and the sessions drop for a few seconds.

### Verified
- gofmt, `go build`, `go vet ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go test ./...`, builds for linux amd64, arm64, arm, 386 and riscv64; `node --check` of every file in webui/.
- New tests: `TestRenderFRRASPrepend` (1, 3 and 8 times in both outbound route-maps, none by default, inbound unchanged); `TestBGPPrependCount` (0 to 8 accepted, -1, 9 and 100 refused, old `as_prepend: true` reads as 3 and is written back as `as_prepend_count`, the new key wins over the old); `TestRenderFRRBFD` (on by default for every neighbor, off leaves no `bfd` line, an old `bfd: false` does not turn it off, the default is not written).
- The GUI and CLI code is the same as logdir v44's, which was checked live in Chromium (light and dark) and from the command line.

### Not verified
- Not run against FRR (not installed here): the route-maps and neighbor lines are checked in the generated `frr.conf` only. FRR's bfdd keeps running with BFD set to No (it serves OSPF too); it just has no BGP sessions.
- Not opened in a browser for this product.

## [v53] - 2026-11-24 — Updates page: Nodes table laid out evenly, Fetch from online ticked by default

### Changed
- **Operate ▸ Updates ▸ Nodes.** The Running and Source versions now come right after the node name, ahead of Reachable. The table has set column widths (the node name widest, the versions narrow, Reachable, Queued and State evenly spaced), everything left-aligned, and a long name is cut with an ellipsis. The same layout as filedir v106–v110.
- **Operate ▸ Updates ▸ Upload a Release.** Fetch from online is ticked when the page opens, so Upload fetches the newest release from GitHub; untick it to choose an archive file (the file chooser is greyed out until then).

### Verified
- `node --check webui/app.js`, gofmt, `go vet .`, and the version, update and web asset tests. The page was checked in headless Chrome for filedir (the same code); it was not opened in a browser for this product.

### Not verified
- The Go code is unchanged, so the platform cross-compiles were not repeated. Not run against a live cluster.

## [v52] - 2026-11-23 — Gateway names in DNS, popup buttons on the right, a page icon of its own

### Added

- **Every gateway has two new optional fields, VIP FQDN and Anycast FQDN** (Topology ▸ New gateway and Edit gateway, and Configure ▸ Gateways; `fqdn` and `anycast_fqdn` in the file). They are shared by the cluster, checked as host names, and left out of the file when empty, so a configuration that never used them reads the same in older versions. Setting one while a node of the cluster runs an older version is refused, naming the node, because that node would drop the names when the settings reach it.
- **DNS registration keeps the two names right.** The VIP FQDN gets the gateway's shared addresses (A and AAAA) and the Anycast FQDN its anycast addresses that are not paused. Every address of a name gets a PTR record pointing back at it. Every node with registration turned on does this, so whichever node is up keeps the names right, and **Remove records** (`--dnsreg-remove`) takes out only this node's own records, never the gateway names.

### Changed

- **The buttons of every popup are on the right**, as in filedir (they were on the left).
- **The page icon (the one on the tab and the bookmark) is now orange, an F**, so the six products can be told apart in a list of bookmarks. It was the same blue D in every product.

### Verified

- gofmt, vet, `go test -race ./...`, `node --check` on `app.js` and `help.js`, builds for linux amd64, arm64, arm, 386 and riscv64. New tests: the names survive a save and a read back, reach the primary from a replica, survive a sync between two nodes, an older node refuses a change to them, and a registration run puts both names and their PTR records in a fake DNS server and leaves them when this node's records are removed.

### Not verified

- A live run against a real DNS server and real nodes: the DNS side was tried against the fake server in the tests only. The popups and the icon were looked at in Chromium only through the mock page, not on a running daemon.

## [v51] - 2026-11-22 — Charts over hours no longer spike once an hour

### Fixed

- **A chart over several hours showed one spike an hour with nothing between.** Whole hours are read from the hourly rollups, and a chart with points narrower than an hour put all of an hour's traffic into the one point that held the top of the hour, leaving the points around it empty. (The hour or two that were still held by the minute, such as the oldest hour after a restart, looked right, which is why part of the 6 Hours chart was smooth.) An hour is now shared among the points it covers in proportion to how much of the hour each covers, so the line is level across it. The totals and tables are unchanged, and the points still add up to the total. A minute still lands in one point. The ten-minute-wide points of a six-hour chart show an hour's average, since the hourly rollup has no finer detail.

## [v50] - 2026-11-21 — Memory cap defaults to 70%

### Changed

- **The default Memory cap is 70% of the machine's (or container's) memory, down from 90%.** At 90% a full cache or set of rollups left too little room for searches, reports, the Go runtime and the OS, and a container with no swap would kill the process. The rollups now stops growing at 70%; Go's own memory limit follows at 75%. Older data is read from disk, only slower. The Memory cap field in Configure ▸ Settings ▸ General shows 70.
- **A cap you saved as an explicit number other than 90 is kept.** A cap that was left at the old default of 90 (never saved, or saved as 90 and so stored as no value) now means 70. To keep 90, set it to 90 again after the update: the field then stores the value.

## [v49] - 2026-11-21 — Faster cold reports, and a memory limit for the runtime

### Changed

- **Reports over many hours are 10–20% faster and allocate about 11% less.** The per-hour accumulators start at a size near what they end at instead of growing from 8, and the "biggest groups of each hour" step finds the n-th biggest value by selection instead of sorting three lists of every group. The answers are the same (a test checks the selection against sorting, and the parallel-equals-serial tests still pass). On the 300-hour benchmarks: host report 425 → 384 ms, first run 1.46 → 1.15 s, conversation report 288 → 249 ms.
- **Go's memory limit is set to 5 points above the rollups' memory cap** (95% of the machine's or cgroup's memory with the default 90%, at most 97%). The collector now works harder as the process nears what the machine allows, so one big report can't push it past that and get it killed. `GOMEMLIMIT` in the environment overrides it. The cap itself is unchanged.

## [v48] - 2026-11-21 — README rewritten, screenshots added

### Changed

- **README** rewritten in plainer words, with screenshots of the real GUI from `snaps/`. The screenshots use sample data (made-up hosts, `example.net` names). The old NetworkDirector images in `snaps/` are gone.

## [v47] - 2026-11-21 — Flows: opens on the last 15 minutes

### Changed

- **Monitor ▸ Flows** opens on **15 Min**, not 1 Hour. The other ranges are one choice away, and the page keeps the one you pick while you stay on it.

## [v46] - 2026-11-21 — Exporters: pick one exporter in the chart

### Changed

- On **Monitor ▸ Exporters**, the pills of the **Top exporters** chart are under the chart, and a click on a pill shows that exporter alone (the scale follows it); a second click on it shows them all again. The choice stays through the page's refreshes. The chart's CSV still holds every exporter.

## [v45] - 2026-11-21 — Flows: interface names

### Added

- **Interfaces show their names.** When an exporter announces the names of its interfaces in its flow data (the interface name or description, sent with the interface number in an options record, by NetFlow v9 or IPFIX), the Interfaces grouping shows `cush wan1 in` in place of `cush if 6 in`. Names are kept per exporter and interface number, so interface 6 of one exporter and interface 6 of another each have their own, they reach every node of the cluster, and they survive a restart. Nothing has to be set up and nothing is asked of the exporter over SNMP. An exporter that sends no names (softflowd and sFlow do not) still shows the interface number.

## [v44] - 2026-11-21 — Monitor ▸ Flows: a conversation is two columns

### Changed
- In the **Flows** table, grouped by **Conversations**, the two addresses are now two columns, **Host A** and **Host B**, each with its name under it, instead of one column with `A ↔ B` in it. The second address no longer starts wherever the first one ended, so the addresses line up row under row, whatever their length (an IPv4 and an IPv6 address no longer stagger the list). The CSV has the same two columns. Other groupings are unchanged.

### Verified
- `gofmt`, `go build`, `go vet`, `go test -race -count=1`; `node --check`; the Flows page in headless Chromium (mocked API, dark theme): Host B starts at the same position on every row, IPv6 included, and the other groupings keep their single column; no page errors.

## [v43] - 2026-11-21 — Monitor ▸ Exporters in alphabetical order

### Changed
- The table is sorted alphabetically by the name in its first column (numbers in order, so 10.0.0.2 comes before 10.0.0.10), then by address. Before, it followed the order the nodes listed them in.

### Verified
- `node --check`; `gofmt`, `go build`, `go vet`, `go test -race -count=1`.

## [v42] - 2026-11-21 — Monitor ▸ Exporters: tiles and charts, filter and pager, reverse-DNS names; it moves above MCP

### Added
- **Monitor ▸ Exporters is laid out like Monitor ▸ Node**: a time range (Last Hour, Day, Week, Month, Custom), six tiles (exporters heard, traffic and its peak, volume and packets, flows, silent exporters, busiest exporter) and four charts drawn with the Node page's chart (hover, CSV): **Traffic**, **Top exporters** (the five busiest), **Flows per minute** and **Exporters heard** per interval. They come from two `/api/flow/report` calls (all exporters, each flow counted once; and by exporter, 50 busiest), so no new server call.
- **A filter box and a pager** (**« ‹ page › »**, a page box and **per page**, 25 to 500, **25 by default**) on the table. The filter matches the name, address, format and node; the CSV holds the filtered rows.
- A long name in the **Busiest** tile is cut with an ellipsis (the full name and address are in its tooltip); a tile never grows wider for it.
- `GET /api/flow/exporters` carries `rdns`, the whole reverse-DNS name, beside `host`, its host part.

### Changed
- The table's columns are **Name, Address, Format, Last seen, Records, Sampling, Node**. **Name** is the host part of the reverse-DNS name (`sw1` for `sw1.example.com`), else the Configure ▸ Exporters entry name; the tooltip holds both. Before, the page showed only the entry name, so every address in a network entry carried the same name.
- **Exporters** is the first page under Monitor, above MCP.

### Fixed
- **A reverse lookup that Go's resolver could not answer found no name where `host` did.** Go may go through the C library (nsswitch, systemd-resolved, mDNS modules), which gives nothing on some hosts. Every reverse lookup (exporter names, the Lookup and Traceroute dialogs, flow report names) now tries that, then Go's own resolver, then a plain PTR query (no EDNS, UDP then TCP) to the nameservers in `/etc/resolv.conf`, as `host` does.
- **A lookup that timed out was remembered as "no name" for 30 minutes.** Only a name or a definite "not found" is kept 30 minutes now; a timeout or server failure is tried again after a minute, and each lookup waits up to 2 s (was 0.5 s).

### Verified
- `node --check`; gofmt, `go vet`, `go test -race -count=1 ./...`, `CGO_ENABLED=0` vet and tests, cross-builds for linux/amd64, arm64, arm, 386 and riscv64. New tests: PTR names, a fake DNS server answering a compressed PTR and a not-found, the parser on every truncation of a reply and a self-pointing name, and the retry rule.
- The page in headless Chromium, light and dark, against a mocked API (60 exporters, a 46-character name): tiles, four charts, truncation, filter and paging, no page errors.

### Not verified
- Against real exporters, a real DNS server or a cluster. Whether the DNS fallback finds names on a host where Go's resolver does not was tested only against a fake server.
- The real PAM login check (no authentication code changed; only `webui/`, the lookups and the exporter list).
- The tiles and charts do not follow the filter box (they cover all exporters). **By exporter** counts the 50 busiest exporters.

## [v41] - 2026-11-20 — CodeQL alerts: integer conversions and key-file path

### Fixed
- **Incorrect conversion between integer types (flow_api.go, alerts #3 and #4).** The protocol and port of a flow row were parsed with `strconv.Atoi` and narrowed to `uint8` / `uint16` without a range check, so a value out of range wrapped around and could name the wrong protocol or service. They are now parsed with `ParseUint` at 8 and 16 bits; a value that is not a number or does not fit gets no name.
- **Uncontrolled data used in a path expression (dnsreg.go, alert #5).** The DNS-registration key setting is either a key-file path or `name:secret`; the path was handed to `os.Stat` and `os.ReadFile` as it came. A new `tsigKeyFile` refuses a path with a `..` element or a NUL byte (it is then read as `name:secret` and rejected as before); validation and loading both use it. Ordinary absolute and relative paths behave as before.

### Not changed
- **Insecure TLS configuration / Disabled TLS certificate check (netprobe.go, alerts #2 and #6; ldap.go, alert #1).** Left as they are on purpose. The TLS probe in `netprobe.go` is a diagnostic: it must complete a handshake with a server whose certificate is bad, or whose TLS is old, to report that, and it verifies the chain itself afterwards (`trusted`, `verify_error`). The LDAP one is the administrator's explicit "Do not check the server's certificate" option, off by default and logged once an hour. These alerts should be dismissed in GitHub as "won't fix" with that reason, not silenced in code.

### Verified
- `gofmt -l .` empty; `go build`, `go vet ./...`, `go test -race -count=1 ./...` and `CGO_ENABLED=0 go vet` / `go test` all pass (native amd64 with PAM headers); the new `TestTSIGKeyFileRefusesTraversal` covers a plain path, `..` in two forms, a NUL, a directory and a missing file.
- Cross-compiled (cgo off, so the PAM stub) for linux/amd64, arm64, arm, 386 and riscv64.

### Not verified
- CodeQL was not run here: whether GitHub closes alerts #3 to #5 on the next scan is not confirmed. No live daemon was started: the changes are in the flow report names and in key loading, and only the unit tests ran them.

## [v40] - 2026-11-20 — Exporters moved to Monitor; the Flow menu is Flows

### Changed
- **The Exporters card moved from the Flow page to Monitor ▸ Exporters**, its own page with the same table, CSV download and right-click tools. The Flow page keeps the **Exporters** tile.
- The first menu entry is **Flows** (was Flow); the help and docs say so. Settings keys and the `flow` page address are unchanged.

### Verified
- `node --check` on both scripts; the pages in headless Chromium with the CSP on: the menu reads Flows and lists Monitor ▸ Exporters, the Flows page has no Exporters card, and the new page shows the rows.

### Not verified
- Against a live daemon (the pages were run on a mock).

## [v39] - 2026-11-20 — a stale CSRF token no longer breaks a button

### Fixed
- **"missing or invalid CSRF token" on Upgrade ▸ Upload ▸ Fetch from online (and any other button).** The page's token belongs to the sign-in it made, but the session cookie is shared by every tab of the browser: signing in again (in another tab, or after the daemon dropped the session and a login was made elsewhere) leaves the first tab with a token the daemon refuses, and its next change failed with that message. The page now takes that answer as a cue to ask the daemon who it is signed in as, takes the current token and sends the request once more (also for the release upload). A real CSRF failure still shows: the retry happens once, and only when the daemon's token differs from the page's.

### Verified
- Reproduced in headless Chromium against the real GUI code and the test server: sign in, open Upgrade, sign in again from a second tab (the cookie changes), tick Fetch from online and press Upload. Before the change that request is the 403 above; now it is refused once, repeated with the new token and answers 200 ("Staged v7"). Also checked that the normal case sends a single request, and that a relayed request (through another node) takes the same path. `node --check`.

### Not verified
- Whether this is what happened on your cluster. I could not make the fetch fail any other way: the single-node path and the relay-to-another-node path both answer 200 with a valid token. If it still fails after this, the message will name another cause: tell me what the Log page (Monitor ▸ Log) says at that moment.

## [v38] - 2026-11-20 — version bump

### Changed
- Same tree as v37 (the Flow chart mouseover setting), numbered 38 on request so an installation that already has 37 takes it as an update.

## [v37] - 2026-11-20 — Configure ▸ Settings: turn off the chart's mouseover

### Added
- **Configure ▸ Settings ▸ General ▸ Flow ▸ Chart mouseover.** On by default. Untick it and the Flow page's chart no longer shows the line and the box of values when the pointer is over it. Shared by the whole cluster (`settings.flow.chart_hover`; written only when it is off, so a configuration that never used it stays readable by older versions). The page reads it again at most once a minute.

### Verified
- Headless Chromium with the page's CSP: on, the hover box appears; with `chart_hover: false` the chart has no hover area and no box; unticking the box in Settings saves `chart_hover: false` next to the exporters. gofmt, `go vet`, a new test (absent = on, false is read, the default is not written), the help-field test.

## [v36] - 2026-11-20

### Changed
- The tool popups say "running..." (no space) while a ping, traceroute or scan is going.

## [v35] - 2026-11-20

### Fixed
- **The Close button of the tool popups was on the left.** The popups were positioned with `style` attributes, which the page's Content-Security-Policy (`style-src 'self'`) refuses, so the button and the output box lost their layout in a real browser (my test page sent no such policy). The layout is in `style.css` now. Checked with the same policy as the daemon sends.

## [v34] - 2026-11-20

### Changed
- The Close button of the tool popups sits flush with the right edge of the output. The popup no longer keeps room for a scrollbar beside it (the output box scrolls by itself), which is what left the button inset on some browsers.

## [v33] - 2026-11-20

### Changed
- The Ping, Traceroute, Scan, Lookup and Whois popups have no × in the corner; the Close button is on the right. The Whois labels are one space wider so "Organisation" no longer touches its value.

## [v32] - 2026-11-20

### Changed
- The Topology legend no longer carries the sentence about the squares under the gateway.

## [v31] - 2026-11-20 — the network tools menu works

### Fixed
- **Ping, Traceroute, Scan, Lookup and Whois (v29) showed nothing.** The API wraps every answer as `{ok, data}` and the popups read the answer as if it were not wrapped. They unwrap it now. The test page I used in v29 answered without the wrapper, which is why it passed there.

## [v30] - 2026-11-20 — one row per exporter

### Changed
- **Flow ▸ Exporters shows each exporter once.** An exporter heard by both nodes (its traffic follows the active gateway) had a row per node. It is one row now: the records are added up, the last-seen time is the latest, and the Node column lists the nodes, the one that heard it last first (`flowdir2, flowdir1`). The CSV export has the same rows.

## [v29] - 2026-11-20 — network tools on right-click

### Added
- **Right-click an exporter on the Topology (box or dot), a host on the Flow page, or an exporter in the Flow ▸ Exporters table: Ping, Traceroute, Scan, Lookup, Whois**, as in netdir. Ping, Traceroute and Scan run on the node picked in the Node menu and the popup shows the output as it grows (Traceroute also as a table of hops); Lookup gives the reverse name of an address, Whois the registry data. On a Conversations row each of the two addresses has its own menu. The tools were already in the daemon (`--ping`, `--traceroute`, `--scan`, `--whois`, MCP `net_*`); this is the menu that was missing.

### Verified
- Headless Chromium with the API mocked: the menu and all five popups on a Flow host, and the menu on a Topology exporter box. Not run against a real node (ping, mtr and nmap are needed on it; the Scan popup says so when nmap is missing).

## [v28] - 2026-11-20 — an update no longer loses the minutes a node was collecting

### Fixed
- **Every update restart threw away the last two minutes the node had collected, and more.** The restart replaces the process (`exec`), so the flush of unwritten minutes that runs at a normal stop never ran. A node is only written to once a minute has been closed for two minutes, so whatever it received just before the update was gone. Because the exporters follow the active gateway, those minutes were exactly the ones in which the node being updated was the one receiving: the Flow chart had a hole each time (22:08–22:10, 22:19–22:22 and 22:26–22:29 in the bundle you sent, each ending at an update). The flush now runs before the restart. The templates are written then too.
- **Flows added to a minute that was already written were never written again.** That is flows that arrive late (an exporter reports a flow some minutes after it ended) and flows that come in the minute a restart read back. They were kept in memory, shown in the chart, and lost at the next restart. They are now written as a second record of the minute (Load adds the records of a minute together).

### Verified
- New Go test: flows, a restart, more flows in the same minute, the minute written, a late flow for it, a second restart: all 900 bytes are back (v26 gives 300). In the bundle, every gap in the chart lines up with a window in which the other node held the exporters (the log shows the VIP moving: node2 active 05:08:20–05:10:34, 05:19:33–05:21:47, 05:26:41–05:28:55), and each of those windows ends with that node's restart. gofmt, `go vet`, `go test` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

### Not fixed
- Datagrams that arrive while a node is between its stop and its start (about a second) are lost, as before.

## [v27] - 2026-11-20 — templates survive a restart

### Fixed
- **Holes in the Flow chart after a restart (probable cause, not confirmed on your data).** The templates NetFlow v9 and IPFIX exporters send were kept in memory only, so after a restart those exporters' data records could not be read until the next template arrived (many exporters wait 10 to 30 minutes between sends), and those flows were lost. They are now written to `templates.json` in the flow folder (once a minute, when something changed) and read back at start. The sampling rates are kept with them. Minutes already lost stay lost.

### Verified
- New Go test: templates and rates written by one service are found by a new one. gofmt, `go vet`, `go test` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers). A series over two exporters gives the same minute-by-minute totals in v20 and now, so the query path is not the cause.

## [v26] - 2026-11-20 — Flow chart time labels on round times

### Fixed
- **The time labels under the Flow chart are on round clock times and evenly spaced.** They were picked by slot number, so with a count that did not divide evenly the gaps differed (22:14 then 22:15). Now they fall on every 2 minutes, 5, 10, 15, 30 minutes, 1, 2, 3, 6, 12 hours or a day, whichever keeps them to eight or fewer.

### Not changed
- Minutes inside the range with no flows still draw as zero; that is the data, not the axis.

## [v25] - 2026-11-19 — an exporter's box is titled with its DNS host name

### Changed
- **The top line of an exporter's square on Topology is the host part of the name its address reverse-looks-up to** (sw1 for sw1.example.com). Before, it was the name of the Configure ▸ Exporters entry, which is the same for every exporter an entry that covers a subnet stands for. With no name in DNS it falls back to the entry's name, then the address. The second line is the address only (the format, as before, is in the tooltip, which also names the entry). The filter box matches the host too.
- `/api/flow/exporters` carries `host` for each exporter. The lookup runs in the background (the first call after a new exporter appears has no host for it; the next has), is cached for 30 minutes, and never delays the page.

### Verified
- New Go test: the host is the first label of the cached reverse name, empty when the address has none. In headless Chromium against a mocked API an exporter with host `core1` in entry `cush` is titled core1 and found by the filter `core1`; one without a host keeps its entry name or address. gofmt, `CGO_ENABLED=0 go vet ./...`, `CGO_ENABLED=0 go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

### Not verified
- Not run against a real resolver.

## [v24] - 2026-11-19 — an exporter's box goes green, amber, red, then away

### Changed
- **On Topology an exporter's square is green while its last datagram is under 5 minutes old, amber from 5 to 10 minutes, red from 10 to 15 minutes, and then it is gone.** (v23 had green and amber only.) A red square's line to the gateway is drawn as a down line; with more exporters than the Small square limit the amber and red ones are the ones drawn full size. Help, legend and README say the same.

### Verified
- In headless Chromium against a mocked API: exporters last heard 400 s, 700 s and 1000 s ago are drawn amber, red and not at all; the others are unchanged. gofmt, `CGO_ENABLED=0 go vet ./...`.

## [v23] - 2026-11-19 — exporters are drawn on the gateway they send to, with the squares-to-dots limit and the filter box back

### Added
- **Topology draws the exporters.** Under each gateway's circle, every exporter that is being heard is a square joined to the circle: its name (or address) and format, green while its last datagram is less than 5 minutes old, amber when it has gone quiet, gone from the drawing after 15 minutes. An exporter is drawn on the gateway whose address (VIP, IPv6 VIP or an anycast address) its datagrams were sent to, as it is heard on any node (one square, however many nodes hear it; the tooltip lists them, where it sends, when it was last heard and how much it has sent). Not heard, or sending to an address that no gateway holds: no square. A click opens Flow on that exporter.
- **To tie an exporter to a gateway the collector now learns which local address each datagram arrived on** (`IP_PKTINFO` / `IPV6_RECVPKTINFO`, asked for on the collector's sockets). `/api/flow/exporters` and the cluster answer carry it as `to` (the addresses of the last 15 minutes). A node whose kernel does not give it leaves `to` empty, and its exporters are not drawn.
- **The small-square limit is a setting again** (`settings.topology_squares_above`, Configure ▸ Settings ▸ General ▸ Topology, 1 to 5000, shared, default 36; it was retired in an earlier release and is no longer dropped from a saved configuration). A gateway with more exporters than that draws each as a small square joined to the circle; the full-size square for the one under the pointer shows above it, and only the amber ones are drawn full size.
- **The filter box is back at the top left of Topology** ("Filter exporters", level with the Node menu): only the exporters whose name, address, format, destination address or node holds every word are kept; `AND`, `OR` and `!`/`NOT` work as in the other filters, and with a filter set the matches are drawn full size above the small squares.
- Help for Topology and Settings ▸ General, README.

### Verified
- New Go tests: the kernel reports the address a datagram came in on (IPv4 over a real socket; the IPv6 case is skipped when the host has no IPv6, as here); an exporter remembers where it sends and forgets an address after 15 minutes; the setting is validated (1 to 5000). gofmt, `CGO_ENABLED=0 go vet ./...`, `CGO_ENABLED=0 go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).
- The GUI, in headless Chromium against a mocked API: three exporters on a gateway (one heard on two nodes is one square; one that sends to an anycast address is drawn, amber when quiet; one heard an hour ago, one sending elsewhere and one with no destination are not drawn; an IPv6 address written two ways matches); with 63 exporters the squares become small squares with the amber ones full size; the filter keeps the right ones; the Small square limit saves as 50, is left out at 36, and 9000 is sent for the daemon to refuse.

### Not verified
- Not run against a live exporter, a cluster, or an IPv6 collector socket.

## [v22] - 2026-11-19 — reports skip hours that cannot match, reuse more of what they computed, and reach history that is only on disk

### Added
- **An index of every hour** (its exporters, its ports when there are at most 256, its protocols). A report with an `exporter`, `port` or `proto` term leaves out the hours that cannot have a match, without reading their keys. It is built when an hour is made and when history is read back, and kept for hours that are only on disk.
- **Hours that the memory cap left out of memory are reported.** At start, history is read newest first until the memory cap; older hourly files used to stay on disk and were not part of any report, so with 20 GB of history most of it was invisible. A report that reaches back to them now reads the files (in parallel, outside the lock the collector needs), adds them up and drops them again; the hour's index and its cached sums are kept, so the next report over the same hours does not read the files. `range=all` starts at the oldest file. Wildcard names in a filter still look only at what is in memory.
- **The common groupings of every new hour are put in the cache as the hour is made** (everything, service, protocol, exporter, source AS, destination AS), so a first report over the days before is already quick.
- **One exporter in the cluster means no deduplication round.** Before the digest round the asking node asks every node for the exporters it has in the range (two are enough to know); when there is at most one in the whole cluster nothing is reported twice and the round (about a second per six million keys) is left out. A node that does not answer, does not know the answer (an hour on disk it has not read yet) or runs an older version makes it a no, and the digest round runs as before.

### Changed
- **Reports count in maps made for the grouping** (an address, a pair of addresses, a port and protocol, an AS number) instead of the 80-byte general key, which hashed slowly. Series and the interface and flow groupings use the general map as before. The answers are the same (tested against a plain, slow count for eleven groupings).
- **Host, source, destination, conversation and flow reports over a day or more use each hour's biggest groups only** (1,000 by bytes, 1,000 by packets, and by flows when they are not mostly equal), cached per hour, so a repeat report over a month costs about the same as a service report. The answer says it is approximate, the totals are exact, and the first run and the later ones give the same answer. Reports over less than a day are exact, as before.
- The cache's size follows the machine: 1/50 of its memory, 200,000 to 2,000,000 group entries (30 to 300 MB). It is not part of the memory-cap figure.

### Measured
- Synthetic 300 hours × 20,000 keys (6 million keys) on a 2-core sandbox, one core / two cores: service report with no cache 440 / 143 ms (v21: 560 / 260 ms); host report, first run 2.2 s / 1.1 s, repeat 0.78 s / 0.40 s (v21: 1.5 s / 0.8 s every time); conversation repeat 0.19 s. The first host run is slower than v21 because it also fills the cache.

### Limits
- Cached host and conversation reports are approximate for long ranges, as above. A host that is never among an hour's biggest 1,000 cannot appear in a long report's list, however long it was there.
- The first report over hours that are only on disk is limited by reading and decoding the files; a cold 20 GB takes minutes, not seconds. The next one does not read them again for the low-cardinality groupings; for host and conversation it reads a file again only when its cached sums were evicted.
- Hours that are only on disk can be dropped from the cache when it is full; the index is kept.
- A query does not stop reading files when the asking side gives up; the work is finished and thrown away.

### Verified
- New tests: the compact group maps give what a plain count gives for eleven groupings; parallel answers equal serial ones for twelve groupings and the digest adds up; the index leaves out the right hours for exporter, port and protocol terms and none otherwise; long host reports are marked approximate, stable between first and cached runs, with exact totals, and short ones are exact; hours that exist only as files give the same report as when they were in memory, keep their index and are served from the cache the second time; a store loaded under a tiny memory cap reports its older hours; the exporter set of a range. gofmt, `CGO_ENABLED=0 go vet ./...`, `CGO_ENABLED=0 go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

### Not verified
- No `-race` run (cgo and the PAM headers are missing here). The shared state is the cache and the index map, each behind its own mutex, and one accumulator per worker.
- Not tried on real 20 GB of data, on a many-core machine or in a cluster of mixed versions (an older peer answers "bad op" to the exporter question, which counts as a no).

## [v21] - 2026-11-20 — long-range reports use every core, reuse finished hours, and get longer to finish

### Changed
- **A flow query is spread across all cores.** A report (and the first, deduplication round of one) is a sum over buckets; each worker now adds its share into an accumulator of its own and the accumulators are added up at the end, so the answer is identical to the serial one. Small queries (under 20,000 keys) still run on one goroutine. Each worker makes its accumulator on its own goroutine and keeps its running sums in locals: before that, two workers' counters shared a cache line and the cores slowed each other down instead of helping.
- **Finished hours are cached for reports grouped by service, protocol, exporter, interface, source AS or destination AS (and for totals).** An hourly bucket is made once and never changes, so what a query takes from it is kept, keyed by the hour, the filter, the grouping and the deduplication losers. The next report over the same or an overlapping range adds the kept groups instead of walking the hour's keys. A bucket whose key count, folded count or "other" no longer matches is recomputed. The cache holds at most 400,000 group entries (about 60 MB) and drops the least recently used. Groupings with about one group per key (host, source, destination, conversation, flow) and time series (`step`) are not cached: there is nothing to save, or the slots differ.
- **Long ranges get longer to finish.** A node gets 10 s per round for a range up to 6 h (as before), 30 s up to 7 days and 100 s beyond. The asking side waits twice that plus 10 s (30 s at least, so short reports are unchanged): 210 s for a 30 day or longer range. The web, MCP and CLI paths use it; the web and MCP servers' write timeouts are 5 minutes (were 90 s) and the cluster's 4 minutes (were 2) so a slow report is not cut off by the server.

### Measured
- Synthetic 300 hours × 20,000 keys (6 million keys) on a 2-core sandbox: a service report 560 ms → 260 ms, a host report 1.5 s → 0.8 s (both with the cache off); the same service report with every hour cached takes well under a millisecond. These are the numbers of a small machine with data that fits in memory: a server with more cores gains more, and a report over data that has to come from disk is limited by the disk, as before.

### Limits
- The cache helps most for repeated reports over the same ranges (a dashboard, a rolling 7 or 30 days). A report with deduplication is cached under its losers: when new flows change the set of losers, the hours are computed again once.
- Host and conversation reports over very long ranges are still the heaviest: they have to add up millions of distinct groups.

### Verified
- New tests: parallel answers equal the serial ones (reports and series, five groupings) and the digest adds up; cache hits, a changed bucket, different filters, losers and their order; the cache stays within its budget; the timeouts scale with the range. gofmt, `CGO_ENABLED=0 go vet ./...`, `CGO_ENABLED=0 go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

### Not verified
- No `-race` run (needs cgo and the PAM headers, which the sandbox lacks); the sharing between goroutines is the accumulators (one per worker) and the cache (its own mutex).
- Not tried on real 20 GB of data or on a many-core machine.

## [v20] - 2026-11-20 — the Flow page's top bar is laid out like every other page's

### Changed
- **The Node picker on the Flow page has the same room beside the Help button as on every other page.** v19 added padding to the wide Flow page's top bar; the cause was that this page alone widened the top bar to 1900 px. It now keeps the width of the others (the content below and the banner stay wide), and the padding from v19 is gone.

### Verified
- In headless Chromium at 1900, 1600 and 1300 px the Node picker and the Help button are at the same positions on Flow, Settings and Monitor ▸ Node (gaps of 225, 75 and stacked px). gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

## [v19] - 2026-11-20 — the Node picker is no longer under the Help button on the Flow page

### Changed
- **On the Flow page the Node picker sits clear of the ? button.** The Flow page is wider than the others (up to 1900 px), so on a wide screen its top bar reached the right edge, where the fixed Help button is, and the button covered the picker's arrow. The wide page now leaves room for the button, so the picker looks as it does on the Topology page. Narrower windows already put the bar below the button and are unchanged.

### Verified
- The Flow page in headless Chromium at 1900 and 1400 px against a two-node mock: the picker, its arrow and the ? button are all visible and apart. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

## [v18] - 2026-11-20 — "All" starts at the oldest data of any node

### Changed
- **`range=all` (the All choice on the Flow page) starts at the oldest bucket of any node in the cluster**, not of the node that was asked. Reports always read every node; only the start of All came from the asking node, so older data held only on another node was left out. The node status now carries `oldest` (the time of the node's oldest bucket), and the asking node takes the earliest of them. A node that cannot be reached, or runs an older version that does not report it, is left out of the choice of start and the report says so as before.

### Verified
- `go test`: a node's status reports its oldest bucket and, with no other node, `oldestAll` is that one. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

### Not verified
- With two or more real nodes: the cluster path reuses the status call the Flow status page already makes, but it was not run against a live cluster here.

## [v17] - 2026-11-20 — the Flow chart no longer falls to zero at the right edge

### Changed
- **The Traffic Over Time chart ends at the last time slot that has data and never draws the slot still being filled.** The chart used to lay out every slot up to the end of the range, so the current minute (or hour, on the longer ranges) and anything after the newest data was drawn as zero and the chart ended in a fall to the baseline that never happened. Slots with no data inside the chart still show as zero, as before. A range with fewer than two finished slots says "Not enough data yet to draw a chart." instead of drawing a line from nothing. The CSV download follows the same slots.

### Verified
- The Flow page in headless Chromium against a mocked API: the top edge of the stack stays level at the right edge (no fall to the baseline). gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

### Not verified
- Against a real collector's data over a day boundary or a long range; the cut-off of the unfinished slot uses the browser's clock.

## [v16] - 2026-11-20 — each node can register its own addresses in DNS

### Added
- **DNS registration** (Configure ▸ Settings ▸ DNS, `--dnsreg`, `dns_register` in the node's config file): the `autoregdns` script, built in. A node puts its own interface addresses into DNS with RFC 2136 dynamic updates over TCP, signed with a TSIG key: `host.domain` for its first IPv4 and IPv6 address, `host-interface.domain` for every address of an interface, and a PTR record for each address. The domain defaults to the first search domain in `/etc/resolv.conf`, the server to the primary in the zone's SOA record (each reverse zone has its own SOA lookup and falls back to the forward zone's server). A check runs every 300 s plus up to 30 % jitter (both settable) and sends an update only for a record that is wrong or missing.
- The key is a BIND key file or `name:base64secret[:algorithm]` (hmac-md5, -sha1, -sha256 default, -sha384, -sha512). It is hidden from read-only accounts, from MCP and from the troubleshooting bundle, and the GUI box hides what is typed.
- **Register now** and **Remove records** buttons and `--dnsreg-now` / `--dnsreg-remove`; the state of the last run (right, updated, removed, failed, the error of each failed record) is shown under the settings and by `--dnsreg`. Help topic for the new tab, `--dnsreg*` in `--help`, README section, `flowdir/dnsreg.json` in the troubleshooting bundle.
- The setting is per node and never replicated, and leaves no key in the file until it is used, so older versions still read the file.

### Changed (compared with the script)
- A name's whole address set is replaced in one UPDATE message, so a second address on an interface no longer overwrites the first, and a client never sees a name half done. `host.domain` gets the first address of *each* family (the script gave the first address only to one family).
- Not registered: the gateways' VIPs and anycast addresses (they move between nodes), interfaces that are down, IPv4 loopback of the whole 127/8, and interfaces matching `skip_interfaces` (for `docker*`, `veth*` and the like).
- A zone is found from the SOA record in the answer or, for a name below the apex, in the authority section; an SOA of the root or of `in-addr.arpa` / `ip6.arpa` is not taken for a zone of this network.
- Remove deletes a PTR record only while it still points at this node's name.
- The result of an update is the reply's result code, with a hint for REFUSED (no or wrong TSIG key) and NOTAUTH (not the primary).

### Verified
- `go test`: a fake authoritative server that checks the TSIG signature on its own (the MAC recomputed from the message) covers first registration, an unchanged second run sending nothing, one changed record put right, remove leaving other nodes' records alone, no key / wrong key refused and nothing written, the server and domain settings, the zone lookup through a resolver file, reverse names for IPv4 and IPv6, key formats (file and `name:secret:alg`), validation, an unused setting leaving no key, the loop starting and stopping, VIPs excluded.
- A real daemon (CGO off) driven through the CLI against a small stdlib DNS server: `--dnsreg-key … --dnsreg-enable` registers A, A and PTR with signed updates, the loop starts again after a daemon restart from the saved file, `--dnsreg-now` finds all three right, `--dnsreg-remove` removes them, `--dnsreg-disable` and clearing the settings leave no `dns_register` key, a bad key is refused with a message, the troubleshooting bundle shows `<removed>` for the key.
- The Settings page in headless Chromium against a mocked API: the new DNS tab, the key box hides its text, the saved block carries the key and the interface patterns (defaults are not written), emptying every box leaves no `dns_register` key, Register now and the two-click Remove records call the right routes. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

### Not verified
- Against a real BIND, Knot or Windows DNS server (only the fake and the TSIG maths of RFC 8945 were checked), and IPv6 reverse zones delegated at a different length than /64. The reply's own TSIG signature is not checked.
- `go test -race` (cgo and the PAM headers are not available here), the real PAM login and a multi-node cluster run.

## [v15] - 2026-11-19 — the Flow measure is a drop-down too

### Changed
- **Bytes, Packets and Flows on the Flow page are a drop-down** next to the time range and Group by, so the bar is three drop-downs and no buttons.

### Verified
- The Flow page in headless Chromium against a mocked API: three choices, no buttons left in the bar, picking Packets sends `metric=packets`. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

## [v14] - 2026-11-19 — the Flow time range is a drop-down

### Changed
- **The time range on the Flow page is a drop-down** (15 Min, 1 Hour, 6 Hours, 1 Day, 7 Days, 30 Days, 90 Days, All) like the Group by one next to it, in place of a row of eight buttons. Bytes, Packets and Flows stay buttons.

### Verified
- The Flow page in headless Chromium against a mocked API: the eight choices, picking 30 Days sends `range=30d` and the box shows it. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

## [v13] - 2026-11-19 — history is kept until the disk cap, and the Flow page can look at all of it

### Changed
- **Hourly history is no longer limited to 7 days.** It is kept until the disk cap (Configure ▸ Settings ▸ Flow ▸ Disk cap) removes the oldest files. `hour_days` still sets a limit in days when one is wanted. Existing configs that set it keep it; a config that did not set it now keeps everything the cap allows. Minute detail is still kept 6 hours.
- **The Flow page has 30 Days, 90 Days and All** next to the 15 Min to 7 Days buttons. All goes back as far as this node's data goes. The API takes `range=30d`, `90d`, `1y` or `all`, and the longest range is 10 years (it was 400 days).
- **When the disk cap removes an hourly file, that hour also leaves the reports**, as it would after a restart (it used to stay in memory until its time ran out).

- **The product is called FlowDirector**, not MCP Flow Director: the window title, the login and menu header, the help, the installer and uninstaller, the certificate subject, the MCP server's title and the docs.

### Cost
- Each hour held in memory takes about 220 bytes a key, up to 4.4 MB at 20,000 keys. A year of busy hours is gigabytes. The memory cap (`mem_max_percent`) drops the oldest hours when it is reached, so how far back you can look is the lower of what the disk cap and the memory cap allow. Reports are answered from memory; the files are read back at start, newest first.

### Verified
- An hour 40 days old is kept with no limit and dropped with `hour_days` set to 7; `range=all` starts at the oldest hour and finds it; 90d and 1y are accepted; the disk cap removing an hourly file removes that hour from the reports. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).
- Not verified: a long history on a real box (memory and the time a report over a year takes).
- `all` starts at the oldest data of the node that is asked; a node whose peers hold older data does not see it.

## [v12] - 2026-11-19 — wildcards in the Flow filter, no red text beside the box

### Added
- **Wildcards in `host`, `src`, `dst` and in bare words.** `10.1.1.*` is the subnet 10.1.1.0/24, `10.1.*.*` is 10.1.0.0/16 (`10.*` is a /8); `*.cox.net` is every host whose DNS name ends in .cox.net; `2001:db8:*` and `10.*.1.1` are matched against the address text. They work with `AND`, `OR`, `NOT`, commas (`host=10.2.3.3,*.cox.net`), the MCP tools and the other nodes of the cluster.
- A trailing-star IPv4 pattern becomes a prefix when the filter is read. The others are patterns that each node turns into addresses of its own, from the addresses its rollups hold for the range (the busiest 4,000), using the reverse-name cache the reports already use (30 minutes). The first query with a name pattern can take a few seconds while names are looked up; the next ones are instant.

### Changed
- **No red message beside the filter box.** A filter that is not understood turns the box red and the reason is its tooltip; the last report stays on screen.

### Verified
- Pattern matching, the IPv4 conversions, and filters run through the same trip a peer's copy makes: subnets, names, IPv6, a star in the middle, NOT, OR, commas, a pattern that matches nothing (zero, not everything). The Flow page in headless Chromium: a bad filter gives a red box with a tooltip and no text beside it. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).
- Not verified: name patterns against a real DNS server (the tests give the lookup a fixed answer).

## [v11] - 2026-11-19 — flow files are written off the lock, on more than one core

### Changed
- **Encoding, compressing and writing the flow files no longer happen while the store is locked.** A minute is copied under the lock (a copy of its keys, nothing more) and a writer goroutine of its own does the rest, so a busy minute cannot hold up the collector or a query. `Close` and a clean stop wait until everything handed to the writer is on disk.
- **A long record is packed on several cores.** A record over 1 MB is cut into 512 KB blocks that are compressed at once (up to GOMAXPROCS). Files of v9 and v10 are still read.
- The writer's queue holds 8 records. If the disk cannot keep up, the collector waits for it rather than let memory grow.

### Measured
- A 3 MB record (100,000 keys): the gob encoding takes about 45 ms, the compression itself about 9 ms. Splitting the compression across two cores saves a millisecond or two, so the gain is in moving the whole write off the lock, not in the threads.

### Verified
- New tests: a record packed in blocks (read back, mixed with a plain frame, cut, damaged), a writer that is busy while the store lock is held (no deadlock), and Close waiting for the queue. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).
- Not verified: under the race detector (the package does not build with cgo here, the PAM headers are missing). The writer owns the open file alone, and the one field it shares with the store (the current file name) has its own mutex.

## [v10] - 2026-11-19 — the Flow page is wider, and a conversation no longer scrolls sideways

### Changed
- **The Flow page uses up to 1900 px** (it was 1150), cards, top bar and banner together, so two full IPv6 addresses fit in one conversation row.
- **On a window too narrow for both addresses of a conversation, the second goes under the first** instead of the list scrolling left and right.

### Verified
- The Flow page in headless Chromium against a mocked API with 39-character IPv6 addresses at 1280, 1440 and 1920 px wide: the list does not scroll at any of them. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

## [v9] - 2026-11-19 — the flow files are compressed

### Changed
- **The minute and hourly files in the flow folder are compressed** with a small LZ4-style codec written into flowdir (standard library only, no setting). On test data the files are about 60% of their old size, for about 5 ms of CPU per minute at 20,000 keys (about 180 MB/s to write, 330 MB/s to read back at start).
- Each record is a frame with its length and a checksum. A frame cut short by a kill, or damaged, ends that file and the records before it are kept.
- Files written by v8 and older (plain) are still read and need no conversion; they are removed as they age out.

### Verified
- Round trip for empty, short, repetitive, random and 64 KB-plus matches; 2,000 damaged blocks (flipped and cut) return an error and never panic; compressed, plain and torn files; the store restart test reads compressed files back. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).
- Not verified: the saving on your real traffic. The 40% is from random synthetic keys; real files should compress at least as well.

## [v8] - 2026-11-20 — long host names no longer widen the Flow list

### Changed
- **A host name under an address is cut at 22 characters with an ellipsis**, and the whole name shows in the hover tooltip. The Flow lists no longer scroll sideways because of long names (a reverse-DNS name such as a CDN's can be 70 characters).

### Verified
- The Flow page in headless Chromium against a mocked API with a 70-character name: the list does not scroll, the name is cut, the tooltip holds the whole name. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

## [v7] - 2026-11-20 — a plainer Flow page

### Changed
- **No pills above the Flow chart.** The ranked list under it already carries each colour, and the hover box names every series.
- **The host name is under the address** in the Flow lists (it was beside it), so a long name no longer pushes the row wide. In a conversation each side has its own name under it.

### Verified
- The Flow page in headless Chromium against a mocked API: no legend above the chart, the name under each address. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

## [v6] - 2026-11-20 — flows sent to a node's own address are received

### Fixed
- **Flows sent to a node's own address were never read.** The collector listened only on the gateway addresses and on the node's `flow_listen` addresses, so an exporter pointed at the node itself (the usual first setup) reached a port with no socket behind it: tcpdump saw the packets, the Flow page stayed empty and nothing was counted as refused. With no `flow_listen`, the collector now listens on every address of the node (`0.0.0.0` and `::`), which also covers the gateway addresses the node holds. With `flow_listen` set, it still listens only on those addresses and the gateway addresses. A host without IPv6 no longer logs an error for the `::` socket.

### Changed
- **The Flow chart is drawn at the width it has.** It was drawn 760 units wide and stretched to the page, so on a wide window its text, legend and hover box came out about twice the size of the rest of the page. It now takes the width of its box, and is drawn again when the window is resized. The Flow page's column could also stay wider than a narrowed window (a grid column that would not shrink); it shrinks now.
- **The Storage folder box shows the folder in use**, not an empty box: the page asks the node being configured (`GET /api/flow/status?local=1`, which also reports `default_dir`). Saving with the default folder does not write `flow_dir`; any other path does.

### Verified
- The Flow chart in headless Chromium at 1700 and 1300 px wide: the drawing is 1:1 with the page (1076 and 986 px) and is redrawn on resize.
- The page in headless Chromium against a mocked API: the box shows the folder in use, a save that leaves it alone writes no `flow_dir`, a changed path is written.
- A daemon with no gateway and no `flow_listen`, an exporter network listed: it listens on `0.0.0.0` for 2055, 4739 and 6343, and a NetFlow v5 packet sent to `127.0.0.1:2055` from a listed address appears in `--flow-top host` and as an exporter in `--flow`. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

### Not verified
- A real firewall's NetFlow v9 or IPFIX (templates, field layout), `::` on a host with IPv6, and a node that holds a gateway address next to the wildcard socket.

## [v5] - 2026-11-20 — the Flow page works when another node is picked

### Fixed
- **The Flow page showed "this part of the GUI always acts on the node you are logged in to"** and no data as soon as a node other than the one you signed in to was picked in the Node menu (a two-node cluster, signed in on one, the other picked). `/api/flow` was missing from the list of API areas that can be relayed to another node (`proxyPrefixes`), so the page's report, exporters and status calls were refused. It is added; a report is cluster-wide whichever node answers. `TestProxyRelaysFlowCalls`.

### Verified
- A daemon started on a config with one exporter network, a NetFlow v5 packet sent to it from an address in that network: `--flow-top host` shows the two conversations, `--flow` lists the exporter by its name, 0 refused. gofmt, `go vet`, `go test ./...` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers).

### Not verified
- The page against a real two-node cluster with the Node menu on the other node (the relay is the same code path as the other pages; the test pins the path list). NetFlow v9 or IPFIX from a real firewall.

## [v4] - 2026-11-20 — the flow storage folder is in the GUI

### Added
- **Storage folder** under Configure ▸ Settings ▸ General ▸ Flow: the folder this node keeps the flow rollups in (`flow_dir`, an absolute path; empty is `flow` in the state directory). It is per node and not shared, because a path belongs to one host. It is read when the daemon starts, so a change applies after the node is restarted, and files in the old folder are not moved. The page keeps writing the node's `flow_listen`, which still has no box.

### Verified
- The page in headless Chromium against a mocked API: the field shows the saved folder and a change is saved as `flow_dir` without touching `settings.flow`. The help test lists the field. gofmt, `go vet`, `node --check`.

### Not verified
- A node moved to a new folder on a real daemon (the folder is created at start; the code is unchanged).

## [v3] - 2026-11-20 — an upgrade from v1 and from v2's tree must work

### Fixed
- **A v1 configuration did not load.** The device inventory was removed from the code but not from the reader: a config that still held `devices`, `device_credentials`, a device on a gateway, an MCP key or allowed source limited to devices (`"devices"`, `devices=`), the privacy secret words, `settings.flow.sources` or the per-node `flow_dir_max_percent` / `flow_mem_max_percent` was refused as having unknown keys, and the daemon exited with status 1. These keys are now dropped when the file is read. Nothing is lost that still matters: the addresses of the old devices and `flow.sources` become entries of `settings.flow.exporters` (named after the device, or the address), so the same senders are still accepted, and the two caps become `settings.flow.dir_max_percent` and `mem_max_percent`. The next save writes a v2-style file. `TestV1ConfigStillLoads` reads `testdata/v1_config.json`, a v1 file with all of these.
- **Files were deleted from the tree**, against the rule in CLAUDE.md (trees are copied over older ones). A leftover `devcapture.go`, `devices.go` and the rest then no longer compiled (`go build failed`). Every removed file is back as an empty file (`package main`, or `package device` under `device/`) and stays; the leftover `devprobe` is an empty `main`. A copy of this tree over the previous one builds and vets.

### Verified
- The daemon was started on `testdata/v1_config.json` (a v1 file): it loads, listens for NetFlow, IPFIX and sFlow and the MCP endpoint, and runs until stopped.
- This tree copied over the old one (the tree before the device removal) builds and vets.
- gofmt, `go vet ./...`, `go test ./...` without cgo (all pass except `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers), cross-builds for linux/amd64, arm64, arm, 386 and riscv64.

### Not verified
- `install.sh` upgrading a real node (the sandbox has no systemd and no PAM headers); the start with PAM, and the GUI, against the migrated config.

## [v2] - 2026-11-19 — a flow collector, not a device manager

### Added
- **Configure ▸ Exporters** (`settings.flow.exporters`): the senders whose flow packets are read, each a `name` and an `address`: an IPv4 or IPv6 address, a network (`10.9.0.0/16`) or a host name (looked up every minute). Anything not listed is refused and counted. The name is what the Flow page and `exporter=` call it; a network's name stands for every address in it, the narrowest network wins. An entry can be switched off (`disabled`). The collector listens as soon as there is one exporter.
- **Disk cap and Memory cap as shared settings** (Configure ▸ Settings ▸ General ▸ Flow; `settings.flow.dir_max_percent` and `mem_max_percent`, 1 to 100, default 90). They were per-node file keys (`flow_dir_max_percent`, `flow_mem_max_percent`); each node applies the shared percentage to its own volume and memory. `flow_dir` and `flow_listen` stay per node.
- **Filter bare words**: in the Flow filter a bare number 0–65535 is a port, and any other bare word (an address, a network, a name) is a host; commas make lists (`443,8443`, `10.0.0.1,10.0.0.2`). A bare `0` matches nearly every flow, because the client's ephemeral port is stored as port 0 (the help says so).
- Tests for exporter validation, for which sender is accepted and what it is called (networks, the narrowest wins, host names, disabled entries, a removed entry), and for the `exporter=` filter by name, address and network.

### Changed
- **Flow is the default page after sign-in.** The Flow filter box is twice as long (36 rem).
- **Configure ▸ Devices is gone, and so is everything that polled a device**: the device drivers, the Logins, Checks and Tags pages, the device health checks, the `device_*` MCP tools and their `/api/devices/...` calls, the packet capture, the change and raw-change tools, the Entra, Meraki and firewall troubleshooting, the user and device troubleshooting, the federation with other directors, the answer cache, the device squares under a gateway on Topology, the secret-word list and the per-device scope of MCP keys and sources. A flow collector only needs to know who may send it flows. The MCP endpoint offers `flow_top`, `flow_timeseries`, `flow_exporters`, `flow_status`, `list_nodes` and `get_topology`, and only reads.
- **`settings.flow.exporters` replaces the device inventory and `settings.flow.sources`**; the exporter filter takes a name, an address or a network, and works with every address a network holds.
- New gateway group numbers start at 230. The default cluster port is 19997; an existing `cluster.listen` in a config file is not changed.
- The help panels, the README, QUICKSTART and CLAUDE.md describe the collector only; no text calls flowdir a fork of anything.

### Fixed
- The Flow page showed "tot.points is null" when a report had no series.
- A fix in this release's own work: the MCP flow tools were registered from a file removed with the device tools and would have vanished; they are registered in `mcp.go` and the MCP tests now require them.

### Verified
- gofmt clean, `go vet ./...`, and `go test ./...` without cgo: everything passes except `TestUpdateBuildApplyAndRollbackGuard` (it runs `go build` with cgo and fails in a sandbox without the PAM headers, `security/pam_appl.h`). Cross-builds for linux/amd64, arm64, arm, 386 and riscv64. `node --check` on `app.js` and `help.js`.
- The GUI was run in headless Chromium against a mocked API: Flow as the default page; Configure ▸ Exporters shows, edits and saves the list (a changed address, a disabled entry kept); Settings ▸ General ▸ Flow shows 90 and 90 for the caps and saves `dir_max_percent: 80` while keeping the exporters; the help panels open on Topology, Exporters, MCP, Privacy, Monitor ▸ MCP and Flow.

### Not verified
- The GUI against the real daemon (there is no PAM in the build environment), and the collector running with a configured exporter list and real exporters (host names, networks, IPv6, a disabled entry); the logic is covered by unit tests only.
- `snaps/` (screenshots of the old product: the device pages and the old name) is left out of the archive and no document refers to it; I was not allowed to delete the folder from the working tree, so remove it there.
- Left in place although nothing needs them any more: the `ro`/`rw` access of MCP keys and sources (MCP is read-only either way), the privacy rules for serial and MAC addresses, the command-line network tools (ping, trace, scan, whois, lookup) and their server endpoints, packet capture on the node itself, and `nmap`/`mtr` in `install.sh`.
- The default update repository `https://github.com/micush/flowdir` is an assumption: set the real one in Configure ▸ Upgrades.

## [v1] - 2026-11-19 — flowdir: a clustered flow collector

The first release of flowdir: a clustered NetFlow, IPFIX and sFlow collector with the gateway VIP election, anycast over BGP and OSPF, the cluster (shared settings, join codes, updates), the web GUI and the MCP endpoint.

### Added
- **Flow collector**: UDP listeners for NetFlow (2055), IPFIX (4739) and sFlow (6343) on every gateway address a node serves (VIPs, further and anycast addresses) and on the node's own `flow_listen` addresses, bound with IP_FREEBIND like the MCP listeners. Exporters are accepted when they are in `settings.flow.sources`; anything else is counted as refused and dropped before decoding.
- **Decoders** (`flow_decode.go`, standard library only): NetFlow v5, v9, IPFIX (enterprise and variable-length fields) and sFlow v5 raw-packet-header samples; sampling from the v5 header, v9/IPFIX options records (fields 34, 50, 305) and the sFlow sample. Every read is bounds-checked; templates are limited per exporter and in total.
- **Template replication** (`flow_cluster.go`): a template or sampling rate one node learns, or that changes, goes to the other nodes within a moment over the signed cluster channel, and a node that starts fetches everything the others know, so an exporter whose packets move to another node is read at once.
- **Store** (`flow_store.go`): per-node rollups: minute buckets by exporter, addresses, service port, protocol, interfaces and AS numbers (the client's ephemeral port is not a key), a key limit per bucket, hourly buckets keeping the biggest keys, written to `flow/` in the state directory and read back at start. `settings.flow` is shared; `flow_listen` is per node.
- **Flow** (GUI; its own entry at the top of the menu, above Topology): time range, group by (conversations, hosts, sources, destinations, services, protocols, flows, exporters, interfaces, AS), bytes/packets/flows, a stacked chart of the top eight with the rest as "Other", the ranked list with shares and average rates, click-through filters that move one level down, a filter box (in the header of the ranked list, centred) that is applied as you type (a moment after the last key) and takes AND, OR, NOT (or `!`) and brackets (`(src=10.1.0.0/16 OR dst=10.1.0.0/16) AND !port=53`; the same `filter` argument is in `--flow-top`, `/api/flow/report` and the MCP tools; a filter with an expression leaves out the folded "everything smaller" entries; the tree is checked for size and depth when a peer sends it), the exporters list, and CSV download of each card. Help panel `flow`.
- **Deduplication** (`dedupe`, on by default, a box under Configure ▸ Settings ▸ General ▸ Flow; `dedupe=on|off` per report): a flow several exporters report counts once in a report, as the exporter that counted most bytes in the range reports it. It works across nodes (anycast): a first round collects each node's digest of (flow, exporter, bytes), the asking node picks the reports to leave out and sends them with the query. Not applied when grouping by exporter or interface. A node's digest holds its biggest 100000 flows (`dedupe_cut` says so); NAT'd flows count twice.
- **Caps** (per node): `flow_dir` sets the folder; `flow_dir_max_percent` (default 90) caps it as a percent of the volume it is on, and `flow_mem_max_percent` (default 90) caps what the rollups hold in memory as a percent of the machine's or cgroup's memory. Both are first in, first out: the oldest files, or the oldest buckets, go first; the file being written and the newest minute stay. History is read back newest first and stops at the memory cap. `flowdir --flow`, `/api/flow/status` and `flow_status` show use, cap and what was removed.
- **Reports** (`flow_query.go`, `flow_api.go`, `flow_cli.go`): by conversation, flow, src, dst, host, service, protocol, exporter, interface, src_as or dst_as; filters by exporter, host, src, dst, port, proto, interface and AS; reports and time series. The node asked fans out over `/cluster/flow/query` and adds the nodes up (a flow is on exactly one node); a node that does not answer is named in the answer. Rows carry share, average rate and names (device, reverse DNS, service). Reached as MCP tools `flow_top`, `flow_timeseries`, `flow_exporters` and `flow_status`, as `GET /api/flow/{report,exporters,status}`, and as `flowdir --flow` and `flowdir --flow-top BY [--flow-args ...]`. A key limited to some devices is neither offered the flow tools nor served the API.

### Changed
- **Saving from Configure ▸ Settings keeps the flow settings.** The page builds the configuration from its own boxes, so `settings.flow` (`enabled`, `sources`, `max_keys`, ...) and this node's `flow_listen`, `flow_dir`, `flow_dir_max_percent` and `flow_mem_max_percent` would have been dropped by any save from it; they are now carried through (only `dedupe` has a box).
- The web GUI's default port is 19996 (was 22161): `web.listen`, the installer, the help text and the default port of a federated flowdir device (`platform: flowdir`) all follow. Nodes of one cluster keep working on any port; an existing `web.listen` in a config file is not changed.

### Verified
- After the rename: gofmt clean, `go vet ./...`, and `go test ./...` without cgo: everything passes except `TestUpdateBuildApplyAndRollbackGuard` (all but `TestUpdateBuildApplyAndRollbackGuard`, which needs the PAM headers). Cross-compiles for linux/amd64, arm64, arm, 386 and riscv64. `bash -n` on `install.sh`, `uninstall.sh` and `get.sh`; `install.sh --dry-run -y` on an Ubuntu os-release prints the new names and paths.
- Flow collector, before and after the rename: tests of every decoder against hand-built packets, 25 000 mutated, truncated and random packets without a panic, template replication, sampling, the store (key limit, compaction, persistence and reload), the merge of node answers, and the MCP tools through `tools/call`.
- Two real daemons joined into a cluster, exporters sending NetFlow v5, v9, IPFIX and sFlow from their own addresses: a report asked of one node adds both nodes up; data-only packets of an exporter whose template only the other node received are decoded, and an exporter nobody has a template for is counted in `no_template`; with one node stopped the report answers and names it; after a restart the history is read back and a template learned in the meantime is fetched. The cluster join, the template replication and the report were run again with the renamed binary.
- Throughput on a 2-core sandbox: 173 ns per stored flow, 706 ns to decode and store a two-record NetFlow v9 packet (about 2.8 million flows/s in one goroutine, before the UDP socket).

### Not verified
- The Flow page was run in headless Chromium (light and dark) against a mocked API, not against the daemon: there is no PAM in the build environment. The data shapes it reads are those of `/api/flow/report` and `/api/flow/exporters` as the Go tests pin them.
- With PAM: the GUI and `/mcp` do not start in a build without cgo, so the API and MCP tools were exercised in-process and the live clusters through the CLI only. `TestUpdateBuildApplyAndRollbackGuard` runs `go build` with cgo and fails in a sandbox without `libpam0g-dev`. `shellcheck` was not available, so the scripts were only syntax-checked.
- Real exporters, a VIP or anycast move under a running exporter, IPv6, and replication of one node's flow history to another (a lost node's flows are unavailable until it returns) were not done.
