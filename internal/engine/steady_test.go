package engine

import (
	"net"
	"testing"
	"time"

	"net-merge/internal/nics"
)

// Even a healthy link can be much slower than its peer. When both links
// sustain multiple transfers, the ordinary anti-starvation floor used to
// assign a 25 Mbit/s link half as much work as a 100 Mbit/s link.
func TestHealthyParallelTransfersUseMeasuredRatio(t *testing.T) {
	for _, f := range []Family{Fam4, Fam6} {
		a, b := nic("A", "10.0.0.1", 1), nic("B", "10.0.0.2", 1)
		a.IP6, b.IP6 = net.ParseIP("2001:db8::1"), net.ParseIP("2001:db8::2")
		s := NewScheduler([]nics.Nic{a, b})
		s.SetAuto(true)
		var flows [2][2]*flowActivity
		for i, sl := range s.slots {
			for j := range flows[i] {
				sl.active.Add(1)
				sl.actF[f].Add(1)
				flows[i][j] = s.track(sl, f)
			}
		}
		sample := func(uploadA bool, movingA int) {
			for i, mbit := range []int64{100, 25} {
				n := mbit * bytesPerMbit
				if i == 0 && uploadA {
					s.slots[i].bytesOut[f].Add(n)
				} else {
					s.slots[i].bytesIn[f].Add(n)
				}
				moving := 2
				if i == 0 {
					moving = movingA
				}
				for _, flow := range flows[i][:moving] {
					flow.bytes.Add(n / int64(moving))
				}
			}
			s.Tick(time.Second)
		}
		slow := s.slots[1]
		for range 5 {
			sample(true, 2)
		}
		if slow.weight[f] != minWeight {
			t.Fatal("compared upload and download capacity")
		}
		for range 5 {
			sample(false, 1)
		}
		if slow.weight[f] != minWeight {
			t.Fatal("trusted an estimate from a single transfer")
		}
		for range 2 {
			sample(false, 2)
		}
		if slow.weight[f] != minWeight {
			t.Fatal("brief burst lowered the weight floor")
		}
		sample(false, 2)
		if slow.weight[f] != 0.25 || slow.weight[1-f] != 1 {
			t.Fatalf("family %d weights %v, want 1:4 on the measured family", f, slow.weight)
		}
		counts := map[string]int{"A": 2, "B": 2}
		for range 16 {
			counts[s.AcquireFor(f, nil).Name]++
		}
		if counts["A"] != 16 || counts["B"] != 4 {
			t.Fatalf("got %v, want 16/4", counts)
		}
		if f == Fam4 {
			// No sample in between this close and the next batch.
			s.untrack(slow, f, flows[1][0])
			s.ReleaseFor(slow, f)
		} else {
			s.Tick(time.Second)
		}
		if slow.weight[f] != minWeight {
			t.Fatal("link retained a low weight without two ongoing transfers")
		}
	}
}
