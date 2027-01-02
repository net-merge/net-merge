# Changelog

What changed in each release. Each version's section becomes its GitHub release notes, so add the
entry here before pushing a version tag.

## [Unreleased]

### Added
- **Speeds in megabytes.** Tick *Speeds In MB/s* in the menu to see MB/s instead of Mbps in the menu, the
  hover text, *Show Speed* and the waybar module. It is off by default and remembered after a restart.
  Speed caps stay in Mbit/s. Thanks @La2o (#157).
- **Windows on Arm:** an Arm64 installer and portable zip. The install command picks the right one. The
  tray uses the standard Windows menu there. Thanks @kim-fung (#160).

### Changed
- **New connections follow the faster link more closely.** When two healthy links carry several downloads
  at different speeds, the faster one gets a matching share. A link that slows down gets fewer new
  connections, and its full share again as soon as it recovers. Thanks @MoncefAfif (#159).
- Picking a connection stays fast with thousands of idle connections open (#159).
- The virtual adapter's MTU is now 10752 instead of 9000, so a full block of downloaded data needs two
  packets instead of three. Your real adapters keep their settings (#159).

### Fixed
- If a link stops answering, a new connection leaves time to try another one, and the next connections go
  to the one that worked (#159).
- A reconnected adapter gets a fresh internet check, and late errors from its old connection no longer put
  it on hold (#159).
- Windows: a lost packet on the virtual adapter is sent again after about 100 ms instead of a second, and
  fast downloads no longer repeat packets that were not lost (#159).
- Windows: parallel downloads spend less time waiting between an app and net-merge (#165).
- A download counts towards its link's load until it ends, also when the app has finished sending its
  request, so the next download uses the other link. When several downloads on a link stall together, new
  connections go to a link that still moves data. Thanks @MoncefAfif (#165).
- Auto-Pause no longer counts an IPv6-only connection that the current IPv6 setting keeps net-merge from
  using (#166). Thanks @MoncefAfif.
- `-phone-cool` refuses speeds below 0.1 Mbit/s, which could stall transfers or leave them without a cap.
  Zero still turns it off. Thanks @Majkey25 (#163).

## [0.4.9] - 2027-01-02

### Added
- **A custom speed in each adapter's cap menu** (#156). *Custom...* asks for any speed in Mbit/s and caps
  that adapter at once; while it is in use the row shows it, for example *Custom (80 Mbit/s)...*. On Linux
  the row needs `zenity` or `kdialog`. Thanks @tuandtb0801 (#158).
- **An optional web dashboard** (#155). *Web Dashboard > Install Dashboard* in the tray menu adds a page
  with the live speed of each connection, the last two minutes and who provides each one. It only shows
  things, only your computer can open it, and it runs without net-merge's administrator rights. net-merge
  installs exactly one version of it and refuses any other file. Thanks @nitish-niraj for the idea.

### Changed
- **A new logo**, in the tray, the installer, the app menus and on the website. The tray icon is blue and
  purple while merging and gray while paused.

## [0.4.8] - 2026-12-27

### Changed
- **Windows: Show Speed is now readable text on the taskbar**, upload over download, left of the
  notification area, in place of the tiny second icon. The icon is still used where the text does not
  fit, such as a taskbar at the side of the screen.

### Fixed
- **Auto-Pause stays off after a restart** once you untick it. Thanks @tuandinh0801 (#151, #152).
- **Windows: an adapter could stay on "no internet" until you turned merging off and on**, if Windows
  was not ready when net-merge checked its settings, for example right after sign-in. The check is now
  repeated until it works. Thanks @animatorluffy (#144, #149).
- **Linux, GNOME: the open tray no longer slows the desktop.** Live speeds in the menu and tooltip made
  GNOME Shell reload the menu every second, so they are off there. Tick *Live Speeds In Menu* to get
  them back. Thanks @Abishek-V14 (#140, #141).
- An adapter without internet no longer upsets how traffic is shared between the working ones. Thanks
  @lvhaojie456 (#138).
- Internet Check with *Network's Own DNS* no longer marks a working connection as having no internet
  when its DNS server is a program on your computer, such as AdGuard Home or dnscrypt-proxy. Thanks
  @peteti-avinash (#146, #147).
- Internet Check with *Microsoft + Apple*, or with only IPv4 DNS servers of your own, no longer checks
  IPv6 against the Cloudflare and Google addresses you chose it to avoid (#146).
- IPv6-only adapters show their real state in the tray instead of `-`. Thanks @tuandinh0801 (#145, #150).
- Windows: switching high contrast or a screen reader on or off while you click the tray icon is safe
  now (#145).
- `-weight` refuses `NaN` and `Inf`, and `-phone-cool` refuses `NaN`. Thanks @Branson404 (#139).
- Windows 11 menu (#143): Alt+F4 closes it properly, so the next click on the icon opens it again. A
  submenu closes when its connection disappears, and stays beside its row when the menu grows. Two rare
  crashes while drawing text are fixed.

## [0.4.7] - 2026-12-22

### Added
- The tray menu in Simplified Chinese, Traditional Chinese, Japanese, French, German and Spanish,
  with a *Language* submenu that switches at once. It follows the system language until you pick
  one. The command line and the log stay in English. Thanks @Ruthlessa (#135).
- The Windows installer has a *Check for updates* tick box next to *Show ISP names*, and
  `net-merge update-check on|off` sets it from a terminal.

### Fixed
- After you change Internet Check or an adapter gets a new address, a late result from the old
  check can no longer mark the connection up or down. Thanks @La2o (#132).
- When you change or remove an adapter's speed limit, transfers waiting for the old limit now
  pick up the change right away. Thanks @La2o (#133).
- The installer's privacy page lists the addresses the 0.4.6 *Internet Check* choices connect to.

## [0.4.6] - 2026-12-15

### Added
- **Internet Check, for networks that block `1.1.1.1` and `8.8.8.8`** (#128, #130). There, working
  connections showed "no internet" and got no traffic. The tray's new *Internet Check* menu can check with
  Microsoft and Apple addresses, AliDNS (works in mainland China), each connection's own DNS server from
  its router, ISP or phone, or DNS servers you choose with `net-merge internet-check 223.5.5.5`.

### Fixed
- **SOCKS5 refusals arrive on Windows.** When the proxy refused a request (an unsupported command such as
  UDP ASSOCIATE, an unknown address type, or a destination it could not reach), it closed the connection with
  part of the request still unread. That sends a reset, and Windows then dropped the refusal before the client
  read it, so the client saw "connection forcibly closed" instead of the reason. The proxy now ends its side
  first and reads what the client still sends, including data sent right after the request, before closing.
- **A speed limit picked from the menu lands on the adapter you clicked.** If an adapter was unplugged
  while the menu was open, the rows moved up and the limit could go to the adapter below it (#126).
- **Windows: `net-merge on` and `off` no longer report "did not take effect" by mistake.** The status
  file could not be replaced while something was reading it, and that update was lost (#127).
- A data race in Game Mode's UDP tracking, found by the race detector (#124).

### Security
- **Windows: the crash note for weak host settings can no longer be pointed at another file.** It lives in
  the Temp folder and is written with admin rights, so a program running as you could have planted a link
  there and had net-merge overwrite the file it points to (#123).
- **A speed limit request from another local user is held to the same range as `net-merge limit`.** A
  crafted request could set a limit the menu showed but that did nothing, or that vanished on restart (#125).
  The smallest limit is now 0.1 Mbit/s: a tinier one stalled the adapter for hours or did nothing at all.

## [0.4.5] - 2026-12-10

### Changed
- **Provider names come from net-merge's own lookup.** The tray asks
  [isp-api.net-merge.org](https://github.com/net-merge/isp-api), which is open source, keeps no logs and
  stores no addresses, instead of `ipwho.is` and `ipinfo.io`. Nothing else is asked. Requests to it pass
  through Cloudflare.

### Fixed
- **Windows: the tray menu stays open when you open it from the hidden-icons area** (the ^ button). That
  panel took the focus back just after the menu opened, so the menu closed itself (#114).

### Security
- **Windows: Start at sign-in no longer passes its task through the Temp folder.** Another program running
  as you could have swapped the file before Windows read it with admin rights. It is written next to
  net-merge now.
- **Windows: the adapter settings net-merge restores after a crash are checked** before they are given to
  `netsh`, so a changed file in the Temp folder cannot pass anything else to it.

## [0.4.4] - 2026-12-10

### Fixed
- **Memory and CPU no longer climb over hours of merging.** Since 0.4.2, a connection the app had
  finished with stayed open for good when the server neither answered nor closed it, and over hours
  these piled up to gigabytes of memory. Such a connection now ends 60 seconds after the last data,
  as before 0.4.2, while a download the app is still reading keeps going (#119).
- **An adapter that is unplugged and plugged back in is used again.** It can come back under a new
  interface number while an old connection still holds it, and net-merge kept sending new
  connections to the old number. Thanks @RubberDuck-OpenSourceTeam (#117).
- **Nix: the flake builds again.** Its Go module hash was not updated with 0.4.3's dependency
  update, so building 0.4.3 with Nix failed.

## [0.4.3] - 2026-12-08

### Fixed
- **Windows: the "open TUN" error no longer blames `wintun.dll`.** net-merge checks the DLL before this
  step, so the error now says Windows could not create the virtual adapter and points to the fix.
- **Windows: merging works again after a PC optimizer turned off the Network Setup Service.** Windows
  needs that service to set up net-merge's virtual adapter, so net-merge now sets it back to its
  Windows default (manual) when it finds it disabled, instead of failing with "open TUN" (#90).
- **Windows: a setting for the plain tray menu.** Some remote desktop and streaming tools close the
  Windows 11 style menu as soon as it opens (#114). `"plain_menu": true` in `settings.json` opens the
  plain Windows menu instead (see Troubleshooting), and `net-merge.log` now says why the menu closed when
  it closes within a second of opening.

### Security
- **Built with Go 1.27.4 and `golang.org/x/net` 0.62.0**, which fix the HTTP/2, TLS and certificate
  advisories reported in #116. `govulncheck` finds none left.

## [0.4.2] - 2026-11-28

### Fixed
- **A download no longer stops after a minute** when the app has finished sending its request and
  closed its side of the connection, as `nc` and some download tools do.

## [0.4.1] - 2026-11-28

### Fixed
- **Speed limits and *Cool Down Phone* hold again under load.** A capped link's speed estimate crept
  back up, so it got a third of the new connections and each of them crawled.
- **IPv6 that stops working on a busy connection is noticed.** Heavy IPv4 traffic no longer vouches
  for IPv6 once an IPv6 connection there has timed out too.
- **An iPhone hotspot that loses its signal mid-download is noticed within seconds**, not minutes.
- **Game Mode keeps a game on its connection.** A game reaching a new server or player mid-match
  stays on the connection it plays on, instead of being moved to another one.
- **Provider names show up even when the tray starts before the internet does.** A failed lookup
  is tried again after a minute, then less often.
- **A damaged tray settings file no longer locks the tick boxes.** It reads as the defaults, and the
  next change sets it aside as `tray-preferences.json.broken` instead of showing an error.
- **Ticking *Show ISP names* again in the Windows installer turns the names back on.**
- **An iPhone hotspot joined over Wi-Fi shows the phone icon.**
- An app that keeps calling a server that is down no longer keeps waking an iPhone hotspot with
  checks.

## [0.4.0] - 2026-11-27

### Added
- **A new tray menu on Windows** that looks like Windows 11's own: acrylic, rounded corners, Fluent
  icons, light and dark. With a screen reader or high contrast on, the plain Windows menu is shown
  instead. Thanks @misal1337 (#92).
- **Icons on every menu row**, on Windows, macOS and Linux. Each adapter shows what it is: Wi-Fi,
  Ethernet, phone or other. Thanks @xAlokyx (#87).
- **Show Speed** on Windows and macOS: `↓79 ↑7.0` in Mbps beside the icon. All connections while
  merging, your default one while paused. On Windows it is a second small icon; drag it out from under
  the `^` arrow to keep it in view.
- **Provider names** beside each connection (`Wi-Fi · Airtel`). The tray asks `ipwho.is`, or `ipinfo.io`
  if that fails, which sees that connection's public IP address. On by default: untick *Show ISP Names*,
  untick it in the Windows installer, or run `net-merge isp-names off`.
- **Your own names for adapters:** `net-merge alias <adapter> [name]`. Thanks @xAlokyx (#87).
- **Game Mode** (off by default): while a connection carries a game or a call, new connections go over
  your other ones. Thanks @Xrc375 (#86).
- **iPhone hotspots rest more, at no cost in speed:** fewer checks and keep-alives, and small connections
  go to your other link when it is at least as fast. *Cool Down Phone* (off by default) also holds a
  hard-working phone to 20 Mbit/s until it has had a rest. Thanks @La2o (#82).
- **Check For Updates** (on by default): the version line says *(Update Available)* and opens
  [net-merge.org/changelog](https://net-merge.org/changelog).
- **A waybar module** for Sway and Hyprland: `net-merge status -waybar` (see Troubleshooting in the README).
- The Windows installer shows a privacy page first.

### Changed
- **A shorter tray menu.** Rows show just the name and speeds, with *max 20* or *cooling 20* when
  capped. The tick boxes have short names; hover one to read what it does. `net-merge status` still
  shows how many connections each adapter carries.

### Fixed
- **Merging no longer gets stuck on one connection** after a lopsided start. Thanks @misal1337 (#93).
- **A full connection is no longer treated as offline.** A busy link could answer the internet check too
  late, get no new connections, and merging could pause by itself, cutting open downloads (#81).
- **Running the install command again now updates** on dnf, yum and apk too.

## [0.3.7] - 2026-11-09

### Fixed
- **`net-merge limit` on Windows no longer fails now and then with "Access is denied".** The running
  instance could not save the new cap while the command was reading the saved caps to see it applied.

## [0.3.6] - 2026-10-28

### Added
- **Speed limits per connection** from the tray menu: click a connection and pick 1, 2, 5, 10, 20, 50 or
  100 Mbit/s (or *Unlimited*). The cap covers that connection's downloads and uploads across all of its
  flows and takes effect immediately; the choice is saved and applied again after a restart (on macOS
  it is kept under `/Library/Application Support`, so it survives a reboot too). From a
  terminal, `net-merge limit <adapter> <Mbit/s>` sets any other speed, and `net-merge limit` lists the
  saved caps. Only traffic net-merge relays is capped, so an app bound directly to an adapter is not
  affected.

### Changed
- **net-merge has a new home: [github.com/net-merge/net-merge](https://github.com/net-merge/net-merge).**
  Old links, the install commands and Homebrew keep working. New Homebrew installs use
  `brew install net-merge/tap/net-merge`. If your Linux update fails with "404 Not Found" for
  `rohit267.github.io`, see *Troubleshooting* in the README.

### Fixed
- **A fast link no longer gets skipped because it holds many idle connections** (chat apps and browsers
  keep some open). New connections now go by how busy each link really is. Speed estimates are smoothed,
  so one burst doesn't flip which link is preferred, and they start over when an adapter gets a new
  address. Thanks to @vwidmer (#48).
- **The built-in SOCKS5 proxy checks a request before it reads it.** A request with a non-zero reserved
  byte is now dropped, and a command other than CONNECT gets its "not supported" answer straight away.
  Thanks to @b0r1ssh (#61).

## [0.3.5] - 2026-10-24

### Changed
- **The Linux repositories have a new address: `pkg.net-merge.org`.** This update moves your apt, dnf,
  zypper, apk or pacman setup to it by itself, so there is nothing to do. New installs use it from the
  start. net-merge also has a website now: [net-merge.org](https://net-merge.org).

## [0.3.4] - 2026-10-23

### Added
- **The tray menu shows the version** you are running (like `v0.3.3`), on the line above *Quit*, so a
  bug report has it without opening a terminal. It also asks GitHub for the newest release, at start and
  then every 6 hours, and turns into *Update to v0.3.4* when there is one; click it to open the release
  page.

### Fixed
- **net-merge no longer fails to turn on when another app already uses its address** (#43). The
  adapter used to always take `198.18.0.1`, which VPN and proxy apps such as Clash, sing-box and v2rayN
  often use as well. It now picks a free range at start.
- **Turning on is more reliable on Windows.** net-merge now waits for its adapter to appear before giving
  it an address, and tries again if the first attempt fails.
- **Errors in the tray now show the reason.** The menu has room for only the start of an error, and that
  used to be taken up by the command that failed, so the reason never showed (#43).

## [0.3.3] - 2026-10-20

### Added
- **Start at sign-in from the tray menu** on Windows, macOS and Linux (#28): tick *Start at sign-in*. It
  does what `net-merge autostart on` does, without a terminal. On a Mac it needs `sudo net-merge install` once,
  as before.

### Fixed
- **Windows: fewer antivirus false positives.** `net-merge.exe` and `net-merge-tray.exe` now carry a
  name, version, icon and manifest. Bare unsigned Go programs are what antivirus machine-learning models
  flag (Microsoft Defender's `Trojan:Win32/Wacatac.B!ml` on VirusTotal).

## [0.3.2] - 2026-10-19

### Fixed
- **Windows: no more PowerShell window flashing when a new adapter connects** (#10). The adapter capability
  check now hides its PowerShell window, the way the other helper commands in `internal/tun` already did.

## [0.3.1] - 2026-10-19

### Added
- **One-line install.** `curl -fsSL https://raw.githubusercontent.com/rohit267/net-merge/main/install.sh | sh` on
  macOS and Linux (it uses Homebrew, apt, dnf, zypper, apk or pacman when it can, the release tarball
  otherwise, and starts the tray), and `irm https://raw.githubusercontent.com/rohit267/net-merge/main/install.ps1 | iex`
  in PowerShell on Windows.
- Releases also carry the downloads under names without the version (`net-merge-setup.exe`,
  `net-merge-macos-universal.tar.gz`, `net-merge-linux-$(uname -m).tar.gz`), so
  `releases/latest/download/...` links always give the newest one.
- **One-line uninstall** on macOS and Linux: `curl -fsSL https://raw.githubusercontent.com/rohit267/net-merge/main/install.sh | sh -s -- uninstall`
  stops net-merge and removes it the way it was installed, with its repository and key. The README has the
  Windows line and every manual way.

### Fixed
- **macOS: the wired Ethernet disappeared when an Android phone was connected through TetherKit** (#20).
  When the phone became the primary connection, macOS could not add its own route for the Ethernet next
  to net-merge's, and net-merge then removed its route, leaving the Ethernet with none until the cable was
  plugged in again. net-merge now leaves that route to macOS.
- **Windows: turning on merging could stop all internet, with every adapter showing "no internet"**
  (#10). On an adapter with *weak host send* or *forwarding* turned on, which Mobile Hotspot, Internet
  Connection Sharing, Hyper-V and some VPNs do, Windows ignores the adapter a connection is pinned to, so
  net-merge's own connections went back into its virtual adapter. While merging, net-merge now turns those
  two settings off on the adapters it uses and puts them back afterwards (sharing that connection pauses
  meanwhile). It also re-applies its virtual adapter's address when Windows drops it right after start.
- `sudo net-merge install` refused on Macs where `/usr/local/bin` is writable by your user (Intel Macs
  with Homebrew). It now puts its root-owned copy in `/opt/net-merge/bin` there, and links `net-merge` into
  `/usr/local/bin`.

## [0.3.0] - 2026-10-17

### Added
- **net-merge as a normal package on every Linux distribution.** Releases now include a `.deb`, `.rpm`,
  `.apk` (Alpine) and Arch package for every CPU: x86-64, ARM64, ARMv7, ARMv6 (Raspberry Pi), x86 32-bit,
  RISC-V, PowerPC (ppc64le), s390x and LoongArch, plus a tarball for each. They are also published as signed
  repositories on GitHub Pages, so `sudo apt install net-merge`, `sudo dnf install net-merge`,
  `sudo zypper install net-merge`, `sudo apk add net-merge` and `sudo pacman -S net-merge` work after a
  one-time setup. The packages give net-merge its network rights themselves, and add an app-menu entry,
  icons and AppStream information.
- **Pauses by itself when only one connection works, and resumes when two do.** With fewer than two
  connections that reach the internet there is nothing to merge, so the tray pauses merging ("Paused: one
  connection") and starts it again when a second connection works. Pausing or starting by hand always wins,
  and it waits for things to settle first: 10 seconds with nothing moving (2 minutes if a download or
  upload is still going) before pausing, 3 seconds before resuming, and at least 30 seconds between
  automatic switches.
  Untick *Pause when there is only one connection* in the tray menu, or run `net-merge tray -auto-pause=false`.

### Changed
- On macOS, pausing and resuming no longer removes and recreates the virtual adapter, so it no longer
  drops a TetherKit (Android) link. Starting and quitting still do.
- New connections no longer wait while the once-a-second adapter speed reading runs (thanks @b0r1ssh).

## [0.2.0] - 2026-10-16

### Added
- **Downloads for macOS and Linux.** Each release now also has `net-merge-X.Y.Z-macos-universal.tar.gz`
  (Apple Silicon and Intel) and `net-merge-X.Y.Z-linux-x86_64.tar.gz` / `-linux-aarch64.tar.gz`. The steps
  to run them are in the README.
- **macOS support** (Apple Silicon and Intel). System-wide mode, the menu-bar tray, the SOCKS5 proxy, live
  per-adapter speeds and start at login (a LaunchAgent) all work. The TUN is a utun, flows are pinned with
  `IP_BOUND_IF` plus a scoped default route per adapter, and adapters come from the routing table. iPhone
  hotspot over USB works as is; Android USB tethering needs the TetherKit app. `sudo net-merge install`
  sets up a passwordless rule for `net-merge tray`.
- **Linux support**, including NixOS. System-wide mode, the tray icon (any desktop with
  StatusNotifierItem support: KDE, GNOME with the AppIndicator extension, XFCE, Cinnamon, ...), the
  SOCKS5 proxy, live per-adapter speeds and autostart (XDG autostart entry) all work. The TUN and
  its routes are set up over netlink, flows are pinned with `SO_BINDTOIFINDEX`, and adapters are
  detected from sysfs and the routing tables. Needs root or `CAP_NET_ADMIN` (`setcap`).
- **Nix flake** with a package and a NixOS module: `programs.net-merge.enable` installs a capability
  wrapper so the tray runs without root, and `programs.net-merge.autostart` starts it in every
  graphical session.

### Changed
- Clicking the tray icon no longer turns merging on or off (it was easy to hit by accident). Open the
  menu (right-click) and choose *Pause merging* / *Start merging*.
- The source is split into packages: `cmd/net-merge` (the command) and `internal/...` (engine, nics,
  tun, tray, platform, state, icon, logx). Build with `go build ./cmd/net-merge`.

## [0.1.1] - 2026-10-14

### Added
- **Speeds on hover.** Hovering the tray icon shows each adapter's download/upload speed and a Total
  line. The numbers come from Windows' own adapter counters, so every app counts, including apps that
  bypass net-merge (qBittorrent binds to adapters directly), and they show while paused too.
- **Real speeds in the menu.** The right-click menu shows each adapter's speed, how many connections
  net-merge put on it, and whether it has IPv6.
- `net-merge status` shows each adapter's total traffic ("link") next to the part net-merge relayed.
- `-mtu` flag to change the virtual adapter's MTU (default 9000).
- `-pprof` flag to serve Go's profiler on a localhost address, for diagnosing CPU use.
- README: screenshots, features and how to use.

### Changed
- **About 3x less CPU.** The virtual adapter now runs at MTU 9000 instead of 1500, so about 5x fewer
  packets go through the userland network stack. Measured on the same machine and links: 0.54 → 0.18
  CPU cores per 100 Mbit/s.
- Tray wording: **Merging** / **Paused**, and *Pause merging* / *Start merging* in the menu (was ON/OFF
  and *Turn on* / *Turn off*).
- Idle UDP sessions end after 30 seconds instead of 60, which means fewer sockets and less memory with
  torrent clients.
- Quieter log: torrent traffic no longer writes a warning for every dropped packet.

### Fixed
- **Tray icon missing after sign-in.** With "start at sign-in" on, the tray could start before the
  taskbar existed and stay invisible and inactive. It now waits for the taskbar, and the sign-in task
  retries if the tray fails to start. If you enabled autostart in 0.1.0, install 0.1.1 with the option
  ticked to update it.
- UDP datagrams larger than 1500 bytes going through the virtual adapter were silently dropped.
- Tooltip cut off after "Ethernet 4 ↓": Windows 11 shows only 64 characters of a tray tooltip, so the
  text now fits that limit.
- A garbled "…" appeared when long tooltip text was shortened.
- Errors from the tray library were not written to the log in the windowless build.

## [0.1.0] - 2026-10-13

First release.

### Added
- System-wide per-connection balancing: every new TCP and UDP connection, IPv4 and IPv6, is pinned to
  one adapter, so parallel connections use Wi-Fi, Ethernet and phone/USB tethers at the same time.
- Tray app: left-click turns it on or off, right-click shows per-adapter speeds, optional start at
  sign-in without a UAC prompt.
- Automatic adapter detection: real hardware with a default gateway is used, while VPN and virtual adapters
  (Tailscale, WireGuard, Hyper-V, WSL) are skipped; `net-merge list` shows why.
- Per-adapter internet checks: a link without internet gets no connections until it recovers.
- Connections are spread by each adapter's measured speed, separately for IPv4 and IPv6.
- IPv6 policy (`-ipv6 auto|on|off`): when only some adapters have IPv6, apps are steered to IPv4 so
  every adapter stays in use.
- Crash-safe: the virtual adapter and its routes disappear with the process.
- Command line: `on`, `off`, `quit`, `status`, `list`, `autostart`, `cleanup`, plus a SOCKS5 mode
  that needs no admin.
- Installer and portable zip.
