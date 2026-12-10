package winmenu

import (
	"testing"
	"time"
)

// A menu opened from the tray's overflow panel takes the foreground back while the panel closes (#114), and only then.
func TestReclaimsOnlyFromTheOverflowPanelInTheFirstSecond(t *testing.T) {
	if !reclaims(overflowClass, 52*time.Millisecond) {
		t.Fatal("the overflow panel 52 ms after opening (the reporter's log) must not close the menu")
	}
	for _, c := range []struct {
		cls  string
		open time.Duration
	}{{overflowClass, 1200 * time.Millisecond}, {"Chrome_WidgetWin_1", 50 * time.Millisecond}, {"Shell_TrayWnd", 10 * time.Millisecond}} {
		if reclaims(c.cls, c.open) {
			t.Fatalf("%s after %v closes the menu as before", c.cls, c.open)
		}
	}
}
