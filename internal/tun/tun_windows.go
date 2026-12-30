package tun

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/xjasonlyu/tun2socks/v2/core/option"
	"golang.org/x/sys/windows"
	wun "golang.zx2c4.com/wireguard/tun"

	"net-merge/internal/logx"
	"net-merge/internal/nics"
	"net-merge/internal/state"
)

// Both callers already run elevated and have checked wintun.dll (platform.CheckDriver), so a failure
// here is Windows failing to set up the adapter (#99, #108).
const openHint = "Windows could not create the virtual adapter, see Troubleshooting at github.com/net-merge/net-merge"

// routes4 as `route` wants them: destination and mask.
var routes4win = [][2]string{{"0.0.0.0", "128.0.0.0"}, {"128.0.0.0", "128.0.0.0"}}

func init() {
	staleHook = restoreStrongHost
	prepareHook = ensureNetSetup
	// In the pinned gVisor, RACK can mark later segments sent in the same
	// clock tick as lost (tcp/rack.go, detectLoss). Bulk writes often share
	// a Windows tick. Keep ordinary SACK recovery on the virtual leg until
	// that tie-break is fixed. Host TCP is unaffected.
	stackOptions = append(stackOptions, option.WithTCPRecovery(0))
	wun.WintunTunnelType = "net-merge"
	// A fixed GUID keeps one Windows network profile instead of a new "Unidentified network" per run.
	if g, err := windows.GUIDFromString("{3f0d5a7e-9b1c-4e52-8a47-1c6b2d9e5f30}"); err == nil {
		wun.WintunStaticRequestedGUID = &g
	}
}

// configure gives the new adapter its addresses, MTU and routes, and returns its index.
func configure(name string, mtu int, ip4 netip.Prefix) (int, error) {
	ifc, err := waitIface(name, 5*time.Second)
	if err != nil {
		return 0, err
	}
	idx := strconv.Itoa(ifc.Index)
	addr, mask := ip4.Addr().String(), net.IP(net.CIDRMask(ip4.Bits(), 32)).String()
	// By index: netsh can know the adapter a moment before it knows its name.
	setAddr := func() error {
		return run("netsh", "interface", "ipv4", "set", "address", "name="+idx, "source=static",
			"address="+addr, "mask="+mask, "store=active")
	}
	err = setAddr()
	// Windows now and then refuses or drops an address set the moment the adapter appears, and
	// without it nothing routed into the adapter can be sent (all traffic dies), so make sure it stuck.
	for try := 1; !hasAddr(ifc, addr); try++ {
		if try > 20 {
			if err == nil {
				err = fmt.Errorf("adapter %q did not keep its address %s", name, addr)
			}
			return ifc.Index, err
		}
		if try%4 == 0 {
			err = setAddr()
		}
		time.Sleep(250 * time.Millisecond)
	}
	// Before the capture routes: our pinned sockets must keep working the moment they exist.
	startStrongHost(ifc.Index)
	// Windows gives Wintun adapters an MTU of 65535. Match the stack's MTU, so Windows sizes TCP
	// segments to it and fragments bigger UDP datagrams instead of sending packets the stack drops.
	mtuArg := "mtu=" + strconv.Itoa(mtu)
	if e := run("netsh", "interface", "ipv4", "set", "subinterface", "interface="+idx, mtuArg, "store=active"); e != nil {
		logx.Printf("warning: could not set IPv4 MTU: %v\n", e)
	}
	for _, dst := range routes4win {
		if err = run("route", "add", dst[0], "mask", dst[1], "0.0.0.0", "metric", "1", "if", idx); err != nil {
			return ifc.Index, err
		}
	}
	// IPv6 is best-effort: if it can't be set up, IPv4 still works and IPv6 stays on its normal path.
	if e := run("netsh", "interface", "ipv6", "add", "address", "interface="+idx, "address="+tunIP6+"/64", "store=active"); e != nil {
		logx.Printf("warning: IPv6 not captured: %v\n", e)
	} else {
		if e := run("netsh", "interface", "ipv6", "set", "subinterface", "interface="+idx, mtuArg, "store=active"); e != nil {
			logx.Printf("warning: could not set IPv6 MTU: %v\n", e)
		}
		for _, p := range routes6 {
			if e := run("netsh", "interface", "ipv6", "add", "route", "prefix="+p, "interface="+idx, "metric=1", "store=active"); e != nil {
				logx.Printf("warning: IPv6 route %s: %v\n", p, e)
			}
		}
	}
	return ifc.Index, nil
}

func delRoutes(idx int) {
	defer stopStrongHost()
	for _, dst := range routes4win {
		run("route", "delete", dst[0], "mask", dst[1], "0.0.0.0", "if", strconv.Itoa(idx))
	}
	for _, p := range routes6 {
		run("netsh", "interface", "ipv6", "delete", "route", "prefix="+p, "interface="+strconv.Itoa(idx), "store=active")
	}
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return cmdError(name, args, err, out)
	}
	return nil
}

func waitIface(name string, d time.Duration) (*net.Interface, error) {
	deadline := time.Now().Add(d)
	for {
		ifc, err := net.InterfaceByName(name)
		if err == nil {
			return ifc, nil
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("adapter %q did not appear: %w", name, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func hasAddr(ifc *net.Interface, ip string) bool {
	addrs, _ := ifc.Addrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.String() == ip {
			return true
		}
	}
	return false
}

// On an adapter with weak host send or forwarding turned on (Mobile Hotspot, Internet Connection
// Sharing, Hyper-V and some VPNs do that), Windows ignores a socket's bound address and
// IP_UNICAST_IF and routes by destination only, so once the capture routes exist our own pinned
// flows go back into the TUN: every adapter shows "no internet" and all traffic stops. While
// capture is on, both are turned off on the adapters we use, and put back on off, or on the next
// start after a crash (the file below remembers them).
var strongHost struct {
	mu     sync.Mutex // guards cancel only, so a stop never waits for it
	cancel context.CancelFunc

	work    sync.Mutex // held for a whole sync, so a stop puts back everything that sync changed
	checked map[int]bool
	restore []string        // "family index weakhostsend=X forwarding=Y", to put back
	warned  map[string]bool // a failing check is repeated, its warning is logged once

	tried   map[int]bool  // asked about at least once
	wait    time.Duration // from the last failed check to the next, 0 after one that did not fail
	retryAt time.Time
}

var strongHostFile = filepath.Join(os.TempDir(), "net-merge-weakhost.txt")

// Every check starts a PowerShell, so one that keeps failing is repeated less and less often.
const (
	strongHostRetryMin = 5 * time.Second
	strongHostRetryMax = 5 * time.Minute
)

// What touches Windows, and the clock, replaced in tests.
var (
	strongHostNow  = time.Now
	strongHostNics = func() []nics.Nic {
		found, _ := nics.DiscoverNics(nil, nil)
		return found
	}
	queryWeakHost = queryWeakHostPS
	setWeakHost   = func(fam, idx, weakHostSend, forwarding string) error {
		return run("netsh", "interface", fam, "set", "interface", "interface="+idx, weakHostSend, forwarding, "store=active")
	}
)

func startStrongHost(tunIdx int) {
	ctx, cancel := context.WithCancel(context.Background())
	strongHost.mu.Lock()
	strongHost.cancel = cancel
	strongHost.mu.Unlock()
	strongHost.work.Lock()
	strongHost.checked, strongHost.restore, strongHost.warned = map[int]bool{tunIdx: true}, nil, map[string]bool{}
	strongHost.tried, strongHost.wait, strongHost.retryAt = map[int]bool{}, 0, time.Time{}
	strongHost.work.Unlock()
	syncStrongHost(ctx)
	go func() {
		t := time.NewTicker(5 * time.Second) // a tether plugged in later, or a retry that is due
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				syncStrongHost(ctx)
			}
		}
	}()
}

// syncStrongHost turns the settings off on adapters not checked yet. An adapter only counts as checked
// once Windows reported its settings and accepted the change, so one that failed is tried again,
// after 5 seconds, then 10, 20 and so on up to 5 minutes. An adapter not tried yet is checked at once.
func syncStrongHost(ctx context.Context) {
	found := strongHostNics()
	strongHost.work.Lock()
	defer strongHost.work.Unlock()
	if ctx.Err() != nil {
		return // capture was switched off meanwhile
	}
	var idx []string
	fresh := false
	for _, n := range found {
		if !strongHost.checked[n.Index] {
			idx = append(idx, strconv.Itoa(n.Index))
			fresh = fresh || !strongHost.tried[n.Index]
			strongHost.tried[n.Index] = true
		}
	}
	if fresh {
		strongHost.wait = 0
	} else if len(idx) == 0 || strongHostNow().Before(strongHost.retryAt) {
		return
	}
	// On an error, still use what was printed: one adapter unplugged meanwhile fails the whole command.
	out, err := queryWeakHost(ctx, idx)
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		warnStrongHost("warning: could not check the adapters' weak host setting: %v\n", err)
	}
	seen, failed := map[int]map[string]bool{}, map[int]bool{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		f := strings.Fields(line) // IPv4 14 Enabled Disabled
		if len(f) != 4 {
			continue
		}
		fam := strings.ToLower(f[0])
		n, err := strconv.Atoi(f[1])
		if err != nil || (fam != "ipv4" && fam != "ipv6") {
			continue
		}
		if seen[n] == nil {
			seen[n] = map[string]bool{}
		}
		seen[n][fam] = true
		weak, fwd := strings.ToLower(f[2]), strings.ToLower(f[3])
		if weak != "enabled" && fwd != "enabled" {
			continue
		}
		if ctx.Err() != nil {
			return // stopStrongHost is waiting to put back what was changed so far
		}
		noteRestore(fam, f[1], weak, fwd)
		if err := setWeakHost(fam, f[1], "weakhostsend=disabled", "forwarding=disabled"); err != nil {
			warnStrongHost("warning: %v\n", err)
			failed[n] = true
			continue
		}
		logx.Printf("note: turned off weak host send and forwarding on adapter %s (%s) while merging; "+
			"Windows ignores pinned connections there. Sharing its connection (Mobile Hotspot) pauses until net-merge is off.\n", f[1], f[0])
	}
	for n, fams := range seen {
		// After an error a line can be missing, so then only both families together are the full answer.
		if !failed[n] && (err == nil || len(fams) == 2) {
			strongHost.checked[n] = true
		}
	}
	for _, n := range found {
		if !strongHost.checked[n.Index] {
			strongHost.wait = min(max(2*strongHost.wait, strongHostRetryMin), strongHostRetryMax)
			strongHost.retryAt = strongHostNow().Add(strongHost.wait)
			return
		}
	}
	strongHost.wait = 0
}

// queryWeakHostPS returns a line "family index weakhostsend forwarding" for every IP interface of the
// adapters in idx. Cancelling ctx ends it at once: it only reads.
func queryWeakHostPS(ctx context.Context, idx []string) (string, error) {
	// Get-NetIPInterface prints enum names, which unlike netsh's output are not translated.
	// HideWindow: without it, every new adapter flashes a PowerShell console (#10).
	ps := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command",
		"Get-NetIPInterface -InterfaceIndex "+strings.Join(idx, ",")+" -ErrorAction SilentlyContinue | "+
			"ForEach-Object { '{0} {1} {2} {3}' -f $_.AddressFamily, $_.InterfaceIndex, $_.WeakHostSend, $_.Forwarding }")
	ps.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	ps.WaitDelay = time.Second // don't wait for a child of it that still has the output open
	out, err := ps.Output()
	return string(out), err
}

// noteRestore remembers an interface's settings before they are changed, so a crash or a netsh that
// fails halfway cannot lose them. The first note stays: a retry may see settings we already changed.
func noteRestore(fam, idx, weak, fwd string) {
	key := fam + " " + idx + " "
	for _, l := range strongHost.restore {
		if strings.HasPrefix(l, key) {
			return
		}
	}
	strongHost.restore = append(strongHost.restore, key+"weakhostsend="+weak+" forwarding="+fwd)
	writeStrongHostFile([]byte(strings.Join(strongHost.restore, "\n")))
}

func warnStrongHost(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	if !strongHost.warned[msg] {
		strongHost.warned[msg] = true
		logx.Printf("%s", msg)
	}
}

// writeStrongHostFile notes what to put back after a crash. The file sits in the Temp folder, where a
// program running as this user without admin rights can write, and this process runs elevated: writing
// through a name such a program planted there (a symbolic link to a file of its choosing) would make
// net-merge overwrite that file. So the content goes into a new file of our own, and is renamed into
// place: a rename replaces the name, it never writes through a link.
func writeStrongHostFile(b []byte) {
	f, err := os.CreateTemp(filepath.Dir(strongHostFile), "net-merge-weakhost-*.tmp")
	if err == nil {
		tmp := f.Name()
		_, err = f.Write(b)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err == nil {
			err = state.ReplaceFile(tmp, strongHostFile) // waits for a scanner that has the note open
		}
		if err != nil {
			os.Remove(tmp)
		}
	}
	if err != nil {
		logx.Printf("warning: could not note the weak host settings to put back: %v\n", err)
	}
}

// stopStrongHost ends a repeated sync that is still running (at most one netsh call is waited for) and
// puts everything back. The first sync is not cut short: Tun.On runs it holding Tun.mu, so an Off
// waits for On before it gets here.
func stopStrongHost() {
	strongHost.mu.Lock()
	if strongHost.cancel != nil {
		strongHost.cancel()
		strongHost.cancel = nil
	}
	strongHost.mu.Unlock()
	strongHost.work.Lock()
	defer strongHost.work.Unlock()
	putBack(strongHost.restore)
	strongHost.restore = nil
	os.Remove(strongHostFile)
}

// restoreStrongHost puts back what a crashed run turned off.
func restoreStrongHost() {
	b, err := os.ReadFile(strongHostFile)
	if err != nil {
		return
	}
	putBack(strings.Split(strings.TrimSpace(string(b)), "\n"))
	os.Remove(strongHostFile)
}

// restoreLine is the only shape of line putBack acts on. The file sits in the Temp folder, where programs without
// admin rights can write, and its words become arguments of netsh run as administrator.
var restoreLine = regexp.MustCompile(`^ipv[46] \d+ weakhostsend=(enabled|disabled) forwarding=(enabled|disabled)$`)

func putBack(lines []string) {
	for _, l := range lines {
		f := strings.Fields(l) // ipv4 14 weakhostsend=enabled forwarding=disabled
		if len(f) == 4 && restoreLine.MatchString(strings.Join(f, " ")) {
			setWeakHost(f[0], f[1], f[2], f[3])
		}
	}
}
