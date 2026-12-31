# Developing net-merge

Technical notes for people who want to build, change or understand net-merge. For installing and using it, see the [README](../README.md).

## Command line and flags

```
net-merge on | off        start / pause merging in the running tray
net-merge quit            pause and exit the tray
net-merge status | list   live numbers / which adapters are used and why
net-merge autostart on|off|status
net-merge tray            tray app (asks for admin once)
net-merge run             system-wide in a console window
net-merge socks           plain SOCKS5 proxy on 127.0.0.1:1080 (no admin, per-app)
net-merge cleanup         remove leftover routes after a crash
net-merge install         macOS only: sudo net-merge install, lets the tray start without a password
net-merge version
```

Flags for `tray`/`run`/`socks`: `-include "WiFi,Ethernet"` (only these adapters), `-weight "Name=3"`
(fixed weight instead of measured), `-ipv6 auto|on|off`, `-mtu 10752` (virtual adapter MTU, see below),
`-pprof 127.0.0.1:6060` (Go profiler, loopback only), `-log file`, `-phone-cooling` (hold a phone hotspot
to `-phone-cool` after long heavy use; default: the tray's saved choice, off unless ticked), `-phone-cool 20`
(Mbit/s for that, 0 = never), `-phone "Name"` (treat this adapter as a phone hotspot too).

## How it works

```mermaid
flowchart LR
    App["Your apps"] --> TUN["Virtual adapter<br/>Wintun, TUN or utun<br/>two /1 routes per IP family"]
    TUN --> Stack["Userland TCP/IP stack<br/>gVisor, through tun2socks"]
    Stack --> Sched["Scheduler<br/>lowest (busy flows + 1) / weight"]
    Sched --> Wifi["New socket pinned to Wi-Fi"]
    Sched --> Eth["New socket pinned to Ethernet"]
    Sched --> Phone["New socket pinned to a phone tether"]
    Wifi --> Net(("Internet"))
    Eth --> Net
    Phone --> Net
    Probes["Probes and speed estimates<br/>every second"] -.-> Sched
```

The app's connection ends inside the userland stack. net-merge then opens a second connection to the real server from the chosen adapter and copies bytes between the two.

### Design trade-offs

- **End each TCP connection and re-dial it, instead of forwarding packets.** A server accepts one sender per connection, so this is the only way to use several links without a server of our own. The cost: one connection never gets faster than one link. Speed comes from many connections.
- **Refuse IPv6 when the adapters differ.** Apps prefer IPv6, so allowing it would send everything to the few adapters that have it. In `auto` mode new IPv6 connections are refused at the first packet and apps fall back to IPv4 at once. The cost: IPv6-only hosts are unreachable until every adapter has IPv6, or until the setting is changed.
- **No speed tests.** Weights come from the traffic that already flows. The cost: a link is measured only while it carries traffic, so an idle estimate can only recover up to half of the best link's speed.

- ON creates a virtual adapter `net-merge` (Wintun on Windows, a kernel TUN on Linux, a utun on macOS) and two `/1` routes per IP family that beat the default route
  without touching it. OFF deletes them. If the process dies the adapter and routes die with it, so a
  crash can't leave the machine without internet.
- Flows entering the TUN are terminated in a userland TCP/IP stack (tun2socks/gVisor) and re-dialed from
  a chosen adapter: the socket is bound to that adapter's source IP and forced out of it with
  `IP_UNICAST_IF` (Windows), `SO_BINDTOIFINDEX` (Linux) or `IP_BOUND_IF` (macOS, plus a scoped default route per adapter so the bound lookup still works), so it can never loop back into the TUN.
- The virtual adapter and the userland TCP stack use MTU 10752. This fits 10 KiB of payload
  plus room for TCP and IP headers per segment. A full 20 KiB relay write takes two segments.
  Larger MTUs also increase the buffer allocated for small incoming packets, including ACKs.
  The virtual packets stay on the machine. Physical links use their own MTUs. Use `-mtu 9000`
  to select the previous value.
- On Windows, the virtual TCP stack uses selective acknowledgements (SACK) with
  duplicate ACKs and retransmission timers for loss recovery. In the pinned gVisor,
  `detectLoss` in `tcp/rack.go` can flag later segments as lost when their send
  timestamps tie with an acknowledged segment. Such ties are common during bulk
  transfers on Windows. Disabling RACK also disables tail loss probes.
- The local Windows stack uses a 100 ms minimum retransmission timeout. Its
  initial timeout stays at one second if gVisor measures a zero-duration
  handshake, even with a lower minimum. Before sending a virtual SYN-ACK,
  we let the monotonic clock advance once. This costs a timer tick at setup
  (typically 0.5–1 ms on the test machine, potentially longer on other systems).
  Established transfers keep adaptive timeouts and exponential backoff.
  Host TCP settings stay unchanged. Recheck both the initial timeout and
  the RACK timestamp comparison when upgrading gVisor.
- Adapters are detected automatically and re-scanned every 3 s. Only real hardware with a default route
  is used (on Linux: interfaces backed by a device in sysfs, with a default route in any routing table; on macOS: `enN` interfaces and TetherKit's `fethN`, with a default route): tunnels, VPNs (Tailscale, WireGuard, ...), virtual switches and LAN-only adapters are skipped
  (`net-merge list` shows why).
- Each adapter and each address family is probed for real internet access. A tether with no data or a
  captive-portal Wi-Fi gets no flows; a recovered link rejoins within seconds.
- Automatic balancing sends flows to the adapter with the lowest (busy flows + 1) / weight,
  discounting TCP sockets with no data for two seconds. The scheduler counts idle sockets during
  its regular sampling pass and adjusts the count on close. Connecting sockets still count as busy.
  Weights update every second from smoothed throughput estimates, separately for IPv4 and IPv6
  (a link can be fast over native IPv6 and slow over translated IPv4). Idle low estimates
  recover up to half the best link's capacity, never to equal preference. For caps below the
  measurement threshold (0.4 Mbit/s), the cap itself supplies the scheduling estimate.
  A busy uncapped link can slow down much faster than the estimate decays. If two or more
  TCP transfers each move at least 8 KiB/s and the link falls below 40% of its estimate in
  the same direction for three seconds, the scheduler temporarily uses the observed rate.
  This requires at least an average share of busy flows to start. The normal weight floor
  returns when the rate reaches 60% of the estimate or fewer than two transfers
  are making that progress.
  When a healthy link and the fastest link each sustain at least 60% of their
  estimated throughput in the same direction for three seconds across multiple
  TCP transfers, weights can follow their speed ratio down to 0.05. This lets a
  stable 100/25 Mbit/s pair divide twenty parallel transfers 16/4. A single slow
  transfer or an idle link still gets the normal 0.5 floor.
  Address changes reset the affected family's estimate. Reconnection resets both families.
  Static weights retain least-open-flows scheduling. Existing flows
  stay pinned to their original adapter; no background speed tests are used.
- TCP dials share the remaining connection deadline among untried adapters. A stalled first
  attempt on two working links gets half the remaining time, and the second gets the rest.
  Adapters marked down or in cooldown only share the budget when no other link is available.
  A single eligible adapter keeps the full deadline subject to the per-dial timeout.
  When another adapter reaches the same destination after a timeout, the silent path
  remains available as a fallback but gets up to four seconds to recover.
- Phone hotspots (`internal/engine/phone.go`): a phone sharing its mobile data has no fan, and a radio
  that is woken by every probe, keep-alive and flow never rests. An iPhone hotspot is recognised by its
  address (Personal Hotspot always hands out an address in `172.20.10.0/28` with a /28 mask; both are
  checked, since `172.20.0.0/16` office networks can hand out `172.20.10.x` too) or its description
  (`iPhone USB`, `Apple Mobile Device Ethernet`, `ipheth`); `-phone` adds others. For those links, always:
  a healthy phone is probed every 2 minutes and incoming traffic can stand in for a routine check.
  A connect timeout queues a check even during that interval. Successful timeout-driven checks
  increase the minimum interval from 15 seconds up to 2 minutes. Idle upstream sockets use a
  2-minute TCP keep-alive instead of 30 s; and a new flow skips the phone when other links in its tier
  are measured, at least as fast as the phone for that address family (`peak`), and carry fewer than 3
  busy flows and less than 1 Mbit/s. A faster or unmeasured phone is scheduled as usual, so none of this
  costs speed; once the other links are busy, parallel downloads split exactly as before. Opt-in only
  (tray *Cool Down Phone*, saved in `settings.json` next to `limits.json`, or `-phone-cooling`):
  after 3 minutes above the cool rate the link is capped at `-phone-cool` until the load has been below
  it for a while (each second of rest pays back half a second of work, and the cap goes when half is
  paid back). The cap sits on top of the user's own limit: the lower one wins, and the saved one is
  never changed. The phone cannot report its temperature, so all of this limits load rather than
  measuring heat.
- IPv6 (`-ipv6 auto|on|off`, tray checkbox): IPv6 flows can only leave through adapters that have IPv6, and
  apps that prefer IPv6 (browsers, OBS, curl) would funnel everything onto them. In `auto` mode IPv6 is
  balanced only when every adapter has working IPv6; otherwise new IPv6 connections are refused at the SYN
  (UDP gets ICMP unreachable), apps fall back to IPv4 instantly, and IPv4 spreads over all adapters.
  Cost: IPv6-only hosts are unreachable while the adapters differ (untick the tray box or use `-ipv6 on`).

## Build

Needs Go (see `go.mod`) and, for the Windows installer, [Inno Setup 6](https://jrsoftware.org/isinfo.php).

```
go test ./...                       # uses loopback aliases as fake adapters; no second link needed
go build -o net-merge ./cmd/net-merge   # Linux, macOS (macOS needs the Xcode command line tools)
nix build                           # Linux, with Nix: result/bin/net-merge
scripts\build.ps1 -Version 0.1.0    # dist\: net-merge.exe, net-merge-tray.exe, installer, portable zip
```

`wintun.dll` is not in the repo: `scripts\fetch-wintun.ps1` downloads it and verifies its SHA-256 and its
WireGuard LLC signature. To run from source, put it next to the exe:

```
go build -o net-merge.exe .\cmd\net-merge
scripts\fetch-wintun.ps1 -OutDir .
```

Releases are built by GitHub Actions when a `vX.Y.Z` tag is pushed (`.github/workflows/release.yml`).
Add the version's section to `CHANGELOG.md` first: it becomes the release notes, and the release fails
without it (`scripts\release-notes.ps1 -Version X.Y.Z` previews them).
Layout: `cmd/net-merge` is the command line; `internal/engine` the scheduler, balancer, probes and
SOCKS5 front-end; `internal/nics` adapter discovery, counters and egress pinning; `internal/tun` the
system-wide front-end; `internal/tray` the tray icon; `internal/platform` privileges, single instance
and autostart. OS-specific code lives in `_windows.go` / `_linux.go` / `_darwin.go` files next to the shared code. The
Nix package and NixOS module are in `nix/`; after changing Go dependencies, update `vendorHash` in
`nix/package.nix` (`nix build` prints the new one).

Use `go test -run '^$' -bench Relay -benchtime=8192x ./internal/engine` for uncapped SOCKS
throughput with one and eight streams. For the TCP download leg through the tunnel, use
`go test -run '^$' -bench TUN -cpu 4 -benchtime=1024x -count 5 ./internal/tun`.
`BenchmarkTUNDownload` measures one path. `BenchmarkTUNHealthy` uses two loopback
addresses and verifies that both carry equal byte counts through one shared virtual
stack. The virtual TCP endpoints use fixed ports and a fixed dispatcher seed for
reproducible worker assignment. Compare `retransmits/MiB` alongside throughput on
the lossless link. The `segments/MiB` counter includes receiver acknowledgements.
On Windows, `go test -run TestWindowsTunnelTCPRecovery ./internal/tun` drops a data
segment during a bulk transfer, the only segment of a short transfer, and the
final segment after an acknowledged prefix. It checks the sender's timer and
verifies that the original payload arrives before the sender closes its write side.
Each iteration transfers 256 KiB. Neither benchmark changes routes or measures WAN speed.

Don't benchmark against speed.cloudflare.com repeatedly: it rate-limits the IP (HTTP 429) after a few
large downloads and the numbers become meaningless.
