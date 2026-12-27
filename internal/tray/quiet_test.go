package tray

import (
	"testing"

	"net-merge/internal/engine"
)

func TestWithoutSpeedsIgnoresTraffic(t *testing.T) {
	idle := engine.SlotStats{Name: "eth0", State: "up"}
	busy := idle
	busy.LinkIn, busy.LinkOut = 5e6, 1e6
	a, b := withoutSpeeds(idle, true, "", ""), withoutSpeeds(busy, true, "", "")
	if a != b {
		t.Fatalf("row changes with traffic: %q != %q", a, b)
	}
}
