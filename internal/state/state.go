package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"time"

	"net-merge/internal/engine"
	"net-merge/internal/logx"
)

// The elevated process can't be signalled from a normal shell, so control goes through files in
// a per-user directory: status.json (written once a second while on) and marker files
// ("on", "off", "quit") that the running instance consumes.

// macStateDir is where the macOS tray keeps its status and markers. It is under /var/run because
// the tray runs as root but is driven by a normal user, so the directory has to be root-owned.
const macStateDir = "/var/run/net-merge"

// macLimitsDir is where the caps live on macOS: /var/run is emptied at boot, and a metered-tether
// cap that forgets itself after a reboot is worse than no cap at all. Application Support is the
// usual place for a setting that has to stay.
const macLimitsDir = "/Library/Application Support/net-merge"

type Status struct {
	PID     int
	Mode    string
	V6      string
	Since   time.Time
	Updated time.Time
	NICs    []engine.SlotStats

	// Adapters is what the tray knows about each adapter in NICs, by name; the web dashboard shows it.
	Adapters map[string]AdapterInfo `json:",omitempty"`
}

// AdapterInfo is a nics.Kind, and the provider's name while Show ISP Names is on.
type AdapterInfo struct {
	Kind string
	ISP  string `json:",omitempty"`
}

var adapterInfo atomic.Pointer[map[string]AdapterInfo]

// SetAdapterInfo is what Write adds to the status from now on. m must not be changed afterwards.
func SetAdapterInfo(m map[string]AdapterInfo) { adapterInfo.Store(&m) }

func DefaultDir() string {
	// The macOS tray runs as root but is commanded by the user, so its state can't live in a
	// user-owned directory (root would follow a planted symlink): a fixed root-owned path.
	if runtime.GOOS == "darwin" {
		return macStateDir
	}
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "net-merge")
}

// Prepare creates the state dir, with markers going in a sticky world-writable ctl/ inside it, so
// a normal user can drop one without being able to touch anything else there.
func Prepare(dir string) error {
	ctl := filepath.Join(dir, "ctl")
	if err := os.MkdirAll(ctl, 0o755); err != nil {
		return err
	}
	return os.Chmod(ctl, os.ModeSticky|0o777)
}

func Write(dir string, st Status) {
	if m := adapterInfo.Load(); m != nil {
		st.Adapters = *m
	}
	b, err := json.Marshal(st)
	if err != nil {
		return
	}
	tmp := filepath.Join(dir, "status.json.tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		warnWrite("warning: writing the status: %v\n", err)
		return
	}
	// Readers poll status.json (`net-merge on|off` every 150 ms, the tray once a second) and Windows
	// refuses a rename over a file someone has open. A lost write is not a missed update: Read then
	// sees a stale Updated, reports the instance as off, and `net-merge on` says it did not take
	// effect while the tray menu shows it paused. So wait for the reader, and say so if it still fails.
	err = ReplaceFile(tmp, filepath.Join(dir, "status.json"))
	warnWrite("warning: updating the status: %v\n", err)
}

// lastWriteErr is the failure Write last logged. Write runs once a second, so a failure that lasts is
// logged once, not every second. Only the status loop calls Write.
var lastWriteErr string

func warnWrite(format string, err error) {
	msg := ""
	if err != nil {
		msg = fmt.Sprintf(format, err)
	}
	if msg != "" && msg != lastWriteErr {
		logx.Printf("%s", msg)
	}
	lastWriteErr = msg
}

func Clear(dir string) { os.Remove(filepath.Join(dir, "status.json")) }

// Read returns the status only if it is fresh, i.e. a live process is writing it.
func Read(dir string) (*Status, bool) {
	b, err := os.ReadFile(filepath.Join(dir, "status.json"))
	if err != nil {
		return nil, false
	}
	var st Status
	if json.Unmarshal(b, &st) != nil || time.Since(st.Updated) > 3*time.Second {
		return nil, false
	}
	return &st, true
}

func SendMarker(dir, name string) error {
	if err := os.MkdirAll(filepath.Join(dir, "ctl"), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "ctl", name), nil, 0o666)
}

// TakeMarker consumes a marker, reporting whether it was there.
func TakeMarker(dir, name string) bool { return os.Remove(filepath.Join(dir, "ctl", name)) == nil }
