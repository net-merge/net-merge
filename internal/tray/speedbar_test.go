package tray

import "testing"

func TestSpeedBarBox(t *testing.T) {
	screen := box{0, 0, 1920, 1080}
	bottom, notify := box{0, 1032, 1920, 1080}, box{1600, 1032, 1920, 1080}
	for _, c := range []struct {
		name            string
		taskbar, notify box
		want            box
		fits, shown     bool
	}{
		{"bottom", bottom, notify, box{1472, 1032, 1592, 1080}, true, true},
		{"top", box{0, 0, 1920, 48}, box{1600, 0, 1920, 48}, box{1472, 0, 1592, 48}, true, true},
		{"auto-hidden", box{0, 1078, 1920, 1126}, box{1600, 1078, 1920, 1126}, box{1472, 1078, 1592, 1126}, true, false},
		{"at the side", box{0, 0, 62, 1080}, box{0, 800, 62, 1080}, box{}, false, false},
		{"no room", bottom, box{100, 1032, 1920, 1080}, box{}, false, false},
		{"no notification area", bottom, box{}, box{}, false, false},
	} {
		at, fits, shown := speedBarBox(c.taskbar, c.notify, screen, 120, 8)
		if at != c.want || fits != c.fits || shown != c.shown {
			t.Errorf("%s: %v fits=%v shown=%v, want %v fits=%v shown=%v", c.name, at, fits, shown, c.want, c.fits, c.shown)
		}
	}
}
