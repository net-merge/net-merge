package tun

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"net-merge/internal/logx"
	"net-merge/internal/nics"
)

const (
	hostOn  = "weakhostsend=enabled forwarding=disabled"
	hostOff = "weakhostsend=disabled forwarding=disabled"
)

// fakeHost stands in for Windows: the settings per "family index", and hooks to fail or block a command.
type fakeHost struct {
	mu       sync.Mutex
	now      time.Time
	found    []nics.Nic
	settings map[string]string
	queries  [][]string
	onQuery  func(ctx context.Context) error // the query fails, printing nothing
	onSet    func(key, to string) error
}

func newFakeHost(t *testing.T, keys ...string) *fakeHost {
	t.Helper()
	h := &fakeHost{now: time.Unix(1000, 0), settings: map[string]string{}}
	h.plug(keys...)
	oldNics, oldQuery, oldSet, oldFile := strongHostNics, queryWeakHost, setWeakHost, strongHostFile
	oldNow := strongHostNow
	strongHostNow = func() time.Time {
		h.mu.Lock()
		defer h.mu.Unlock()
		return h.now
	}
	strongHostNics = func() []nics.Nic {
		h.mu.Lock()
		defer h.mu.Unlock()
		return slices.Clone(h.found)
	}
	queryWeakHost, setWeakHost = h.query, h.set
	strongHostFile = filepath.Join(t.TempDir(), "net-merge-weakhost.txt")
	t.Cleanup(func() {
		stopStrongHost()
		strongHostNics, queryWeakHost, setWeakHost, strongHostFile = oldNics, oldQuery, oldSet, oldFile
		strongHostNow = oldNow
	})
	return h
}

// plug adds adapters with weak host send on, given as "family index".
func (h *fakeHost) plug(keys ...string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, k := range keys {
		h.settings[k] = hostOn
		n, _ := strconv.Atoi(strings.Fields(k)[1])
		if !slices.ContainsFunc(h.found, func(f nics.Nic) bool { return f.Index == n }) {
			h.found = append(h.found, nics.Nic{Index: n})
		}
	}
}

// later moves the clock.
func (h *fakeHost) later(d time.Duration) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.now = h.now.Add(d)
}

func (h *fakeHost) lastQuery() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.queries[len(h.queries)-1]
}

// query prints what Get-NetIPInterface does, and like it fails if an adapter is gone.
func (h *fakeHost) query(ctx context.Context, idx []string) (string, error) {
	h.mu.Lock()
	h.queries = append(h.queries, idx)
	hook := h.onQuery
	h.mu.Unlock()
	if hook != nil {
		if err := hook(ctx); err != nil {
			return "", err
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	var out strings.Builder
	var err error
	for _, i := range idx {
		there := false
		for _, fam := range []string{"IPv4", "IPv6"} {
			if s, ok := h.settings[strings.ToLower(fam)+" "+i]; ok {
				there = true
				f := strings.Fields(strings.NewReplacer("weakhostsend=", "", "forwarding=", "",
					"enabled", "Enabled", "disabled", "Disabled").Replace(s))
				out.WriteString(fam + " " + i + " " + f[0] + " " + f[1] + "\r\n")
			}
		}
		if !there {
			err = errors.New("exit status 1")
		}
	}
	return out.String(), err
}

func (h *fakeHost) set(fam, idx, weak, fwd string) error {
	key, to := fam+" "+idx, weak+" "+fwd
	h.mu.Lock()
	hook := h.onSet
	h.mu.Unlock()
	if hook != nil {
		if err := hook(key, to); err != nil {
			return err
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.settings[key] = to
	return nil
}

func (h *fakeHost) hooks(onQuery func(context.Context) error, onSet func(key, to string) error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onQuery, h.onSet = onQuery, onSet
}

func (h *fakeHost) want(t *testing.T, when, key, want string) {
	t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	if got := h.settings[key]; got != want {
		t.Fatalf("%s: %s has %q, want %q", when, key, got, want)
	}
}

func (h *fakeHost) queryCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.queries)
}

// startSession is startStrongHost without its ticker, so a test decides when a sync runs.
func startSession() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	strongHost.mu.Lock()
	strongHost.cancel = cancel
	strongHost.mu.Unlock()
	strongHost.work.Lock()
	strongHost.checked, strongHost.restore, strongHost.warned = map[int]bool{99: true}, nil, map[string]bool{}
	strongHost.tried, strongHost.wait, strongHost.retryAt = map[int]bool{}, 0, time.Time{}
	strongHost.work.Unlock()
	return ctx
}

func finishes(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { f(); close(done) }()
	waitFor(t, what, done)
}

func waitFor(t *testing.T, what string, c <-chan struct{}) {
	t.Helper()
	select {
	case <-c:
	case <-time.After(10 * time.Second):
		t.Fatalf("%s: still waiting after 10 seconds", what)
	}
}

func TestStrongHostRetriesAfterAFailedQuery(t *testing.T) {
	h := newFakeHost(t, "ipv4 14")
	var log bytes.Buffer
	logx.SetOutput(&log)
	t.Cleanup(func() { logx.SetOutput(os.Stdout) })
	h.hooks(func(context.Context) error { return errors.New("exit status 1") }, nil)
	s := startSession()
	syncStrongHost(s)
	h.later(5 * time.Second)
	syncStrongHost(s)
	if n := strings.Count(log.String(), "warning:"); n != 1 {
		t.Fatalf("warned %d times for the same failure:\n%s", n, log.String())
	}

	h.hooks(nil, nil)
	h.later(10 * time.Second)
	syncStrongHost(s)
	h.want(t, "after the retry", "ipv4 14", hostOff)

	h.later(time.Hour)
	n := h.queryCount()
	syncStrongHost(s)
	if h.queryCount() != n {
		t.Fatal("asked again about an adapter that is done")
	}
	stopStrongHost()
	h.want(t, "after stop", "ipv4 14", hostOn)
}

func TestStrongHostRetriesOnlyTheAdapterNetshFailedOn(t *testing.T) {
	h := newFakeHost(t, "ipv4 14", "ipv6 14", "ipv4 15")
	h.hooks(nil, func(key, _ string) error {
		if key == "ipv6 14" {
			return errors.New("netsh failed")
		}
		return nil
	})
	s := startSession()
	syncStrongHost(s)
	h.want(t, "first sync", "ipv4 14", hostOff)
	h.want(t, "first sync", "ipv4 15", hostOff)
	h.want(t, "first sync", "ipv6 14", hostOn)

	h.hooks(nil, nil)
	h.later(5 * time.Second)
	syncStrongHost(s)
	h.want(t, "after the retry", "ipv6 14", hostOff)
	if got := h.lastQuery(); !slices.Equal(got, []string{"14"}) {
		t.Fatalf("the retry asked about %v, want only 14", got)
	}
	stopStrongHost()
	for _, k := range []string{"ipv4 14", "ipv6 14", "ipv4 15"} {
		h.want(t, "after stop", k, hostOn)
	}
}

// An adapter unplugged between listing and asking makes the command fail, but the others were answered.
func TestStrongHostUsesTheAnswersOfAPartlyFailedQuery(t *testing.T) {
	h := newFakeHost(t, "ipv4 14", "ipv4 15")
	delete(h.settings, "ipv4 15")
	s := startSession()
	syncStrongHost(s)
	h.want(t, "first sync", "ipv4 14", hostOff)

	h.plug("ipv4 15")
	h.later(5 * time.Second)
	syncStrongHost(s)
	h.want(t, "back again", "ipv4 15", hostOff)
}

// With an error, a missing family may just not have been printed, so that adapter is asked about again.
func TestStrongHostNeedsBothFamiliesAfterAnError(t *testing.T) {
	h := newFakeHost(t, "ipv4 14", "ipv6 14", "ipv4 15", "ipv4 16")
	delete(h.settings, "ipv4 16")
	s := startSession()
	syncStrongHost(s)
	h.want(t, "first sync", "ipv4 15", hostOff)

	h.plug("ipv6 15", "ipv4 16")
	h.later(5 * time.Second)
	syncStrongHost(s)
	if got := h.lastQuery(); !slices.Equal(got, []string{"15", "16"}) {
		t.Fatalf("the retry asked about %v, want 15 and 16", got)
	}
	h.want(t, "after the retry", "ipv6 15", hostOff)

	// No error now, so one family is the whole answer for 16.
	h.later(time.Hour)
	n := h.queryCount()
	syncStrongHost(s)
	if h.queryCount() != n {
		t.Fatalf("asked again about %v", h.lastQuery())
	}
}

func TestStrongHostRetriesLessAndLessOften(t *testing.T) {
	h := newFakeHost(t, "ipv4 14")
	h.hooks(func(context.Context) error { return errors.New("exit status 1") }, nil)
	s := startSession()
	syncStrongHost(s)
	retriesAfter := func(secs int) {
		t.Helper()
		n := h.queryCount()
		h.later(time.Duration(secs-1) * time.Second)
		syncStrongHost(s)
		if h.queryCount() != n {
			t.Fatalf("retried before %d seconds", secs)
		}
		h.later(time.Second)
		syncStrongHost(s)
		if h.queryCount() != n+1 {
			t.Fatalf("no retry after %d seconds", secs)
		}
	}
	for _, secs := range []int{5, 10, 20, 40, 80, 160, 300, 300, 300} {
		retriesAfter(secs)
	}

	h.plug("ipv4 15") // checked at once, and the waiting starts over
	n := h.queryCount()
	syncStrongHost(s)
	if h.queryCount() != n+1 || !slices.Equal(h.lastQuery(), []string{"14", "15"}) {
		t.Fatalf("a new adapter was not checked at once: %v", h.lastQuery())
	}
	retriesAfter(5)
	h.hooks(nil, nil)
	retriesAfter(10)
	h.want(t, "after the last retry", "ipv4 14", hostOff)
	h.want(t, "after the last retry", "ipv4 15", hostOff)
}

// Pausing while PowerShell runs must not wait for it, and the sync must not change anything afterwards.
func TestStopEndsARunningStrongHostQuery(t *testing.T) {
	h := newFakeHost(t, "ipv4 14")
	asking := make(chan struct{})
	release := make(chan struct{})
	h.hooks(func(ctx context.Context) error {
		close(asking)
		select {
		case <-ctx.Done():
		case <-release:
		}
		return nil // it had answered already
	}, nil)
	s := startSession()
	synced := make(chan struct{})
	go func() { syncStrongHost(s); close(synced) }()
	t.Cleanup(func() { close(release); <-synced })
	waitFor(t, "query", asking)
	finishes(t, "stop", stopStrongHost)
	waitFor(t, "sync", synced)
	h.want(t, "after stop", "ipv4 14", hostOn)
	if _, err := os.Stat(strongHostFile); !os.IsNotExist(err) {
		t.Fatalf("the note is still there: %v", err)
	}
}

// A stop that lands while netsh is changing an adapter puts that adapter back too, leaves the next
// one alone, and a restart right after it starts from the original settings.
func TestStopAndRestartDuringAStrongHostChange(t *testing.T) {
	h := newFakeHost(t, "ipv4 14", "ipv4 15")
	changing, release := make(chan struct{}), make(chan struct{})
	started := sync.OnceFunc(func() { close(changing) })
	letGo := sync.OnceFunc(func() { close(release) })
	t.Cleanup(letGo)
	h.hooks(nil, func(key, to string) error {
		if to == hostOff {
			if key != "ipv4 14" {
				t.Errorf("changed %s after stop", key)
			}
			if b, _ := os.ReadFile(strongHostFile); string(b) != "ipv4 14 "+hostOn {
				t.Errorf("the note before the change is %q", b)
			}
			started()
			<-release
		}
		return nil
	})
	s := startSession()
	synced := make(chan struct{})
	go func() { syncStrongHost(s); close(synced) }()
	waitFor(t, "netsh", changing)
	stopped := make(chan struct{})
	go func() { stopStrongHost(); close(stopped) }()
	waitFor(t, "stop reaching the sync", s.Done())
	letGo()
	waitFor(t, "stop", stopped)
	waitFor(t, "sync", synced)
	h.want(t, "after stop", "ipv4 14", hostOn)
	h.want(t, "after stop", "ipv4 15", hostOn)

	h.hooks(nil, nil)
	s2 := startSession()
	syncStrongHost(s) // a late tick of the stopped run
	h.want(t, "late tick", "ipv4 14", hostOn)
	syncStrongHost(s2)
	h.want(t, "restarted", "ipv4 14", hostOff)
	h.want(t, "restarted", "ipv4 15", hostOff)
	stopStrongHost()
	h.want(t, "after the second stop", "ipv4 14", hostOn)
	h.want(t, "after the second stop", "ipv4 15", hostOn)
}

func TestOverlappingStrongHostSyncs(t *testing.T) {
	h := newFakeHost(t, "ipv4 14", "ipv6 14", "ipv4 15")
	s := startSession()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { syncStrongHost(s) })
	}
	finishes(t, "syncs", wg.Wait)
	if n := h.queryCount(); n != 1 {
		t.Fatalf("%d queries, want 1", n)
	}
	stopStrongHost()
	for _, k := range []string{"ipv4 14", "ipv6 14", "ipv4 15"} {
		h.want(t, "after stop", k, hostOn)
	}
}

// A netsh that fails after changing something must not make the retry note the changed settings.
func TestStrongHostKeepsTheFirstNoteOnARetry(t *testing.T) {
	const both = "weakhostsend=enabled forwarding=enabled"
	h := newFakeHost(t, "ipv4 14")
	h.settings["ipv4 14"] = both
	h.hooks(nil, func(key, _ string) error {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.settings[key] = "weakhostsend=disabled forwarding=enabled"
		return errors.New("netsh failed")
	})
	s := startSession()
	syncStrongHost(s)
	h.hooks(nil, nil)
	h.later(5 * time.Second)
	syncStrongHost(s)
	h.want(t, "after the retry", "ipv4 14", hostOff)
	stopStrongHost()
	h.want(t, "after stop", "ipv4 14", both)
}
