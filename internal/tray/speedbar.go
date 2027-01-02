package tray

import "strings"

// Where the speed text goes on the Windows taskbar (see speedbar_windows.go). Kept free of Windows calls so
// it can be tested anywhere.

// box is a rectangle on the screen, in pixels.
type box struct{ left, top, right, bottom int }

func (b box) w() int { return b.right - b.left }
func (b box) h() int { return b.bottom - b.top }

// barUnit is a RateUnit as the taskbar has it, with a slash: "Mb/s" or "MB/s".
func barUnit(unit string) string {
	return strings.Replace(strings.TrimSpace(unit), "Mbps", "Mb/s", 1)
}

// speedBarBox places a text w pixels wide left of the notification area, as tall as the taskbar, and left of
// what other programs (TrafficMonitor, for one) already show there. fits is false where such a text can't
// go: a taskbar at the side of the screen, or one with no room. shown is false while an auto-hiding taskbar
// is out of sight.
func speedBarBox(taskbar, notify, monitor box, others []box, w, gap int) (at box, fits, shown bool) {
	if taskbar.h() <= 0 || notify.w() <= 0 || taskbar.w() <= taskbar.h() {
		return box{}, false, false
	}
	at = box{notify.left - gap - w, taskbar.top, notify.left - gap, taskbar.bottom}
	for moved := true; moved; {
		moved = false
		for _, o := range others {
			if o.w() > 0 && o.h() > 0 && o.left < at.right && o.right > at.left && o.top < at.bottom && o.bottom > at.top {
				at.left, at.right, moved = o.left-gap-w, o.left-gap, true
			}
		}
	}
	if at.left < taskbar.left {
		return box{}, false, false
	}
	visible := min(taskbar.bottom, monitor.bottom) - max(taskbar.top, monitor.top)
	return at, true, visible >= taskbar.h()*3/4
}
