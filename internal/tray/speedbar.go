package tray

// Where the speed text goes on the Windows taskbar (see speedbar_windows.go). Kept free of Windows calls so
// it can be tested anywhere.

// box is a rectangle on the screen, in pixels.
type box struct{ left, top, right, bottom int }

func (b box) w() int { return b.right - b.left }
func (b box) h() int { return b.bottom - b.top }

// speedBarBox places a text w pixels wide left of the notification area, as tall as the taskbar. fits is
// false where such a text can't go: a taskbar at the side of the screen, or one with no room. shown is
// false while an auto-hiding taskbar is out of sight.
func speedBarBox(taskbar, notify, monitor box, w, gap int) (at box, fits, shown bool) {
	if taskbar.h() <= 0 || notify.w() <= 0 || taskbar.w() <= taskbar.h() {
		return box{}, false, false
	}
	at = box{notify.left - gap - w, taskbar.top, notify.left - gap, taskbar.bottom}
	if at.left < taskbar.left {
		return box{}, false, false
	}
	visible := min(taskbar.bottom, monitor.bottom) - max(taskbar.top, monitor.top)
	return at, true, visible >= taskbar.h()*3/4
}
