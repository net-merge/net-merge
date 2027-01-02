package engine

import (
	"math"
	"math/rand/v2"
	"net"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"net-merge/internal/nics"
)

// Family selects which address of a NIC a flow is pinned to. Load, speed and health are tracked
// per family because one link can behave very differently over each (e.g. a carrier hotspot that
// is fast over native IPv6 and slow over translated IPv4).
type Family int

const (
	Fam4 Family = iota
	Fam6
)

// linkState is the result of the internet probe: new adapters are "unknown" (still preferred
// over dead ones, so a probe that can't run never causes an outage) until the first probe lands.
type linkState int

const (
	stateUnknown linkState = iota
	stateUp
	stateDown
)

func (l linkState) String() string {
	return [...]string{"checking", "up", "no internet"}[l]
}

type slotAddr struct{ ip4, ip6 net.IP }

// Slot is a NIC plus its live counters. Counters are atomic so the data path never takes a lock.
type Slot struct {
	Name  string
	key   string
	index atomic.Int64 // the OS interface index, refreshed by Update; read it with Index
	addr  atomic.Pointer[slotAddr]

	active, total, failed atomic.Int64 // active is across families (idle check on removal)
	actF                  [2]atomic.Int64
	bytesIn, bytesOut     [2]atomic.Int64
	probing               [2]atomic.Bool
	limit                 atomic.Pointer[limitPair] // nil = unlimited; see limit.go
	phone                 atomic.Bool               // a phone sharing its mobile data; see phone.go

	// guarded by Scheduler.mu
	weight          [2]float64
	present         bool
	state           [2]linkState
	lastProbe       [2]time.Time
	heard           [2]time.Time     // the last tick that saw data arrive, see probeDue
	suspect         [2]bool          // a connection timed out: probe now, see Suspect
	timedOut        [2]time.Time     // when a connection in this family last timed out, see SetState
	suspectWait     [2]time.Duration // see Suspect
	probedSuspect   [2]bool          // the probe in flight was brought forward by Suspect
	recheck         [2]bool          // a failed probe was set aside as the link was busy: probe again soon
	heat            time.Duration
	cooling         bool // held at the cool rate, see cool
	downUntil       [2]time.Time
	lastIn, lastOut [2]int64
	rateIn, rateOut [2]float64       // bytes/s over the last tick
	peak            [2]float64       // observed capacity: max recent rateIn+rateOut
	peakUpload      [2]bool          // direction of the last rising sample
	slowFor         [2]time.Duration // sustained slowdown across several TCP transfers
	steadyFor       [2]time.Duration // multiple transfers sustaining the measured rate
	flows           [2]map[*flowActivity]struct{}
	idleFlows       [2]int64 // tracked sockets with no recent traffic, counted by Tick
	udpFlows        [2]map[*udpFlowActivity]struct{}
	gameActive      bool
	slowTransfers   [2]int           // recent bulk transfers that slowed together
	trialIn         [2]time.Duration // until one new transfer can test a slow link

	// The adapter's total traffic from the OS's counters (all apps, not only net-merge's flows).
	linkIn, linkOut         uint64
	linkRateIn, linkRateOut float64
	linkPrimed              bool
}

// flowActivity separates recent data transfer from long-lived idle sockets. Byte
// accounting is lock-free; membership and sampled activity are guarded by mu.
type flowActivity struct {
	bytes    atomic.Int64
	last     int64
	idle     time.Duration
	bulkRate float64
	slowFor  time.Duration
}

const (
	flowIdleAfter = 2 * time.Second
	dropFactor    = 4
)

// A socket with no data is usually idle. Remember a sharp fall from a
// bulk transfer long enough to distinguish a stall from an idle socket.
// A delayed tick counts as one sample. Forget old stalls after one normal
// probe interval so idle sockets cannot sideline a link indefinitely.
func (a *flowActivity) sampleProgress(rate float64, dt time.Duration) {
	if a.bulkRate < standbyRate || rate*dropFactor >= a.bulkRate ||
		(rate < 8<<10 && a.slowFor >= probeEveryUp) {
		a.bulkRate, a.slowFor = rate, 0
		return
	}
	a.slowFor += min(dt, time.Second)
}

func (a *flowActivity) slowed() bool { return a.slowFor >= flowIdleAfter }

func (s *Scheduler) track(sl *Slot, f Family) *flowActivity {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := &flowActivity{}
	if sl.flows[f] == nil {
		sl.flows[f] = make(map[*flowActivity]struct{})
	}
	sl.flows[f][a] = struct{}{}
	return a
}

func (s *Scheduler) untrack(sl *Slot, f Family, a *flowActivity) {
	s.mu.Lock()
	if _, tracked := sl.flows[f][a]; tracked {
		if a.idle >= flowIdleAfter {
			sl.idleFlows[f]--
		}
		if a.slowed() {
			sl.slowTransfers[f]--
		}
	}
	delete(sl.flows[f], a)
	// A batch may finish and another start between ticks. Give a lightly
	// loaded link a chance to be measured again immediately.
	if sl.steadyFor[f] != 0 && len(sl.flows[f])-int(sl.idleFlows[f]) < 2 {
		sl.steadyFor[f] = 0
		if s.auto && sl.limit.Load() == nil {
			sl.weight[f] = math.Max(minWeight, sl.weight[f])
		}
	}
	s.mu.Unlock()
}

// trackUDP follows one socket for game detection. appPort is the application's own port: the tunnel
// opens a socket per destination, so who an application talks to is only seen across its sockets.
func (s *Scheduler) trackUDP(sl *Slot, f Family, appPort uint16) *udpFlowActivity {
	s.mu.Lock()
	defer s.mu.Unlock()
	app := s.apps[appPort]
	if app == nil {
		if s.apps == nil {
			s.apps = map[uint16]*appPeers{}
		}
		app = &appPeers{}
		s.apps[appPort] = app
	}
	app.sockets++
	u := &udpFlowActivity{app: app, appPort: appPort}
	if sl.udpFlows[f] == nil {
		sl.udpFlows[f] = make(map[*udpFlowActivity]struct{})
	}
	sl.udpFlows[f][u] = struct{}{}
	return u
}
func (s *Scheduler) untrackUDP(sl *Slot, f Family, u *udpFlowActivity) {
	s.mu.Lock()
	delete(sl.udpFlows[f], u)
	if u.app != nil {
		if u.app.sockets--; u.app.sockets == 0 {
			delete(s.apps, u.appPort)
		}
	}
	s.mu.Unlock()
}

func (sl *Slot) busy(f Family) int64 {
	// Connecting sockets already count in actF. Only subtract idle sockets,
	// without walking every open connection under the scheduler lock per dial.
	n := max(sl.actF[f].Load(), int64(len(sl.flows[f]))) - sl.idleFlows[f]
	// A previously idle connection may already be carrying a large
	// response again before Tick gets a chance to reset its idle time.
	if sl.idleFlows[f] > 0 && sl.bytesIn[f].Load()-sl.lastIn[f] >= standbyRate {
		for a := range sl.flows[f] {
			if a.idle >= flowIdleAfter && a.bytes.Load()-a.last >= standbyRate {
				n++
			}
		}
	}
	return n
}

func (sl *Slot) ip(f Family) net.IP {
	return sl.addr.Load().ip(f)
}

func (a *slotAddr) ip(f Family) net.IP {
	if f == Fam6 {
		return a.ip6
	}
	return a.ip4
}

// Index is the adapter's current OS interface index, which sockets are bound to (see
// nics.ForceEgress). An adapter that is unplugged and plugged back in can return under a new one
// while an old flow still holds its slot, so Update refreshes it. The data path and Tick read it
// without taking s.mu, hence the atomic.
func (sl *Slot) Index() int { return int(sl.index.Load()) }

type SlotStats struct {
	Name              string
	IP                string
	IP6               string
	State             string // IPv4 probe state, "-" if the adapter has no IPv4
	State6            string
	Weight, Weight6   float64
	Present           bool
	Active, Total     int64
	Failed            int64
	BytesIn, BytesOut int64
	RateIn, RateOut   float64 // through net-merge, both families summed (bytes/s)
	LinkIn, LinkOut   float64 // through the adapter by any app, from the OS's counters (bytes/s)
	Peak, Peak6       float64
	LimitMbps         float64 // cap in Mbit/s, 0 = unlimited
	Phone             bool    // a phone sharing its mobile data
	CoolMbps          float64 // Mbit/s the phone saver holds it to right now, 0 = not held
}

// Scheduler uses weighted least-busy-flows per address family. Automatic mode
// discounts idle TCP sockets; static mode
// retains weighted least-open-flows. Data transfer accounting stays lock-free.
type Scheduler struct {
	mu       sync.Mutex
	slots    []*Slot
	auto     bool
	gameMode bool
	apps     map[uint16]*appPeers // UDP peers per application port, guarded by mu
	limits   map[string]float64   // adapter name -> Mbit/s, 0 or absent = unlimited
	now      func() time.Time

	coolOn   atomic.Bool // phone cooling, opt-in, see phone.go
	coolMbps float64     // what a phone is held to after heavy use, 0 = never

	check atomic.Pointer[InternetCheck] // what probes connect to; nil = CheckDefault, see probe.go
}

func NewScheduler(nics []nics.Nic) *Scheduler {
	s := &Scheduler{now: time.Now, coolMbps: DefaultCoolMbps}
	s.Update(nics)
	return s
}

// SetAuto makes Tick derive weights from observed throughput instead of the static ones.
func (s *Scheduler) SetAuto(on bool)     { s.mu.Lock(); s.auto = on; s.mu.Unlock() }
func (s *Scheduler) SetGameMode(on bool) { s.mu.Lock(); s.gameMode = on; s.mu.Unlock() }
func (s *Scheduler) GameMode() bool      { s.mu.Lock(); defer s.mu.Unlock(); return s.gameMode }

// SetLimit caps an adapter at mbitPerSec Mbit/s across all of its flows and both address families;
// 0 removes the cap. Saved in the scheduler, so an adapter that is unplugged and comes back keeps it.
func (s *Scheduler) SetLimit(name string, mbitPerSec float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.limits == nil {
		s.limits = map[string]float64{}
	}
	if mbitPerSec <= 0 {
		delete(s.limits, name)
	} else {
		s.limits[name] = mbitPerSec
	}
	for _, sl := range s.slots {
		if sl.key == name {
			s.applyLimit(sl)
		}
	}
}

// SetLimits replaces every cap, e.g. with what was saved on disk at startup.
func (s *Scheduler) SetLimits(limits map[string]float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.limits = make(map[string]float64, len(limits))
	for name, mbitPerSec := range limits {
		if name != "" && mbitPerSec > 0 {
			s.limits[name] = mbitPerSec
		}
	}
	for _, sl := range s.slots {
		s.applyLimit(sl)
	}
}

// Limits returns the caps by adapter name in Mbit/s, for saving and for `net-merge status`.
func (s *Scheduler) Limits() map[string]float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]float64, len(s.limits))
	for name, mbitPerSec := range s.limits {
		out[name] = mbitPerSec
	}
	return out
}

func normAddr(n nics.Nic) *slotAddr {
	a := &slotAddr{}
	if n.IP != nil {
		a.ip4 = n.IP.To4()
	}
	if n.IP6 != nil && n.IP6.To4() == nil {
		a.ip6 = n.IP6
	}
	return a
}

// Update applies a re-scan: keeps counters of known NICs, picks up changed addresses (DHCP
// renewal, a new IPv6 prefix) and a changed interface index (an adapter plugged back in), adds new
// ones (a tether plugged in later), and drops vanished ones once their last flow ends. Adapters are
// keyed by name.
func (s *Scheduler) Update(nics []nics.Nic) {
	s.mu.Lock()
	defer s.mu.Unlock()
	present := make(map[string]bool, len(nics))
	for _, n := range nics {
		present[n.Name] = true
		na := normAddr(n)
		var found *Slot
		for _, sl := range s.slots {
			if sl.key == n.Name {
				found = sl
				break
			}
		}
		if found == nil {
			sl := &Slot{Name: n.Name, key: n.Name, weight: [2]float64{n.Weight, n.Weight}, present: true}
			sl.index.Store(int64(n.Index))
			sl.addr.Store(na)
			sl.phone.Store(n.Phone)
			s.applyLimit(sl)
			s.slots = append(s.slots, sl)
			continue
		}
		reconnected := !found.present || found.Index() != n.Index
		if reconnected {
			// A returning link needs a fresh baseline for the OS byte counters.
			found.index.Store(int64(n.Index))
			found.linkPrimed = false
			found.linkRateIn, found.linkRateOut = 0, 0
		}
		found.phone.Store(n.Phone)
		if !s.auto {
			found.weight = [2]float64{n.Weight, n.Weight}
		}
		old := found.addr.Load()
		for _, f := range []Family{Fam4, Fam6} {
			changed := !old.ip4.Equal(na.ip4)
			if f == Fam6 {
				changed = !old.ip6.Equal(na.ip6)
			}
			if reconnected || changed {
				// A reconnected tether may come back with exactly the same IP.
				// Clear lastProbe so SetState ignores any old probe still in flight.
				found.state[f] = stateUnknown
				found.lastProbe[f], found.downUntil[f] = time.Time{}, time.Time{}
				found.heard[f], found.timedOut[f] = time.Time{}, time.Time{}
				found.suspect[f], found.probedSuspect[f], found.recheck[f] = false, false, false
				found.suspectWait[f] = 0
				found.rateIn[f], found.rateOut[f] = 0, 0
				found.lastIn[f], found.lastOut[f] = found.bytesIn[f].Load(), found.bytesOut[f].Load()
				found.peak[f] = 0
				found.peakUpload[f], found.slowFor[f] = false, 0
				found.steadyFor[f] = 0
				if s.auto {
					found.weight[f] = 1
				}
			}
		}
		if reconnected || !old.ip4.Equal(na.ip4) || !old.ip6.Equal(na.ip6) {
			found.addr.Store(na)
		}
	}
	kept := s.slots[:0]
	for _, sl := range s.slots {
		sl.present = present[sl.key]
		if sl.present || sl.active.Load() > 0 {
			kept = append(kept, sl)
		}
	}
	s.slots = kept
}

// A NIC counts as measured once it has carried this much (bytes/s, about 0.4 Mbit/s).
const minMeasuredPeak = 50_000

// The normal automatic weight floor. Throughput only shows what a link was asked for: a link that carried
// web pages while another carried a download looks 100x slower without being so. At 0.5 the
// "slower" link still gets every third new flow, so a wrong estimate is corrected by real traffic
// within seconds. (At 0.05 it needed twenty busy flows on the other link, which in practice meant
// never: one unlucky early sample switched a link off for good, until merging was paused.)
const minWeight = 0.5

// A single slow server, idle sockets and a switch from downloading to
// uploading are poor evidence that the link itself got slower. Require
// several samples with multiple transfers still making progress.
const slowdownWindow = 3 * time.Second

// Require a fair share of busy flows to start, then allow new connections to
// move away. Separate entry and recovery thresholds avoid switching back and
// forth when the rate hovers around the cutoff.
func (sl *Slot) sampleTransfers(f Family, dt time.Duration, moving int, fairShare bool) {
	in, out := sl.rateIn[f], sl.rateOut[f]
	// A late tick is still just one sample.
	step := min(dt, time.Second)
	parallel := moving >= 2 && sl.limit.Load() == nil && (sl.peak[f] == 0 || (out > in) == sl.peakUpload[f])
	if parallel && in+out >= minMeasuredPeak && in+out >= 0.6*sl.peak[f] {
		sl.steadyFor[f] = min(slowdownWindow, sl.steadyFor[f]+step)
	} else {
		sl.steadyFor[f] = 0
	}
	confirmed := sl.slowFor[f] >= slowdownWindow
	threshold := 0.4
	if confirmed {
		threshold = 0.6
	}
	if !parallel || (!confirmed && !fairShare) || in+out >= threshold*sl.peak[f] {
		sl.slowFor[f] = 0
		return
	}
	sl.slowFor[f] = min(slowdownWindow, sl.slowFor[f]+step)
}

func (sl *Slot) usable(f Family, now time.Time) bool {
	return sl.present && sl.ip(f) != nil && sl.state[f] != stateDown && !now.Before(sl.downUntil[f])
}

// Tick samples flow activity and throughput per family. Automatic weights follow
// smoothed capacity estimates. Until all links are measured,
// weights stay equal. Quiet links retain capacity, while stale low estimates
// recover up to half the best link's capacity so they can be measured again.
func (s *Scheduler) Tick(dt time.Duration) {
	if dt <= 0 {
		return
	}
	// nics.Octets calls into the OS, so read the counters on a snapshot of the slots without s.mu
	// (it would stall AcquireFor and Update) and take the lock only to store the results.
	s.mu.Lock()
	slots := append([]*Slot(nil), s.slots...)
	s.mu.Unlock()

	type sample struct {
		index   int
		in, out uint64
		ok      bool
	}

	samples := make([]sample, len(slots))
	for i, sl := range slots {
		index := sl.Index()
		in, out, ok := nics.Octets(index)
		samples[i] = sample{index, in, out, ok}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for _, app := range s.apps {
		app.playing = nil
	}
	for _, sl := range s.slots {
		sl.gameActive = false
		sl.slowTransfers = [2]int{}
		for _, f := range []Family{Fam4, Fam6} {
			for u := range sl.udpFlows[f] {
				if u.isGameLike(now) {
					sl.gameActive = true
					if app := s.apps[u.appPort]; app != nil {
						app.playing = sl
					}
				}
			}
		}
	}
	sec := dt.Seconds()
	for i, sl := range slots {
		in, out, ok := samples[i].in, samples[i].out, samples[i].ok
		if !sl.present || !ok || sl.Index() != samples[i].index {
			sl.linkRateIn, sl.linkRateOut, sl.linkPrimed = 0, 0, false
			continue
		}
		if sl.linkPrimed && in >= sl.linkIn && out >= sl.linkOut { // counters can reset when an adapter reconnects
			sl.linkRateIn = float64(in-sl.linkIn) / sec
			sl.linkRateOut = float64(out-sl.linkOut) / sec
		}
		sl.linkIn, sl.linkOut, sl.linkPrimed = in, out, true
	}
	activity := make([]struct {
		moving int
		idle   bool
	}, len(s.slots))
	for _, f := range []Family{Fam4, Fam6} {
		var maxPeak float64
		var steadyDown, steadyUp float64
		live, measured := 0, true
		clear(activity)
		// How many flows each link is moving data on, and the average over the live links.
		var busySum, busyN int64
		for i, sl := range s.slots {
			sl.idleFlows[f] = 0
			for a := range sl.flows[f] {
				n := a.bytes.Load()
				a.sampleProgress(float64(n-a.last)/sec, dt)
				if a.slowed() {
					sl.slowTransfers[f]++
				}
				if n != a.last {
					if float64(n-a.last) >= (8<<10)*sec { // ignore keepalives and small requests
						activity[i].moving++
					}
					a.idle = 0
				} else {
					a.idle += dt
					if a.idle >= flowIdleAfter {
						sl.idleFlows[f]++
					}
				}
				a.last = n
			}
			// Two server-limited downloads could mimic a slow link. Let one
			// new flow try it again each probe interval, even if they persist.
			if sl.slowTransfers[f] < 2 {
				sl.trialIn[f] = probeEveryUp
			} else {
				sl.trialIn[f] = max(0, sl.trialIn[f]-min(dt, time.Second))
			}
			if sl.usable(f, now) {
				busySum += sl.busy(f)
				busyN++
			}
		}
		for i, sl := range s.slots {
			in, out := sl.bytesIn[f].Load(), sl.bytesOut[f].Load()
			sl.rateIn[f] = float64(in-sl.lastIn[f]) / sec
			sl.rateOut[f] = float64(out-sl.lastOut[f]) / sec
			if in != sl.lastIn[f] {
				sl.heard[f] = now
			}
			sl.lastIn[f], sl.lastOut[f] = in, out
			r := sl.rateIn[f] + sl.rateOut[f]
			// A link that was given fewer busy flows than the others only shows what those flows
			// asked for, not what the link can do. Letting that lower its estimate starves it: a lower
			// weight brings fewer flows, which keep the estimate low, for good. So a falling sample only
			// counts on a link carrying at least its share; a rising one always does (a link can't move
			// more than it can carry).
			fairShare := busyN == 0 || sl.busy(f)*busyN >= busySum
			if s.auto && busyN > 1 && sl.usable(f, now) {
				sl.sampleTransfers(f, dt, activity[i].moving, fairShare)
			} else {
				sl.slowFor[f], sl.steadyFor[f] = 0, 0
			}
			if r >= minMeasuredPeak && r >= 0.05*sl.peak[f] && (r >= sl.peak[f] || fairShare) {
				if r >= sl.peak[f] {
					sl.peakUpload[f] = sl.rateOut[f] > sl.rateIn[f]
				}
				if sl.peak[f] == 0 {
					sl.peak[f] = r
				} else {
					// Fast but smoothed growth, slower decay. Neither a single burst
					// nor a quiet tick should abruptly invert link preference.
					tau := 2.0
					if r < sl.peak[f] {
						tau = 30
					}
					sl.peak[f] += (r - sl.peak[f]) * (1 - math.Exp(-sec/tau))
				}
			} else {
				activity[i].idle = true
			}
			sl.capPeak(f)
			if !sl.usable(f, now) {
				continue
			}
			live++
			maxPeak = math.Max(maxPeak, sl.weightPeak(f))
			if sl.steadyFor[f] >= slowdownWindow {
				if sl.peakUpload[f] {
					steadyUp = math.Max(steadyUp, sl.peak[f])
				} else {
					steadyDown = math.Max(steadyDown, sl.peak[f])
				}
			}
		}
		// An idle link may have a pessimistic estimate. Let it recover, but never
		// raise it above half the best link just because no traffic is flowing.
		for i, sl := range s.slots {
			if activity[i].idle && sl.usable(f, now) && sl.peak[f] > 0 {
				sl.peak[f] = math.Min(sl.peak[f]*1.03, math.Max(sl.peak[f], 0.5*maxPeak))
				sl.capPeak(f)
			}
		}
		for _, sl := range s.slots {
			if sl.usable(f, now) && sl.weightPeak(f) == 0 {
				measured = false
				break
			}
		}
		if !s.auto {
			continue
		}
		for _, sl := range s.slots {
			if !sl.present || sl.ip(f) == nil {
				continue
			}
			if !sl.usable(f, now) || live < 2 || !measured || maxPeak <= 0 {
				sl.weight[f] = 1
			} else {
				floor := minWeight
				peer := steadyDown
				if sl.peakUpload[f] {
					peer = steadyUp
				}
				// The normal floor overbooks a healthy 4:1 pair at 2:1.
				// Trust the measured ratio only while both links sustain
				// parallel transfers in the same direction.
				if sl.slowFor[f] >= slowdownWindow || sl.steadyFor[f] >= slowdownWindow && peer == maxPeak {
					floor = 0.05
				} else if lim := sl.limitMbps(); lim > 0 { // slow because capped: the floor must not lift it
					floor = math.Max(0.05, math.Min(minWeight, lim*bytesPerMbit/maxPeak))
				}
				sl.weight[f] = math.Max(floor, sl.weightPeak(f)/maxPeak)
			}
		}
	}
	for _, sl := range s.slots {
		s.cool(sl, dt)
	}
}

// A cap below the measurement threshold can never produce a qualifying
// sample. Use that bound for scheduling only, so it doesn't disable automatic
// weights on every other adapter or become a learned speed once uncapped.
func (sl *Slot) weightPeak(f Family) float64 {
	if sl.peak[f] >= minMeasuredPeak {
		// Temporarily schedule against delivered throughput. Keep the learned
		// capacity so a recovery can take effect on the very next tick.
		if sl.slowFor[f] >= slowdownWindow {
			return math.Max(minMeasuredPeak, sl.rateIn[f]+sl.rateOut[f])
		}
		return sl.peak[f]
	}
	if ceiling := sl.limitMbps() * bytesPerMbit; ceiling > 0 && ceiling < minMeasuredPeak {
		return ceiling
	}
	return 0
}

// capPeak keeps a capped link's estimate at its cap, and a cooling phone's at the cool rate (cool
// installs it as the cap). The link can't carry more, yet its estimate would creep up: its low
// weight gives it fewer busy flows than the others, so its falling samples are set aside (see
// fairShare), and each one set aside lets the idle recovery raise the estimate by 3%, until the
// capped link got a third of the new flows and each of them crawled. The caller holds s.mu.
func (sl *Slot) capPeak(f Family) {
	if lim := sl.limitMbps(); lim > 0 {
		sl.peak[f] = math.Min(sl.peak[f], lim*bytesPerMbit)
	}
}

// Acquire picks an IPv4 NIC for a new flow, skipping the ones in skip. The caller must Release it.
func (s *Scheduler) Acquire(skip map[string]struct{}) *Slot { return s.AcquireFor(Fam4, skip) }
func (s *Scheduler) Release(sl *Slot)                       { s.ReleaseFor(sl, Fam4) }

// AcquireFor picks a NIC that has an address of the given family.
func (s *Scheduler) AcquireFor(f Family, skip map[string]struct{}) *Slot {
	sl, _ := s.acquire(f, skip, 0)
	return sl
}

// AcquireUDP is AcquireFor for a new UDP socket of the application whose own port is appPort.
// In Game Mode, while that application plays a game or call on one link, its new sockets stay on
// that link: they are the same game reaching a new peer, relay or voice server, which would
// otherwise go out through another link with another public address and latency.
func (s *Scheduler) AcquireUDP(f Family, skip map[string]struct{}, appPort uint16) *Slot {
	sl, _ := s.acquire(f, skip, appPort)
	return sl
}

// A dial takes the address and interface index together under the lock. Update
// replaces the address pair on reconnect, even if the IPs haven't changed.
type dialPath struct {
	addr              *slotAddr
	index, candidates int
}

// acquire picks a NIC and counts untried candidates, including the chosen one,
// so a TCP dial can leave time for failover. appPort is the UDP application's port, or 0.
func (s *Scheduler) acquire(f Family, skip map[string]struct{}, appPort uint16) (*Slot, dialPath) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	// Tiers: 0 = probed up, 1 = not probed yet, 2 = probe failed or link error cooldown.
	// Only the best non-empty tier is used, so a dead tether gets no flows but, if every NIC
	// looks dead, flows still go somewhere rather than nowhere.
	var local [4]*Slot // the common case stays on the stack
	pool := local[:0]
	bestTier, candidates := 3, 0
	for _, sl := range s.slots {
		if !sl.present || sl.ip(f) == nil {
			continue
		}
		if _, no := skip[sl.key]; no {
			continue
		}
		t := 1
		switch {
		case now.Before(sl.downUntil[f]) || sl.state[f] == stateDown:
			t = 2
		case sl.state[f] == stateUp:
			t = 0
		}
		if t < 2 {
			candidates++
		}
		if t < bestTier {
			bestTier, pool = t, pool[:0]
		}
		if t == bestTier {
			pool = append(pool, sl)
		}
	}
	if len(pool) == 0 {
		return nil, dialPath{}
	}
	if candidates == 0 {
		candidates = len(pool) // every adapter looks down, so try each as a last resort
	}
	var best *Slot
	if s.gameMode && appPort != 0 {
		if app := s.apps[appPort]; app != nil && slices.Contains(pool, app.playing) {
			best = app.playing // the game's own new socket: stay with the game
		}
	}
	if best == nil {
		if s.gameMode { // keep new flows off a link with a game or call, if another can take them
			if free := slices.DeleteFunc(slices.Clone(pool), func(sl *Slot) bool { return sl.gameActive }); len(free) > 0 {
				pool = free
			}
		}
		if s.auto && len(pool) > 1 {
			pool = preferProgress(pool, f)
		}
		pool = s.standby(pool, f)
		// Random start so ties don't resonate with the arrival pattern (a rotating counter can
		// lock onto e.g. "every third flow is a short DNS-like one" and starve an adapter).
		start := rand.IntN(len(pool))
		bestScore := math.Inf(1)
		for i := range pool {
			sl := pool[(start+i)%len(pool)]
			load := sl.actF[f].Load()
			if s.auto {
				load = sl.busy(f)
			}
			if score := float64(load+1) / sl.weight[f]; score < bestScore {
				best, bestScore = sl, score
			}
		}
	}
	if best.slowTransfers[f] >= 2 {
		best.trialIn[f] = probeEveryUp
	}
	best.active.Add(1)
	best.actF[f].Add(1)
	best.total.Add(1)
	return best, dialPath{best.addr.Load(), best.Index(), candidates}
}

// Only divert new flows when multiple transfers collapse together and
// another eligible link is still delivering data. Keep the learned speeds,
// probe state and fallback path intact. The pool belongs to this acquisition.
func preferProgress(pool []*Slot, f Family) []*Slot {
	var best float64
	var slowed bool
	for _, sl := range pool {
		if sl.slowTransfers[f] >= 2 {
			slowed = true
		} else if sl.limit.Load() == nil {
			best = max(best, sl.rateIn[f])
		}
	}
	if !slowed || best < standbyRate {
		return pool
	}
	return slices.DeleteFunc(pool, func(sl *Slot) bool {
		return sl.slowTransfers[f] >= 2 && sl.trialIn[f] > 0 && sl.limit.Load() == nil &&
			dropFactor*(sl.rateIn[f]+sl.rateOut[f]) < min(best, sl.peak[f])
	})
}

// V6Usable reports whether any adapter can currently carry IPv6.
func (s *Scheduler) V6Usable() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for _, sl := range s.slots {
		if sl.usable(Fam6, now) {
			return true
		}
	}
	return false
}

// V6CoversAll reports whether every adapter that can carry IPv4 can also carry IPv6, i.e. whether
// balancing IPv6 flows would use the same set of adapters as IPv4 does. If not, IPv6 would funnel
// everything onto the adapters that have it.
func (s *Scheduler) V6CoversAll() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	any6 := false
	now := s.now()
	for _, sl := range s.slots {
		has6 := sl.usable(Fam6, now)
		if has6 {
			any6 = true
		}
		if sl.usable(Fam4, now) && !has6 {
			return false
		}
	}
	return any6
}

func (s *Scheduler) ReleaseFor(sl *Slot, f Family) {
	sl.active.Add(-1)
	sl.actF[f].Add(-1)
}

// SetState records a probe result. A passing probe also clears any link-error cooldown. A failed
// one is set aside while the link is busy, as a full link answers too late to pass the probe, and
// the link is probed again soon (a phone's next probe would otherwise be minutes away).
//
// Data in the probed family proves that family works. Data in the other family only shows that
// the link is full, so it vouches for this family only until a real connection in it times out
// as well: IPv6 can stop routing while IPv4 is busy, and every new IPv6 flow sent there would
// wait for the connect timeout.
func (s *Scheduler) SetState(sl *Slot, f Family, up bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// probeDue stamps lastProbe before starting a probe and won't start another while
	// it's in flight. A reset in between means the address or the check has changed.
	if sl.probing[f].Load() && sl.lastProbe[f].IsZero() {
		return
	}
	failure := sl.probedSuspect[f] || s.now().Sub(sl.timedOut[f]) < timedOutMemory
	switch {
	case up:
		sl.state[f] = stateUp
		sl.downUntil[f] = time.Time{}
		sl.suspectResult(f, true)
	case sl.busyCarrying() && (sl.carrying(f) || !failure):
		sl.recheck[f] = true
		sl.probedSuspect[f] = false // says nothing either way
	default:
		sl.state[f] = stateDown
		sl.suspectResult(f, false)
	}
}

// A queued phone check may wait longer than this during backoff. In that
// case probedSuspect preserves the timeout until the check actually runs.
const timedOutMemory = 2 * probeEveryUp

// busyCarrying reports whether net-merge is moving real data over the link: receiving it, or
// sending it while the acknowledgements come back (about 1% or more, from the OS's counters).
// Apps that bypass net-merge are not counted, as the OS's counters alone also include LAN traffic.
// The caller holds Scheduler.mu.
func (sl *Slot) busyCarrying() bool {
	in := sl.rateIn[Fam4] + sl.rateIn[Fam6]
	out := sl.rateOut[Fam4] + sl.rateOut[Fam6]
	return in >= minMeasuredPeak || out >= minMeasuredPeak && sl.linkRateIn >= out/100
}

// carrying is busyCarrying for one address family. The OS's counters behind the acknowledgement
// check don't tell the families apart. Subtract known downloads on the other
// family before treating incoming bytes as ACKs. The caller holds Scheduler.mu.
func (sl *Slot) carrying(f Family) bool {
	ackIn := sl.linkRateIn - sl.rateIn[1-f]
	return sl.rateIn[f] >= minMeasuredPeak || sl.rateOut[f] >= minMeasuredPeak && ackIn >= sl.rateOut[f]/100
}

// Fail sidelines a NIC whose link itself is broken (for one address family).
func (s *Scheduler) Fail(sl *Slot, f Family, cooldown time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failLocked(sl, f, cooldown)
}

func (s *Scheduler) failLocked(sl *Slot, f Family, cooldown time.Duration) {
	// A local link error is stronger evidence than a timeout at a remote
	// server. Check again promptly, even on a phone in probe backoff.
	sl.suspectWait[f] = 0
	s.suspectLocked(sl, f)
	sl.downUntil[f] = s.now().Add(cooldown)
	sl.failed.Add(1)
}

func (s *Scheduler) Snapshot() []SlotStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]SlotStats, 0, len(s.slots))
	for _, sl := range s.slots {
		a := sl.addr.Load()
		st := SlotStats{
			Name: sl.Name, State: "-", State6: "-", Present: sl.present,
			Weight: sl.weight[Fam4], Weight6: sl.weight[Fam6],
			Active: sl.active.Load(), Total: sl.total.Load(), Failed: sl.failed.Load(),
			BytesIn:  sl.bytesIn[Fam4].Load() + sl.bytesIn[Fam6].Load(),
			BytesOut: sl.bytesOut[Fam4].Load() + sl.bytesOut[Fam6].Load(),
			RateIn:   sl.rateIn[Fam4] + sl.rateIn[Fam6], RateOut: sl.rateOut[Fam4] + sl.rateOut[Fam6],
			LinkIn: sl.linkRateIn, LinkOut: sl.linkRateOut,
			Peak: sl.peak[Fam4], Peak6: sl.peak[Fam6],
			LimitMbps: s.limits[sl.key], Phone: sl.phone.Load(),
		}
		if sl.cooling && (st.LimitMbps <= 0 || s.coolMbps < st.LimitMbps) {
			st.CoolMbps = s.coolMbps
		}
		if a.ip4 != nil {
			st.IP, st.State = a.ip4.String(), sl.state[Fam4].String()
		}
		if a.ip6 != nil {
			st.IP6, st.State6 = a.ip6.String(), sl.state[Fam6].String()
		}
		out = append(out, st)
	}
	return out
}
