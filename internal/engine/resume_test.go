package engine

import (
	"testing"
	"time"
)

func TestDownloadAcrossSample(t *testing.T) {
	for _, tc := range []struct {
		name          string
		before, after int64
		wait          time.Duration
		phone         bool
	}{
		{"split", 64 << 10, 64 << 10, 0, true},
		{"resumed", 0, 128 << 10, flowIdleAfter, true},
		{"still small", 32 << 10, 32 << 10, 0, false},
		{"old sample", 64 << 10, 64 << 10, flowIdleAfter, false},
		{"idle", 0, 0, flowIdleAfter, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, wifi, phone := wifiAndPhone(100, 100)
			s.SetAuto(true)
			first := s.Acquire(nil)
			if first != wifi {
				t.Fatal("expected Wi-Fi first")
			}
			a := s.track(first, Fam4)
			receive := func(n int64) {
				wifi.bytesIn[Fam4].Add(n)
				a.bytes.Add(n)
			}
			receive(tc.before)
			s.Tick(time.Second)
			if tc.wait > 0 {
				s.Tick(tc.wait)
			}
			receive(tc.after)
			second := s.Acquire(nil)
			if (second == phone) != tc.phone {
				t.Fatalf("second transfer on %s, want phone=%v", second.Name, tc.phone)
			}
			s.Release(second)
			s.untrack(first, Fam4, a)
			s.Release(first)
			if got := s.Acquire(nil); got != wifi {
				t.Fatal("finished transfers woke the phone")
			}
		})
	}
}

// Unrelated transfers on opposite sides of a tick shouldn't wake the phone.
func TestStandbyBetweenShortDownloads(t *testing.T) {
	s, wifi, _ := wifiAndPhone(100, 100)
	s.SetAuto(true)
	request := func() *flowActivity {
		if sl := s.Acquire(nil); sl != wifi {
			t.Fatal("expected Wi-Fi")
		}
		a := s.track(wifi, Fam4)
		a.bytes.Add(64 << 10)
		wifi.bytesIn[Fam4].Add(64 << 10)
		return a
	}
	first := request()
	s.Tick(time.Second)
	s.untrack(wifi, Fam4, first)
	s.Release(wifi)
	request()
	if s.Acquire(nil) != wifi {
		t.Fatal("two separate replies were counted as one download")
	}
}

func TestBulkResumeUpdatesBusyCount(t *testing.T) {
	s, wifi, _ := wifiAndPhone(100, 100)
	s.SetAuto(true)
	var resumed *flowActivity
	for range 2 {
		resumed = s.track(s.Acquire(nil), Fam4)
	}
	s.Tick(flowIdleAfter)
	wifi.bytesIn[Fam4].Add(128 << 10)
	resumed.bytes.Add(128 << 10)
	for range 2 {
		if got := wifi.busy(Fam4); got != 1 {
			t.Fatalf("got %d busy, want only the resumed transfer", got)
		}
		s.Tick(time.Second)
	}
}
