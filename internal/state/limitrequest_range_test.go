package state

import "testing"

// ctl/ is writable by every user on the machine, and `net-merge limit` is not the only way in: anyone
// can drop a request file there. The cap it carries must be held to the same rules ParseLimit applies
// to what a person types, or 1e308 Mbit/s becomes an infinite token bucket (the cap is off while the
// menu still shows a number) and limits.json drops the entry on the next start.
func TestTakeLimitRefusesAnOutOfRangeSpeed(t *testing.T) {
	dir := t.TempDir()
	for _, mbps := range []float64{-5, 1e7, 1e308, 1e-6, 1e-300} {
		if err := SendLimit(dir, LimitRequest{Adapter: "Wi-Fi", Mbps: mbps}); err != nil {
			t.Fatal(err)
		}
		if req, ok := TakeLimit(dir); ok {
			t.Fatalf("accepted %v Mbit/s: %+v", mbps, req)
		}
	}
	// 0 still means "no cap", and a normal cap still goes through.
	if err := SendLimit(dir, LimitRequest{Adapter: "Wi-Fi", Mbps: 0}); err != nil {
		t.Fatal(err)
	}
	if req, ok := TakeLimit(dir); !ok || req.Mbps != 0 {
		t.Fatalf("0 must still remove the cap, got %+v, ok=%v", req, ok)
	}
	if err := SendLimit(dir, LimitRequest{Adapter: "Wi-Fi", Mbps: 7.5}); err != nil {
		t.Fatal(err)
	}
	if req, ok := TakeLimit(dir); !ok || req.Mbps != 7.5 {
		t.Fatalf("a normal cap must still be taken, got %+v, ok=%v", req, ok)
	}
}
