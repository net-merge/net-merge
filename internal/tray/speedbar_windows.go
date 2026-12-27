package tray

import (
	"fmt"
	"image/color"
	"math"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The speed as text on the taskbar, left of the notification area: "↓126  ↑7.0", as NetSpeedMonitor had it.
// Windows 11 has no toolbars in the taskbar any more, so this is a small see-through window over it. The
// taskbar owns the window, which keeps it just above the taskbar and lets it go under a full-screen app
// together with the taskbar. Clicks pass through it.
//
// ponytail: it lies over the taskbar without reserving space, so on a full taskbar it covers the last
// buttons. Reserving space needs code inside Explorer.

var (
	gdi32bar = windows.NewLazySystemDLL("gdi32.dll")

	pSetThreadDpiContext  = user32.NewProc("SetThreadDpiAwarenessContext")
	pFindWindowEx         = user32.NewProc("FindWindowExW")
	pGetWindowRect        = user32.NewProc("GetWindowRect")
	pMonitorFromWindow    = user32.NewProc("MonitorFromWindow")
	pGetMonitorInfo       = user32.NewProc("GetMonitorInfoW")
	pUpdateLayeredWindow  = user32.NewProc("UpdateLayeredWindow")
	pShowWindow           = user32.NewProc("ShowWindow")
	pDestroyWindow        = user32.NewProc("DestroyWindow")
	pIsWindow             = user32.NewProc("IsWindow")
	pEnumChildWindows     = user32.NewProc("EnumChildWindows")
	pIsWindowVisible      = user32.NewProc("IsWindowVisible")
	pSetTimer             = user32.NewProc("SetTimer")
	pKillTimer            = user32.NewProc("KillTimer")
	pCreateFont           = gdi32bar.NewProc("CreateFontW")
	pCreateCompatDC       = gdi32bar.NewProc("CreateCompatibleDC")
	pCreateDIB            = gdi32bar.NewProc("CreateDIBSection")
	pSelectObj            = gdi32bar.NewProc("SelectObject")
	pDeleteObj            = gdi32bar.NewProc("DeleteObject")
	pDelDC                = gdi32bar.NewProc("DeleteDC")
	pGdiFlushBar          = gdi32bar.NewProc("GdiFlush")
	pSetTextColor         = gdi32bar.NewProc("SetTextColor")
	pSetBkMode            = gdi32bar.NewProc("SetBkMode")
	pTextOut              = gdi32bar.NewProc("TextOutW")
	pGetTextExtentPoint32 = gdi32bar.NewProc("GetTextExtentPoint32W")
)

const (
	wmTimer       = 0x0113
	timerSpeedBar = 1
	speedBarEvery = 250 // ms: how soon it follows a taskbar that moves or hides

	wsExTransparent = 0x00000020 // clicks pass through
	wsExLayered     = 0x00080000
	wsExNoActivate  = 0x08000000

	speedBarFontDip = 12 // as the taskbar's clock, but semibold; 16 was too big
	speedBarGapDip  = 8  // from the notification area
)

type speedBar struct {
	hwnd    uintptr
	visible bool
	shown   string // what is drawn, and where
}

func windowBox(h uintptr) box {
	var r struct{ left, top, right, bottom int32 }
	pGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
	return box{int(r.left), int(r.top), int(r.right), int(r.bottom)}
}

func monitorBox(h uintptr) box {
	var mi struct {
		size          uint32
		monitor, work struct{ left, top, right, bottom int32 }
		flags         uint32
	}
	mi.size = uint32(unsafe.Sizeof(mi))
	mon, _, _ := pMonitorFromWindow.Call(h, 1) // MONITOR_DEFAULTTOPRIMARY
	pGetMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&mi)))
	return box{int(mi.monitor.left), int(mi.monitor.top), int(mi.monitor.right), int(mi.monitor.bottom)}
}

// otherPrograms is where programs other than Explorer have put windows of their own into the taskbar.
func otherPrograms(taskbar uintptr) []box {
	var explorer uint32
	windows.GetWindowThreadProcessId(windows.HWND(taskbar), &explorer)
	foreignChildren = nil
	pEnumChildWindows.Call(taskbar, eachChild, uintptr(explorer))
	return foreignChildren
}

// Windows never frees a callback, so there is one. Only the speed's own thread uses these.
var (
	foreignChildren []box
	eachChild       = windows.NewCallback(func(h, explorer uintptr) uintptr {
		var pid uint32
		windows.GetWindowThreadProcessId(windows.HWND(h), &pid)
		if visible, _, _ := pIsWindowVisible.Call(h); visible != 0 && pid != uint32(explorer) {
			foreignChildren = append(foreignChildren, windowBox(h))
		}
		return 1 // go on
	})
)

// speedBarUpdate is replaced by the icon's live test, which needs the icon.
var speedBarUpdate = (*speedBar).update

// update shows w on the taskbar and reports whether it could. If not, the caller shows the icon instead.
func (b *speedBar) update(w speedState) bool {
	trayClass, _ := windows.UTF16PtrFromString("Shell_TrayWnd")
	notifyClass, _ := windows.UTF16PtrFromString("TrayNotifyWnd")
	taskbar, _, _ := pFindWindow.Call(uintptr(unsafe.Pointer(trayClass)), 0)
	if taskbar == 0 {
		b.remove()
		return false
	}
	notify, _, _ := pFindWindowEx.Call(taskbar, 0, uintptr(unsafe.Pointer(notifyClass)), 0)
	if notify == 0 {
		b.remove()
		return false
	}
	dpi := 96
	if pGetDpiForWindow.Find() == nil {
		if d, _, _ := pGetDpiForWindow.Call(taskbar); d != 0 {
			dpi = int(d)
		}
	}
	text := newBarText(w.down, w.up, dpi)
	defer text.free()
	at, fits, shown := speedBarBox(windowBox(taskbar), windowBox(notify), monitorBox(taskbar), otherPrograms(taskbar), text.width, speedBarGapDip*dpi/96)
	if !fits {
		b.remove()
		return false
	}
	if alive, _, _ := pIsWindow.Call(b.hwnd); alive == 0 { // the first time, or Explorer restarted
		*b = speedBar{}
		class, _ := windows.UTF16PtrFromString("Static")
		b.hwnd, _, _ = pCreateWindowEx.Call(wsExLayered|wsExTransparent|wsExNoActivate|wsExToolWindow,
			uintptr(unsafe.Pointer(class)), 0, wsPopup, 0, 0, 0, 0, taskbar, 0, 0, 0)
		if b.hwnd == 0 {
			return false
		}
	}
	dark := taskbarIsDark()
	if key := fmt.Sprint(w, dark, dpi, at); key != b.shown {
		if !text.show(b.hwnd, at, speedInk(w.merging, dark)) {
			b.remove()
			return false
		}
		b.shown = key
	}
	if shown != b.visible {
		cmd := uintptr(0) // SW_HIDE
		if shown {
			cmd = 4 // SW_SHOWNOACTIVATE
		}
		pShowWindow.Call(b.hwnd, cmd)
		b.visible = shown
	}
	return true
}

func (b *speedBar) remove() {
	if b.hwnd != 0 {
		pDestroyWindow.Call(b.hwnd)
	}
	*b = speedBar{}
}

// barText is the two speeds measured in the taskbar's font. Each keeps the room of three digits, so the
// text does not jump about as the numbers change.
type barText struct {
	dc, font, oldFont uintptr
	runs              []barRun
	width, height     int
}

type barRun struct {
	s string
	x int
}

func newBarText(down, up string, dpi int) *barText {
	t := &barText{}
	t.dc, _, _ = pCreateCompatDC.Call(0)
	face, _ := windows.UTF16PtrFromString("Segoe UI")
	const semibold, antialiased = 600, 4
	t.font, _, _ = pCreateFont.Call(uintptr(int32(-speedBarFontDip*dpi/96)), 0, 0, 0, semibold, 0, 0, 0, 1, 0, 0, antialiased, 0, uintptr(unsafe.Pointer(face)))
	t.oldFont, _, _ = pSelectObj.Call(t.dc, t.font)
	slot, _ := t.measure("888")
	arrow, _ := t.measure("↓")
	x, space := 0, 4*dpi/96
	for i, c := range []struct{ arrow, number string }{{"↓", down}, {"↑", up}} {
		if i > 0 {
			x += 2 * space
		}
		n, h := t.measure(c.number)
		t.runs = append(t.runs, barRun{c.arrow, x}, barRun{c.number, x + arrow + space/2})
		x += arrow + space/2 + max(slot, n)
		t.height = max(t.height, h)
	}
	t.width = x
	return t
}

func (t *barText) measure(s string) (w, h int) {
	u := windows.StringToUTF16(s)
	var size struct{ cx, cy int32 }
	pGetTextExtentPoint32.Call(t.dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&size)))
	return int(size.cx), int(size.cy)
}

// draw returns a bitmap of the text in ink on nothing, w x h, selected into t.dc, and what to put back.
// GDI writes no alpha, so the text is drawn white on black and its brightness taken as the coverage.
func (t *barText) draw(w, h int, ink color.NRGBA) (pix []byte, bmp, old uintptr) {
	bi := struct {
		size          uint32
		width, height int32
		planes, bits  uint16
		comp, sizeImg uint32
		xp, yp        int32
		used, imp     uint32
	}{size: 40, width: int32(w), height: -int32(h), planes: 1, bits: 32}
	var bits unsafe.Pointer
	bmp, _, _ = pCreateDIB.Call(t.dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		return nil, 0, 0
	}
	old, _, _ = pSelectObj.Call(t.dc, bmp)
	pSetTextColor.Call(t.dc, 0xFFFFFF)
	pSetBkMode.Call(t.dc, 1) // TRANSPARENT
	for _, r := range t.runs {
		u := windows.StringToUTF16(r.s)
		pTextOut.Call(t.dc, uintptr(r.x), uintptr((h-t.height)/2), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
	}
	pGdiFlushBar.Call()
	pix = unsafe.Slice((*byte)(bits), w*h*4)
	for i := 0; i < len(pix); i += 4 {
		a := float64(pix[i+1]) / 255
		for c, v := range [4]uint8{ink.B, ink.G, ink.R, 255} { // premultiplied
			pix[i+c] = uint8(math.Round(float64(v) * a))
		}
	}
	return pix, bmp, old
}

// show draws the text into the window and puts the window at that place.
func (t *barText) show(hwnd uintptr, at box, ink color.NRGBA) bool {
	pix, bmp, old := t.draw(at.w(), at.h(), ink)
	if pix == nil {
		return false
	}
	defer func() {
		pSelectObj.Call(t.dc, old)
		pDeleteObj.Call(bmp)
	}()
	pos, size, src := [2]int32{int32(at.left), int32(at.top)}, [2]int32{int32(at.w()), int32(at.h())}, [2]int32{}
	blend := [4]byte{0, 0, 255, 1} // AC_SRC_OVER, whole opacity, AC_SRC_ALPHA
	const ulwAlpha = 2
	r, _, _ := pUpdateLayeredWindow.Call(hwnd, 0, uintptr(unsafe.Pointer(&pos)), uintptr(unsafe.Pointer(&size)),
		t.dc, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&blend)), ulwAlpha)
	return r != 0
}

func (t *barText) free() {
	pSelectObj.Call(t.dc, t.oldFont)
	pDeleteObj.Call(t.font)
	pDelDC.Call(t.dc)
}
