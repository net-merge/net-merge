package engine

import (
	"net"
	"testing"
	"time"

	"net-merge/internal/nics"
)

// Two parallel transfers per link. A drop below 5% of peak used to be
// indistinguishable from idleness, even when both transfers were busy.
func TestSustainedSlowdownAndRecovery(t *testing.T) {
	for _, f := range []Family{Fam4, Fam6} {
		a, b := nic("A", "10.0.0.1", 1), nic("B", "10.0.0.2", 1)
		a.IP6, b.IP6 = net.ParseIP("2001:db8::1"), net.ParseIP("2001:db8::2")
		s := NewScheduler([]nics.Nic{a, b})
		s.SetAuto(true)
		var flows [2][2]*flowActivity
		for i, sl := range s.slots {
			sl.actF[f].Add(2)
			for j := range flows[i] {
				flows[i][j] = s.track(sl, f)
			}
		}
		sample := func(rate int64, upload bool, moving int, dt time.Duration) {
			for i, mbps := range [2]int64{100, rate} {
				n := mbps * bytesPerMbit * int64(dt/time.Second)
				if upload && i == 1 {
					s.slots[i].bytesOut[f].Add(n)
				} else {
					s.slots[i].bytesIn[f].Add(n)
				}
				for j, a := range flows[i] {
					if i == 0 || j < moving {
						a.bytes.Add(n / 2)
					}
				}
			}
			s.Tick(dt)
		}
		slow := s.slots[1]
		sample(100, false, 2, time.Second)
		sample(3, false, 2, 5*time.Second)
		if slow.weight[f] != 1 {
			t.Fatal("a single delayed tick changed link preference")
		}
		for range 5 {
			sample(3, true, 2, time.Second)
		}
		if slow.weight[f] != 1 {
			t.Fatal("mistook a slower upload for a download slowdown")
		}
		for range 5 {
			sample(3, false, 1, time.Second)
		}
		if slow.weight[f] != 1 {
			t.Fatal("one slow server penalized the link")
		}
		for range 2 {
			sample(3, false, 2, time.Second)
		}
		if slow.weight[f] != 1 {
			t.Fatal("a brief dip penalized the link")
		}
		sample(3, false, 2, time.Second)
		if slow.weight[f] > 0.1 || slow.weight[1-f] != 1 {
			t.Fatalf("family %d, unexpected weights %v", f, slow.weight)
		}
		var onSlow int
		for range 12 {
			if s.AcquireFor(f, nil) == slow {
				onSlow++
			}
		}
		if onSlow != 0 {
			t.Fatalf("slow link already has two busy transfers, got another %d of 12", onSlow)
		}
		sample(3, false, 2, time.Second)
		if slow.weight[f] > 0.1 {
			t.Fatal("shifting new flows to the fast link undid the slowdown")
		}
		sample(45, false, 2, time.Second)
		if slow.weight[f] >= minWeight {
			t.Fatal("fluctuating around the slowdown threshold restored full weight")
		}
		sample(3, false, 1, time.Second)
		if slow.weight[f] < minWeight {
			t.Fatal("fewer active transfers must restore the normal floor")
		}
		sample(100, false, 2, time.Second)
		if slow.weight[f] != 1 {
			t.Fatal("recovered link did not regain its share")
		}
	}
}

func TestLinkErrorOverridesPhoneBackoff(t *testing.T) {
	s, _, p := wifiAndPhone(100, 100)
	clock := time.Unix(1000, 0)
	s.now = func() time.Time { return clock }
	s.SetState(p, Fam4, true)
	p.lastProbe[Fam4], p.suspectWait[Fam4] = clock, probeEveryPhone
	s.Fail(p, Fam4, probeEveryUp)
	clock = clock.Add(probeEveryUp)
	for _, job := range s.probeDue() {
		if job.sl == p && job.f == Fam4 {
			return
		}
	}
	t.Fatal("a local link error left the phone in long backoff")
}

func TestIPv6CooldownAndRecovery(t *testing.T) {
	a, b := nic("A", "10.0.0.1", 1), nic("B", "10.0.0.2", 1)
	a.IP6, b.IP6 = net.ParseIP("2001:db8::1"), net.ParseIP("2001:db8::2")
	s := NewScheduler([]nics.Nic{a, b})
	clock := time.Unix(1000, 0)
	s.now = func() time.Time { return clock }
	s.Fail(s.slots[1], Fam6, time.Second)
	if s.V6CoversAll() || !s.V6Usable() {
		t.Fatal("IPv6 auto would funnel both links onto A")
	}
	s.Fail(s.slots[0], Fam6, time.Second)
	if s.V6Usable() {
		t.Fatal("both IPv6 paths are in cooldown")
	}
	clock = clock.Add(time.Second)
	if !s.V6CoversAll() || !s.V6Usable() {
		t.Fatal("IPv6 did not resume after cooldown")
	}
}

func TestQueuedTimeoutWhileOtherFamilyDownloads(t *testing.T) {
	p := nic("phone", "10.0.0.1", 1)
	p.IP6, p.Phone = net.ParseIP("2001:db8::1"), true
	s := NewScheduler([]nics.Nic{p})
	sl := s.slots[0]
	clock := time.Unix(1000, 0)
	s.now = func() time.Time { return clock }
	for _, f := range []Family{Fam4, Fam6} {
		s.SetState(sl, f, true)
		sl.lastProbe[f] = clock
	}
	sl.suspectWait[Fam6] = probeEveryPhone
	s.Suspect(sl, Fam6)
	clock = clock.Add(probeEveryPhone)
	sl.bytesIn[Fam4].Add(1_000_000)
	sl.bytesOut[Fam6].Add(1_000_000)
	s.Tick(time.Second)
	sl.linkRateIn = sl.rateIn[Fam4] // nothing back from the IPv6 upload
	if jobs := s.probeDue(); len(jobs) != 1 || jobs[0].f != Fam6 {
		t.Fatal("expected a queued IPv6 probe")
	}
	s.SetState(sl, Fam6, false)
	if sl.state[Fam6] != stateDown || sl.state[Fam4] != stateUp {
		t.Fatalf("IPv4 downloads masked an IPv6 failure: %v", sl.state)
	}
}
