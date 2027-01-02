package engine

import (
	"testing"
	"time"

	"net-merge/internal/nics"
)

func TestStandbyDuringFirstDownload(t *testing.T) {
	s, wifi, phone := wifiAndPhone(100, 100)
	s.SetAuto(true)
	first := s.Acquire(nil)
	if first != wifi {
		t.Fatal("first request should stay on Wi-Fi")
	}
	wifi.bytesIn[Fam4].Add(standbyRate - 1)
	if got := s.Acquire(nil); got != wifi {
		t.Fatal("small transfer woke the phone")
	} else {
		s.Release(got)
	}
	wifi.bytesIn[Fam4].Add(1)
	if got := s.Acquire(nil); got != phone {
		t.Fatal("bulk download kept the phone idle before Tick")
	} else {
		s.Release(got)
	}
	s.Release(first)
	if s.Acquire(nil) != wifi {
		t.Fatal("completed download woke the phone")
	}
}

// A stalled connection can look attractive just when its sockets become idle.
// Keep the original sockets open and check where the next batch would go.
func TestParallelDownloadDrop(t *testing.T) {
	for _, tc := range []struct {
		name  string
		mbps  int64
		flows int
		avoid bool
	}{
		{"stall", 0, 2, true},
		{"crawl", 3, 2, true},
		{"single server", 0, 1, false},
		{"moderate dip", 60, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewScheduler([]nics.Nic{nic("A", "10.0.0.1", 1), nic("B", "10.0.0.2", 1)})
			s.SetAuto(true)
			good, weak := s.slots[0], s.slots[1]
			var flows [2][]*flowActivity
			for i, sl := range s.slots {
				for range tc.flows {
					sl.actF[Fam4].Add(1)
					flows[i] = append(flows[i], s.track(sl, Fam4))
				}
			}
			sample := func(mbps int64, dt time.Duration) {
				for i, rate := range []int64{100, mbps} {
					n := rate * bytesPerMbit * int64(dt/time.Second)
					s.slots[i].bytesIn[Fam4].Add(n)
					for _, a := range flows[i] {
						a.bytes.Add(n / int64(len(flows[i])))
					}
				}
				s.Tick(dt)
			}
			check := func(avoid bool) {
				t.Helper()
				batch := acquireN(s, 8)
				if n := countBy(batch, "B"); (n == 0) != avoid {
					t.Fatalf("B received %d/8 new flows, avoid=%v", n, avoid)
				}
				for _, sl := range batch {
					s.Release(sl)
				}
			}
			sample(100, time.Second)
			sample(tc.mbps, 4*time.Second) // one delayed sample isn't confirmation
			check(false)
			sample(tc.mbps, time.Second)
			check(tc.avoid)
			if tc.name == "crawl" {
				for range 20 {
					sample(tc.mbps, time.Second)
				}
				// A slow server can also cause this pattern. Admit one
				// trial, without sending the whole next batch to B.
				trials := acquireN(s, 80)
				if got := countBy(trials, "B"); got != 1 {
					t.Fatalf("slow link got %d trials, want 1", got)
				}
				for _, sl := range trials {
					s.Release(sl)
				}
				check(true)
			}
			if got := s.Acquire(map[string]struct{}{good.key: {}}); got != weak {
				t.Fatal("cannot retry on only available link")
			} else {
				s.Release(got)
			}
			sample(100, time.Second)
			check(false)
			for range 20 {
				sample(0, time.Second)
			}
			check(false) // idle sockets should not hold the link back forever
		})
	}
}
