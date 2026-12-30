package engine

import (
	"fmt"
	"net"
	"testing"
	"time"

	"net-merge/internal/nics"
)

func TestBusyTracksIdleWakeAndClose(t *testing.T) {
	a := nic("A", "10.0.0.1", 1)
	a.IP6 = net.ParseIP("2001:db8::1")
	s := NewScheduler([]nics.Nic{a})
	s.SetAuto(true)
	sl := s.Acquire(nil)
	idle := s.track(sl, Fam4)
	waking := s.track(s.Acquire(nil), Fam4)
	connecting := s.Acquire(nil) // acquired but not yet tracked
	v6 := s.track(s.AcquireFor(Fam6, nil), Fam6)
	check := func(want4, want6 int64) {
		t.Helper()
		if got4, got6 := sl.busy(Fam4), sl.busy(Fam6); got4 != want4 || got6 != want6 {
			t.Fatalf("busy IPv4/IPv6 = %d/%d, want %d/%d", got4, got6, want4, want6)
		}
	}
	check(3, 1)
	s.Tick(flowIdleAfter)
	check(1, 0)
	waking.bytes.Add(1000)
	s.Tick(time.Second)
	check(2, 0)
	s.untrack(sl, Fam4, idle)
	s.Release(sl)
	check(2, 0) // closing an idle socket must not reduce the busy count
	s.untrack(sl, Fam4, waking)
	s.Release(sl)
	check(1, 0)
	v6.bytes.Add(1000)
	s.Tick(time.Second)
	check(1, 1)
	s.Release(connecting)
	s.untrack(sl, Fam6, v6)
	s.ReleaseFor(sl, Fam6)
	check(0, 0)
}

// The slow link cannot reach the measurement threshold even at its cap.
// It must not force equal weights on two much faster, measured links.
func TestSmallCapKeepsAutoWeights(t *testing.T) {
	s := NewScheduler([]nics.Nic{
		nic("fast", "10.0.0.1", 1),
		nic("medium", "10.0.0.2", 1),
		nic("slow", "10.0.0.3", 1),
	})
	s.SetAuto(true)
	s.SetLimit("slow", 0.1)
	fast, medium, slow := s.slots[0], s.slots[1], s.slots[2]
	for _, sl := range s.slots {
		s.SetState(sl, Fam4, true)
	}
	fast.bytesIn[Fam4].Add(10_000_000)
	medium.bytesIn[Fam4].Add(5_000_000)
	slow.bytesIn[Fam4].Add(12_500)
	s.Tick(time.Second)
	if fast.weight[Fam4] != 1 || medium.weight[Fam4] != 0.5 || slow.weight[Fam4] > 0.1 {
		t.Fatalf("unexpected weights: fast=%g medium=%g slow=%g", fast.weight[Fam4], medium.weight[Fam4], slow.weight[Fam4])
	}
	picks := acquireN(s, 9)
	if countBy(picks, "fast") != 6 || countBy(picks, "medium") != 3 {
		t.Fatalf("want 6/3/0 flows, got %d/%d/%d", countBy(picks, "fast"), countBy(picks, "medium"), countBy(picks, "slow"))
	}
	for _, sl := range picks {
		s.Release(sl)
	}
	if got := s.Acquire(map[string]struct{}{"fast": {}, "medium": {}}); got != slow {
		t.Fatal("the capped link must remain available for failover")
	}
	s.Release(slow)
	s.SetLimit("slow", 0)
	s.Tick(time.Second)
	if slow.weight[Fam4] != 1 || slow.peak[Fam4] != 0 {
		t.Fatalf("removing the cap kept a synthetic speed: weight=%g, peak=%g", slow.weight[Fam4], slow.peak[Fam4])
	}
}

func BenchmarkAcquireIdleSockets(b *testing.B) {
	for _, n := range []int{0, 100, 1000, 10000} {
		b.Run(fmt.Sprintf("idle=%d", n), func(b *testing.B) {
			s := NewScheduler([]nics.Nic{nic("A", "10.0.0.1", 1), nic("B", "10.0.0.2", 1)})
			s.SetAuto(true)
			// Seed each adapter directly so setup does not benchmark Acquire.
			for _, sl := range s.slots {
				sl.active.Store(int64(n / 2))
				sl.actF[Fam4].Store(int64(n / 2))
				for range n / 2 {
					s.track(sl, Fam4)
				}
			}
			s.Tick(flowIdleAfter)
			b.ReportAllocs()
			for b.Loop() {
				sl := s.Acquire(nil)
				s.Release(sl)
			}
		})
	}
}
