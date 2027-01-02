<p align="center">
  <img src="docs/icon.png" width="128" alt="net-merge icon">
</p>

<h1 align="center">net-merge</h1>

<p align="center">
  <strong>Use all your internet connections at the same time.</strong><br>
  Combine Wi-Fi, Ethernet and phone hotspots, so downloads, games and browsers get the speed of every connection added up.
</p>

<p align="center">
  <a href="https://net-merge.org">Website</a> ·
  <a href="https://github.com/net-merge/net-merge/releases/latest">Download</a> ·
  <a href="#android">Android</a> ·
  <a href="#install">Install</a> ·
  <a href="#add-a-second-connection">Add a second connection</a> ·
  <a href="#troubleshooting">Troubleshooting</a> ·
  <a href="docs/DEVELOPING.md">How it works</a>
</p>

<p align="center">
  <a href="https://github.com/net-merge/net-merge/actions/workflows/ci.yml"><img src="https://github.com/net-merge/net-merge/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/net-merge/net-merge/releases"><img src="https://img.shields.io/github/v/release/net-merge/net-merge" alt="Latest release"></a>
  <a href="https://github.com/net-merge/net-merge/releases"><img src="https://img.shields.io/github/downloads/net-merge/net-merge/total" alt="Downloads"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/net-merge/net-merge" alt="MIT license"></a>
  <img src="https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux%20%7C%20Android-blue" alt="Windows, macOS, Linux and Android">
  <a href="https://ko-fi.com/champdev"><img src="https://img.shields.io/badge/Ko--fi-champdev-FF5E5B?logo=kofi&logoColor=white" alt="Support on Ko-fi"></a>
</p>

<p align="center">
  <a href="https://trendshift.io/repositories/301802?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-301802" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/301802/daily?language=Go" alt="rohit267%2Fnet-merge | Trendshift" width="250" height="55"/></a>
  <a href="https://trendshift.io/repositories/301802?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-301802" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/301802/weekly?language=Go" alt="rohit267%2Fnet-merge | Trendshift" width="250" height="55"/></a>
</p>

<p align="center">
  <img src="docs/demo.gif" width="600" alt="Speed test on a Mac with Wi-Fi and an Android phone: the net-merge menu shows both connections carrying traffic, and the download reaches about 326 Mbit/s">
  <br>
  <sub>A Mac with Wi-Fi + an Android phone. The menu shows both connections working at once. <a href="docs/demo.mp4">Watch the full 45-second video.</a></sub>
</p>

net-merge uses all your network adapters together. It works on **Windows, macOS and Linux**. It is free.
There is no account, no server and no VPN.

A real test with Wi-Fi + an Android USB tether + an iPhone hotspot, 9 downloads at once:
**232-303 Mbit/s**. The fastest connection alone gave about 121 Mbit/s.

| Windows: hover the icon | Windows: the menu | macOS: the menu bar |
|---|---|---|
| ![Tooltip: Merging, speed of each adapter and the total](docs/tray-tooltip.png) | ![Menu: the total, each adapter with its provider and speed, tick boxes with icons, Pause Merging, version, Quit](docs/tray-menu.png) | ![macOS menu bar with the speed beside the icon, and the menu: Wi-Fi with its provider, tick boxes with icons, Start Merging, version, Quit](docs/tray-menu-macos.png) |

## Adapter icons and names

The tray menu shows a Wi-Fi, Ethernet, phone/USB tether or generic icon beside each adapter.
**Show ISP Names** is on by default. The tray asks [isp-api.net-merge.org](https://github.com/net-merge/isp-api), net-merge's own open-source lookup that keeps no logs, through each adapter; it sees that adapter's public IP. The ISP name is cached until the adapter disappears or its address changes. No logos are downloaded. Untick it to stop the lookups; untick and tick it to retry a failed one. The Windows installer asks too (silent install: `/MERGETASKS=!ispnames`), and `net-merge isp-names off` does the same from a terminal (on a Mac, with `sudo`).

Give an adapter a display name with `net-merge alias "Ethernet 5" "Home connection"`.
Remove it with `net-merge alias "Ethernet 5"`. The name appears in the tray, `status` and `list`;
the Windows/macOS/Linux interface name and connection balancing stay the same. Add `-state-dir <dir>`
before the adapter name if you run net-merge with a custom state directory.

## How it helps

net-merge gives every new connection to one of your links. When an app opens many connections, they
spread over all your links.

- **Good for:** Steam and game downloads, browsers, system updates, cloud uploads (Google Drive),
  download managers like IDM, torrents.
- **Not for:** one single connection. One connection always uses one link, so one big file from one
  connection does not get faster. Browsers can split a download into several connections; see the tip
  under [Use it](#use-it).
- **Works for every app**, TCP and UDP, IPv4 and IPv6. You do not set up a proxy.
- **Smart:** faster links get more connections. A link with no internet gets none until it works again.
- **Safe:** if net-merge crashes, your internet keeps working.
- **Light:** about 0.18 CPU cores per 100 Mbit/s.
- **Easy on your phone:** an iPhone hotspot's radio gets to rest more, at no cost in speed. See
  [Use it](#use-it).

## Install

**macOS and Linux**: paste this into a terminal.

```
curl -fsSL https://raw.githubusercontent.com/net-merge/net-merge/main/install.sh | sh
```

**Windows**: paste this into PowerShell.

```
irm https://raw.githubusercontent.com/net-merge/net-merge/main/install.ps1 | iex
```

Antivirus blocked it? Download [net-merge-setup.exe](https://github.com/net-merge/net-merge/releases/latest/download/net-merge-setup.exe)
and double-click it instead.

That's it: net-merge is installed and its icon appears in the menu bar or tray. On Linux the script
uses your package manager (apt, dnf, zypper, apk or pacman) and on macOS Homebrew when you have it, so
net-merge updates with the rest of your system. To start it at sign-in, tick *Start at Sign-In* in its menu.

**Android**: see [Android](#android) below.

> **Want to choose the connection for each app?** [RoutEngine](https://routengine.net/?utm_source=net-merge&utm_medium=readme-callout) is the
> upgraded commercial version of net-merge, for Windows, macOS and Linux. Pick an adapter per app, add a fallback, and set a speed
> limit or data cap per app. Free for personal use, Pro for work.

<details>
<summary><strong>Rather type the commands yourself?</strong> One block per system, each ready to paste.</summary>
<br>

**Homebrew** (macOS):

```
brew install net-merge/tap/net-merge && sudo "$(brew --prefix)/bin/net-merge" install && net-merge tray
```

**macOS without Homebrew**:

```
curl -fsSL https://github.com/net-merge/net-merge/releases/latest/download/net-merge-macos-universal.tar.gz | tar -xz -C /tmp net-merge && sudo /tmp/net-merge install && net-merge tray
```

**Debian, Ubuntu, Linux Mint, Pop!_OS, Raspberry Pi OS** (apt):

```
curl -fsSL https://pkg.net-merge.org/apt/key.gpg | sudo tee /usr/share/keyrings/net-merge.gpg >/dev/null
echo "deb [signed-by=/usr/share/keyrings/net-merge.gpg] https://pkg.net-merge.org/apt stable main" | sudo tee /etc/apt/sources.list.d/net-merge.list
sudo apt update && sudo apt install -y net-merge
```

**Fedora, RHEL, Rocky, Alma** (dnf):

```
sudo curl -fsSL -o /etc/yum.repos.d/net-merge.repo https://pkg.net-merge.org/rpm/net-merge.repo && sudo dnf install -y net-merge
```

**openSUSE** (zypper):

```
sudo zypper addrepo https://pkg.net-merge.org/rpm/net-merge.repo && sudo zypper --gpg-auto-import-keys install -y net-merge
```

**Arch, Manjaro, EndeavourOS** (pacman):

```
curl -fsSL https://pkg.net-merge.org/apt/key.asc | sudo pacman-key --add - && sudo pacman-key --lsign-key 0168C7AB77721656904811AE904F61E7F4F1C2A1
printf '\n[net-merge]\nSigLevel = Required\nServer = https://pkg.net-merge.org/arch/$arch\n' | sudo tee -a /etc/pacman.conf
sudo pacman -Sy --noconfirm net-merge
```

**Alpine** (apk):

```
sudo wget -O /etc/apk/keys/net-merge.rsa.pub https://pkg.net-merge.org/apk/net-merge.rsa.pub
echo https://pkg.net-merge.org/apk | sudo tee -a /etc/apk/repositories && sudo apk add net-merge
```

**Homebrew** (Linux):

```
brew install net-merge/tap/net-merge && sudo setcap cap_net_admin,cap_net_raw+ep "$(readlink -f "$(brew --prefix)/bin/net-merge")"
```

**Any other Linux** (any CPU):

```
curl -fsSL https://github.com/net-merge/net-merge/releases/latest/download/net-merge-linux-$(uname -m).tar.gz | tar -xz -C /tmp net-merge && sudo install -m 755 /tmp/net-merge /usr/local/bin/ && sudo setcap cap_net_admin,cap_net_raw+ep /usr/local/bin/net-merge
```

**Windows by hand**: download [net-merge-setup.exe](https://github.com/net-merge/net-merge/releases/latest/download/net-merge-setup.exe)
and run it. Windows may warn because the app is not signed yet: click *More info*, then *Run anyway*.
There is also a [portable zip](https://github.com/net-merge/net-merge/releases/latest/download/net-merge-portable.zip).
On an Arm64 PC take the [Arm64 installer](https://github.com/net-merge/net-merge/releases/latest/download/net-merge-setup-arm64.exe)
or [Arm64 portable zip](https://github.com/net-merge/net-merge/releases/latest/download/net-merge-portable-arm64.zip)
(in releases after 0.4.9).

Then start it with `net-merge tray` (Linux, macOS) or from the Start menu (Windows).
</details>

<details>
<summary><strong>Good to know</strong></summary>
<br>

- **Which CPUs:** x86-64, ARM64 and Apple Silicon, ARMv7, ARMv6 (Raspberry Pi), x86 32-bit, RISC-V,
  PowerPC (ppc64le), s390x and LoongArch.
- **No password prompts:** the Linux packages give net-merge the network rights it needs (`setcap`), and on
  macOS `net-merge install` adds one rule so that only `net-merge tray` can run as root without a password.
- **Linux tray icon:** needs a desktop with StatusNotifierItem support: KDE, XFCE, Cinnamon, LXQt, Budgie,
  or GNOME with the *AppIndicator and KStatusNotifierItem Support* extension (Ubuntu already has it).
- **Firewall:** if it blocks unknown traffic, trust the `net-merge` interface
  (for example `firewall-cmd --zone=trusted --add-interface=net-merge`).
- **Signed repositories:** apt, dnf, zypper and pacman use the key in
  [`packaging/apt-signing-key.asc`](packaging/apt-signing-key.asc), fingerprint
  `0168 C7AB 7772 1656 9048 11AE 904F 61E7 F4F1 C2A1`.
</details>

## Android

net-merge for Android uses Wi-Fi and mobile data at the same time. No root, no account, no server. It is
new (beta).

1. On your phone, download
   [net-merge-android.apk](https://github.com/net-merge/android/releases/latest/download/net-merge-android.apk).
2. Open it and install it. If Android asks, allow your browser or file manager to install apps.
3. Open **net-merge**, tap the power button and tap **OK** on the VPN prompt.
4. Optional: add the **net-merge** tile to Quick Settings to turn it on and off with one tap.

It needs Android 8.0 or newer.

- **Faster:** apps that open many connections at once, like web pages, torrents, cloud backups and download
  managers (ADM with several parts).

**Limitations**

- **One connection stays on one network.** A Play Store download, a single browser download and one video
  mostly use one connection, so they don't get faster. We measured a 1 GB Play Store download: all of it went
  over one connection. Splitting one connection over two networks needs a server in the middle, and net-merge
  doesn't use one.
- **Mobile data stays on** while net-merge runs, so keep an eye on your data plan.
- **One VPN at a time:** Android lets only one VPN app run, so net-merge can't run next to another VPN.
- **Problems?** [Open an issue](https://github.com/net-merge/net-merge/issues/new/choose) and pick *Android*.
  The code is in [net-merge/android](https://github.com/net-merge/android).

## Uninstall

**macOS and Linux**: paste this into a terminal. It stops net-merge and removes it the way it was
installed (Homebrew, apt, dnf, zypper, apk, pacman or the download), with its repository and key.

```
curl -fsSL https://raw.githubusercontent.com/net-merge/net-merge/main/install.sh | sh -s -- uninstall
```

**Windows**: paste this into PowerShell, or use *Settings > Apps > Installed apps > net-merge > Uninstall*.

```
& "$env:ProgramFiles\net-merge\net-merge.exe" quit; Start-Process "$env:ProgramFiles\net-merge\unins000.exe" '/SILENT' -Verb RunAs -Wait
```

Your network goes back to normal as soon as net-merge stops: it removes its virtual adapter and routes
when it quits, and even after a crash.

<details>
<summary><strong>Rather type the commands yourself?</strong> One block per way you installed it.</summary>
<br>

Each block first stops the tray and turns off start at sign-in, then removes net-merge.

**Homebrew** (macOS):

```
net-merge quit; net-merge autostart off; sudo net-merge uninstall; brew uninstall net-merge && brew untap net-merge/tap
```

**macOS without Homebrew**:

```
net-merge quit; net-merge autostart off; sudo net-merge uninstall
```

**Debian, Ubuntu, Linux Mint, Pop!_OS, Raspberry Pi OS** (apt):

```
net-merge quit; net-merge autostart off; sudo apt remove -y net-merge && sudo rm -f /etc/apt/sources.list.d/net-merge.list /usr/share/keyrings/net-merge.gpg
```

**Fedora, RHEL, Rocky, Alma** (dnf):

```
net-merge quit; net-merge autostart off; sudo dnf remove -y net-merge && sudo rm -f /etc/yum.repos.d/net-merge.repo
```

**openSUSE** (zypper):

```
net-merge quit; net-merge autostart off; sudo zypper remove -y net-merge && sudo zypper removerepo net-merge
```

**Arch, Manjaro, EndeavourOS** (pacman):

```
net-merge quit; net-merge autostart off; sudo pacman -R --noconfirm net-merge && sudo sed -i '/^\[net-merge\]$/,/^Server = .*net-merge/d' /etc/pacman.conf && sudo pacman-key --delete 0168C7AB77721656904811AE904F61E7F4F1C2A1
```

**Alpine** (apk):

```
net-merge quit; net-merge autostart off; sudo apk del net-merge && sudo sed -i -e '\#pkg.net-merge.org/apk#d' -e '\#rohit267.github.io/net-merge/apk#d' /etc/apk/repositories && sudo rm -f /etc/apk/keys/net-merge.rsa.pub
```

**Homebrew** (Linux):

```
net-merge quit; net-merge autostart off; brew uninstall net-merge && brew untap net-merge/tap
```

**Any other Linux** (the download):

```
net-merge quit; net-merge autostart off; sudo rm -f /usr/local/bin/net-merge
```

**Windows portable zip**: run `net-merge.exe autostart off` in its folder, quit the tray, then delete the folder.

**NixOS**: remove `programs.net-merge` (and the `net-merge` input) from your configuration and rebuild.
</details>

### NixOS

```nix
# flake.nix
inputs.net-merge.url = "github:net-merge/net-merge";

# configuration.nix (with `inputs` passed via specialArgs)
imports = [ inputs.net-merge.nixosModules.default ];
programs.net-merge = {
  enable = true;
  autostart = true;   # optional: start the tray in every graphical session
};
```

To try it without installing: `sudo nix run github:net-merge/net-merge -- run`.

## Add a second connection

net-merge needs **two or more** real connections. Use Wi-Fi plus one of these: a phone (USB tethering or
hotspot), an Ethernet cable, or a second Wi-Fi. Plug it in and net-merge adds it within a few seconds.
When you unplug it, its connections move to the others.

**Windows and Linux:** plug the phone in and turn on *USB tethering* (Android) or *Personal Hotspot*
(iPhone). That is all.

**Mac with an iPhone** (nothing extra to install)
1. Plug the iPhone in with a cable. Tap *Trust* on the iPhone if it asks.
2. On the iPhone, open *Settings > Personal Hotspot* and turn on *Allow Others to Join*.
3. An **iPhone USB** network appears on the Mac. net-merge adds it in a few seconds.

**Mac with an Android phone** (needs the app **TetherKit**)

macOS cannot use Android USB tethering by itself. The app **TetherKit** adds that support.
1. Install and open TetherKit.
2. Plug the phone in and turn on *USB tethering* in the phone's settings.
3. Click **Apply** in TetherKit. net-merge adds the new network in a few seconds.

> **Start net-merge first, then connect the Android phone.** macOS drops the TetherKit connection each
> time net-merge starts or quits. Pausing and resuming is safe: net-merge keeps its virtual adapter while
> paused. If the phone link disappears, click **Apply** in TetherKit again. The iPhone is not affected.

A phone uses its mobile data, so part of your traffic goes through it while net-merge runs. Quit
net-merge when you do not want that. With an iPhone, small things (a mail check, a chat message) stay
on your other connection when it is at least as fast; see [Use it](#use-it).

## Use it

1. Start net-merge. A tray icon appears (menu bar on Mac).
2. The icon is **blue and purple** when it is merging and **gray** when it is paused.
3. **It pauses by itself** when fewer than two connections have internet, because there is nothing to
   merge, and the menu says *Paused: One Connection*. It **starts again by itself** when a second
   connection works. If you pause or start it yourself, that choice wins: it will not start again after
   you paused it. Untick *Auto-Pause* in the menu to switch this off, or run
   `net-merge tray -auto-pause=false`.
4. **Hover** the icon to see the speed of each connection and the total.
5. **Right-click** the icon (on Mac, click it) to open the menu. It shows each connection's speed (in
   Mbps, or in megabytes per second if you tick *Speeds In MB/s*), and the buttons
   *Pause Merging* / *Start Merging* and *Quit*. The
   line above *Quit* is the version you are running, like `v0.3.3`. With *Check For Updates*
   ticked (the default), net-merge reads the newest release number from GitHub (at start, and again every
   6 hours) and the line says *v0.3.3 (Update Available)* if there is one; click it to open
   [net-merge.org/changelog](https://net-merge.org/changelog): what changed, with the download. Click a connection to cap it at 1, 2, 5, 10, 20, 50 or 100 Mbit/s
   (or *Unlimited*), or *Custom...* for any other speed (on Linux it needs `zenity` or `kdialog`). From a
   terminal: `net-merge limit "Ethernet 2" 25` (Mbit/s; 0 or `unlimited` removes the cap), and
   `net-merge limit` lists what is set. The cap covers its downloads and
   uploads and is remembered after a restart. Only traffic net-merge relays is capped: an app bound directly
   to an adapter (for example qBittorrent on a fixed interface) ignores it.
6. **Phone hotspots.** A phone that shares its mobile data gets warm when its radio never rests.
   net-merge recognises an iPhone hotspot (USB or Wi-Fi) and always does these, which cost no speed:
   - It checks the phone for internet every 2 minutes instead of every 15 seconds, and not at all while
     data is arriving over it. Idle connections on it are kept alive every 2 minutes, not every 30 seconds.
   - Single connections (a mail check, a chat message) go to your other connection when that one is at
     least as fast as the phone and not busy. A phone that is faster than your other connection, for
     example 5G next to slow broadband, still gets them. Once several connections are busy, the phone
     joins in as usual.

   **Cool Down Phone** in the menu is off unless you tick it. Ticked, a download gets the
   phone's full speed for the first 3 minutes; after that the phone is held at 20 Mbit/s and the menu
   shows *cooling 20*, until it has had a 3-minute rest. This costs speed, so it is your choice;
   it is remembered after a restart. `net-merge tray -phone-cool 10` changes the 20, and
   `-phone "Ethernet 5"` treats another adapter, for example an Android phone, as a phone hotspot.
7. **Games and calls.** Tick *Game Mode* (off by default). While one
   connection carries a game or a voice call (a steady stream of small UDP packets for a few seconds), new
   connections go over your other ones. Nothing is slowed down and open downloads stay where they are. It
   is remembered after a restart.
8. To start it at sign-in: tick *Start at Sign-In* in the menu (or the box in the Windows installer, or run
   `net-merge autostart on`). On a Mac this needs `sudo net-merge install` once.

Tips:
- Torrent clients already use every connection. Leave qBittorrent's network interface on *Any interface*.
- **Faster browser downloads.** A browser downloads a file over one connection, so it uses one link. Chrome,
  Edge, Brave and other Chromium browsers can split it over several connections instead:
  1. Open `chrome://flags/#enable-parallel-downloading` (Edge: `edge://flags/#enable-parallel-downloading`,
     Brave: `brave://flags/#enable-parallel-downloading`).
  2. Set *Parallel downloading* to *Enabled* and click *Relaunch*.

  Firefox has no such setting; for big files use a download manager, for example `aria2c -x 8 -s 8 <link>`.
  Splitting only helps when the server allows downloading parts of a file, which most large download
  sites do.
- Leave *Use All Adapters* ticked. Untick it only if you must reach a
  site that only has IPv6.
- `net-merge list` shows which connections are used and why others are skipped. `net-merge status`
  shows live numbers.

### Web dashboard

*Web Dashboard > Install Dashboard* in the tray menu adds an optional page with the live speed of each
connection, the last two minutes and who provides each one. It opens in your browser.

- It only shows things. It has no buttons that change anything.
- Only your computer can open it. It needs no sign-in, sets no cookies, and connects to nothing.
- It runs without net-merge's administrator rights, and ends by itself after you close the page.
- net-merge downloads it from [its GitHub page](https://github.com/net-merge/dashboard) and installs exactly
  one version. Any other file is refused.

It is optional and at your own risk. *Remove Dashboard* in the same menu takes it off again.

## Troubleshooting

<details>
<summary><strong>A second connection does not make things faster</strong></summary>
<br>

You only gain speed when each connection reaches the internet by its own path. Wi-Fi from your home
router plus a phone on mobile data works. Wi-Fi and Ethernet plugged into the **same router** do not: they
share one internet line, so the total stays the same.

Also remember that one connection always uses one link. Many parallel connections (Steam, browsers,
download managers) are what speed up. Run `net-merge status` to see how many connections each link carries.
</details>

<details>
<summary><strong>A connection shows "no internet" but websites work on it</strong></summary>
<br>

net-merge checks each connection by connecting to `1.1.1.1` and `8.8.8.8`. Some networks block those
(mainland China, some colleges and offices), so a working connection looks dead and gets no traffic.
Pick another check in the tray under *Internet Check*:

- *Microsoft + Apple*: for networks that block only public DNS addresses.
- *AliDNS (China)*: `223.5.5.5` and `223.6.6.6`.
- *Network's Own DNS*: asks the DNS server each connection got from its router, ISP or phone.
- *Custom DNS*: DNS servers you choose. Set them in a terminal, which also picks this check:
  `net-merge internet-check 223.5.5.5 119.29.29.29`

The same works without the menu: `net-merge internet-check network` (run `net-merge internet-check`
alone to see the choices). The DNS checks ask for a random name under `check.net-merge.org`, so no cache
can answer for a dead connection.
</details>

<details>
<summary><strong>It does nothing while a VPN is on</strong></summary>
<br>

A VPN app on your computer (ProtonVPN, NordVPN and others) sends all your internet through itself.
net-merge then has nothing to share, so nothing gets faster. Using the VPN on only one link is not
safe either: anything sent over the other link skips the VPN.

Fix: set up the VPN on your routers instead, and turn the VPN app off on the computer. Most VPN
providers have a guide for routers. net-merge then works as normal, and all your traffic still goes
through the VPN.
</details>

<details>
<summary><strong>Windows: the tray menu closes as soon as it opens</strong></summary>
<br>

Some remote desktop and game streaming tools close the Windows 11 style menu right away. Use the plain
Windows menu instead: run `net-merge quit`, open `%LOCALAPPDATA%\net-merge\settings.json` in Notepad,
add `"plain_menu": true,` after the first `{` (or, if the file is missing, create it with
`{"plain_menu": true}`), save, and start net-merge again. Delete the line to go back.
</details>

<details>
<summary><strong>Linux: the update fails with "404 Not Found" for rohit267.github.io</strong></summary>
<br>

The package repositories moved to `pkg.net-merge.org`. If you set them up before 28 October 2026 and have
not updated net-merge since, your system still uses the old address, which is gone. Point it at the new one:

```sh
sudo sed -i 's#https://rohit267.github.io/net-merge#https://pkg.net-merge.org#g' $(ls /etc/apt/sources.list.d/net-merge.list /etc/yum.repos.d/net-merge.repo /etc/zypp/repos.d/net-merge.repo /etc/apk/repositories /etc/pacman.conf 2>/dev/null)
```

Then update as normal (`sudo apt update`, `sudo dnf upgrade`, `sudo zypper refresh`, `sudo apk update` or
`sudo pacman -Sy`).
</details>

<details>
<summary><strong>A connection does not show up</strong></summary>
<br>

Run `net-merge list`. It shows which connections are used and why the others are skipped, for example
"no default gateway" (the link has no internet yet).

- **iPhone on a Mac:** plug it in, tap *Trust*, and turn on *Settings > Personal Hotspot > Allow Others to
  Join*. If the **iPhone USB** network in *System Settings > Network* stays inactive, turn off its
  **Disable unless needed** switch.
- **Android on a Mac:** install **TetherKit** and click **Apply** (see above).
- **Phone on Windows:** if the phone does not appear in *Network Settings*, install your phone maker's USB
  driver.
</details>

<details>
<summary><strong>The Android connection disappears on a Mac</strong></summary>
<br>

macOS drops the TetherKit connection each time net-merge starts or quits (pausing and resuming is safe).
Start net-merge first, then connect the phone. If it vanishes, click **Apply** in TetherKit again.
</details>

<details>
<summary><strong>My iPhone gets hot</strong></summary>
<br>

A phone sharing its mobile data at full speed for a long time gets warm, more so while it also charges
over the cable. net-merge cannot read the phone's temperature, so it limits the work instead: tick
*Cool Down Phone* in the menu (see [Use it](#use-it)). That costs some speed on long downloads.

Still too warm? Give the phone less to do:

- Start net-merge with a lower cool-down speed, for example `net-merge tray -phone-cool 5`.
- Or click the phone's line in the menu and pick a fixed cap, for example 10 Mbit/s.

`net-merge list` shows *(phone hotspot)* next to an adapter it treats this way. An Android phone is not
recognised by itself: name its adapter with `-phone`, for example `net-merge tray -phone "Ethernet 5"`.
</details>

<details>
<summary><strong>Windows uses only one network</strong></summary>
<br>

Windows can switch Wi-Fi off when Ethernet is plugged in. Open the Group Policy Editor (`gpedit.msc`),
go to *Computer Configuration > Administrative Templates > Network > Windows Connection Manager*, and set
**Minimize the number of simultaneous connections to the Internet or a Windows domain** to **Disabled**.
</details>

<details>
<summary><strong>Windows: "open TUN" error, Windows could not create the virtual adapter</strong></summary>
<br>

The log shows `Failed to setup adapter` or `Timed out waiting for device query`. Windows itself failed to
set up the adapter net-merge creates; `wintun.dll` is fine (net-merge checks it before this step).

1. Install pending Windows updates and restart. This fixed it for one user.
2. Open Device Manager, choose *View > Show hidden devices*, open *Network adapters*, and uninstall every
   `net-merge` or `Wintun` entry. Restart and start net-merge again.
3. If a PC optimizer or debloat tool turned off services or drivers, undo its changes. net-merge itself
   turns the one it needs, the Network Setup Service, back on.
</details>

<details>
<summary><strong>macOS says it cannot open net-merge, or Windows says "protected your PC"</strong></summary>
<br>

The apps are not code-signed yet. On macOS run `xattr -d com.apple.quarantine net-merge`. On Windows click
*More info*, then *Run anyway*.
</details>

<details>
<summary><strong>The menu says "Paused: One Connection"</strong></summary>
<br>

net-merge only has something to do with two or more connections that have internet, so it waits. Plug
in or connect the second one (see *Add a second connection*) and it starts by itself after a few seconds.
To merge anyway, choose *Start Merging* (it then stays on until a second connection has come and gone), or
untick *Auto-Pause*.

Switching merging on or off cuts the connections that are open at that moment, which is why it waits 10
seconds with nothing moving before pausing (2 minutes if a download or upload is still going) and
3 seconds before resuming,
and never switches by itself more than once every 30 seconds.
</details>

<details>
<summary><strong>I cannot find the tray icon</strong></summary>
<br>

On Windows it may be behind the `^` arrow next to the clock. On macOS it is in the menu bar. On Linux the
desktop needs StatusNotifierItem support (KDE, XFCE, Cinnamon, LXQt, Budgie, or GNOME with the *AppIndicator
and KStatusNotifierItem Support* extension).

**Waybar (Sway, Hyprland).** Show the speed in the bar with a custom module, no tray needed:

```jsonc
"custom/net-merge": {
    "exec": "net-merge status -waybar",
    "return-type": "json",
    "interval": 2,
    "on-click": "net-merge on",
    "on-click-right": "net-merge off"
}
```

Add `"custom/net-merge"` to `modules-right`. The two clicks switch a running `net-merge tray` or `run`.
The speeds are in Mbps, or in MB/s if *Speeds In MB/s* is ticked in the tray menu.
</details>

<details>
<summary><strong>A site asks me to log in again</strong></summary>
<br>

net-merge may use a different IP for each connection, and some sites tie your login to one IP. That is a
limit of splitting connections over several links.
</details>

## Commands

```
net-merge tray            tray icon (the normal way to run it)
net-merge on | off        start / pause merging in the running tray
net-merge quit            pause and close the tray
net-merge status | list   live numbers / which connections are used
net-merge internet-check  how each connection is checked for internet (see Troubleshooting)
net-merge autostart on|off|status
net-merge socks           plain SOCKS5 proxy on 127.0.0.1:1080 (no admin, per app)
net-merge cleanup         remove leftover routes after a crash
net-merge install         macOS only: `sudo net-merge install` (see above)
```

More flags and details are in [docs/DEVELOPING.md](docs/DEVELOPING.md).

## Want to choose the connection for each app?

[RoutEngine](https://routengine.net/?utm_source=net-merge&utm_medium=readme) is the upgraded version of net-merge, by the same developer. Run Steam over both connections, your browser over Ethernet with Wi-Fi as a backup, and another app over Wi-Fi alone. Set a speed limit or a data cap per app. For Windows, macOS and Linux. Free for personal use, Pro for work.

<a href="https://routengine.net/?utm_source=net-merge&utm_medium=readme-screenshot">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/routengine-overview.png">
    <img src="docs/routengine-overview-light.png" width="100%" alt="RoutEngine with WiFi and Ethernet online and three apps, each routed its own way: Steam over both, Brave over Ethernet with a WiFi backup and a data cap, curl over WiFi">
  </picture>
</a>

**[Get RoutEngine](https://routengine.net/?utm_source=net-merge&utm_medium=readme)**

Building a college project? [DormHost](https://dormhost.dev/?utm_source=net-merge&utm_medium=readme), also by the same developer, puts it online: Node.js, Python or Docker with a database, 30 days free.

## Good to know

- Needs admin (Windows), `CAP_NET_ADMIN` (Linux) or `sudo net-merge install` once (macOS).
- Some sites tie your login to one IP. net-merge may use a different IP for each connection, so such a
  site can ask you to log in again.
- If your connections differ in IPv6 support, sites that only have IPv6 are not reachable while the box
  above is ticked.

## More

- What changed in each version: [CHANGELOG.md](CHANGELOG.md)
- New versions come out once a week when something changed. Important fixes come out right away.
- How it works, building from source, tests: [docs/DEVELOPING.md](docs/DEVELOPING.md)
- Want to help? [CONTRIBUTING.md](CONTRIBUTING.md). Found a security problem? [SECURITY.md](SECURITY.md)
- License: MIT, see `LICENSE`. Third-party parts: `THIRD-PARTY-NOTICES.md`.

## Support

net-merge is free. If it saves you time, you can [support it on Ko-fi](https://ko-fi.com/champdev). Thank you!

## Code signing policy

Free code signing provided by [SignPath.io](https://about.signpath.io/), certificate by
[SignPath Foundation](https://signpath.org/).

Signing is being set up: releases up to v0.4.9 are not signed.

- Committers and reviewers: [@rohit267](https://github.com/rohit267)
- Approvers: [@rohit267](https://github.com/rohit267)

## Privacy

net-merge has no accounts, analytics or telemetry. Besides passing on your own apps' traffic, it only
connects to:

- `1.1.1.1` and `8.8.8.8` (Cloudflare and Google public DNS, and their IPv6 addresses), port 443: a
  connection that sends no data, to see whether each of your connections has internet. If you pick
  another *Internet Check*, it connects to those addresses instead: `13.107.42.14` and `17.253.144.10`
  (Microsoft and Apple), or `223.5.5.5` and `223.6.6.6` (Alibaba's AliDNS), or their IPv6 addresses; or
  it asks your network's DNS server, or the ones you chose, for a random name under
  `check.net-merge.org`. If the servers you chose are only IPv4 or only IPv6, the other kind is checked
  with the Microsoft and Apple addresses. That name reaches
  net-merge.org's DNS at Cloudflare from your DNS server, not from you.
- `api.github.com`: the tray reads the newest release number, at start and every 6 hours, unless you
  untick *Check For Updates* (or *Check for updates* in the Windows installer, or run
  `net-merge update-check off`).
- `github.com`: only if you click *Install Dashboard*, to download the optional [web dashboard](#web-dashboard).
  The dashboard itself connects to nothing.
- `isp-api.net-merge.org`: the tray asks who provides each connection, to show the provider's name
  beside it. This is net-merge's own lookup ([source](https://github.com/net-merge/isp-api)), reached
  through Cloudflare; it sees that connection's public IP address, looks it up in memory and keeps no logs. Versions 0.4.0 to 0.4.4
  asked `ipwho.is`, or `ipinfo.io` if that failed. This is on by default; untick *Show ISP Names* in the
  menu to stop it.

Their privacy policies: [Cloudflare](https://developers.cloudflare.com/1.1.1.1/privacy/public-dns-resolver/),
[Google](https://developers.google.com/speed/public-dns/privacy),
[GitHub](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement).

The Linux package server, `pkg.net-merge.org`, counts how many different computers check for updates each
day. For that it keeps a salted hash of each IP address, for that day only.
