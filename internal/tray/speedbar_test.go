package tray

import "testing"

func TestSpeedBarBox(t *testing.T) {
	screen := box{0, 0, 1920, 1080}
	bottom, notify := box{0, 1032, 1920, 1080}, box{1600, 1032, 1920, 1080}
	monitor := box{1449, 1036, 1602, 1076} // TrafficMonitor, as measured: it reaches into the notification area
	for _, c := range []struct {
		name            string
		taskbar, notify box
		others          []box
		want            box
		fits, shown     bool
	}{
		{"bottom", bottom, notify, nil, box{1472, 1032, 1592, 1080}, true, true},
		{"beside another program", bottom, notify, []box{monitor}, box{1321, 1032, 1441, 1080}, true, true},
		{"beside two", bottom, notify, []box{{1300, 1036, 1400, 1076}, monitor}, box{1172, 1032, 1292, 1080}, true, true},
		{"another program elsewhere", bottom, notify, []box{{200, 1036, 300, 1076}, {}}, box{1472, 1032, 1592, 1080}, true, true},
		{"another program leaves no room", bottom, notify, []box{{100, 1032, 1600, 1080}}, box{}, false, false},
		{"top", box{0, 0, 1920, 48}, box{1600, 0, 1920, 48}, nil, box{1472, 0, 1592, 48}, true, true},
		{"auto-hidden", box{0, 1078, 1920, 1126}, box{1600, 1078, 1920, 1126}, nil, box{1472, 1078, 1592, 1126}, true, false},
		{"at the side", box{0, 0, 62, 1080}, box{0, 800, 62, 1080}, nil, box{}, false, false},
		{"no room", bottom, box{100, 1032, 1920, 1080}, nil, box{}, false, false},
		{"no notification area", bottom, box{}, nil, box{}, false, false},
	} {
		at, fits, shown := speedBarBox(c.taskbar, c.notify, screen, c.others, 120, 8)
		if at != c.want || fits != c.fits || shown != c.shown {
			t.Errorf("%s: %v fits=%v shown=%v, want %v fits=%v shown=%v", c.name, at, fits, shown, c.want, c.fits, c.shown)
		}
	}
}
