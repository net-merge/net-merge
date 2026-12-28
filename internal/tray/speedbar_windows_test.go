package tray

import (
	"runtime"
	"testing"
)

// The text is drawn in the ink asked for with its alpha, inside its width, at each display scale, and the
// width stays the same while the numbers have up to three digits.
func TestSpeedBarText(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	gdi0, _ := guiHandles()
	last := 0
	for _, dpi := range []int{96, 120, 144, 192} {
		a, b := newBarText("126", "7.0", "Mb/s", dpi), newBarText("0.2", "45", "Mb/s", dpi)
		if a.width != b.width || a.width <= last {
			t.Errorf("dpi %d: widths %d and %d, the size before %d", dpi, a.width, b.width, last)
		}
		last = a.width
		if a.lines != [2]string{"↑: 7.0 Mb/s", "↓: 126 Mb/s"} {
			t.Errorf("dpi %d: lines %q", dpi, a.lines)
		}
		mb := newBarText("12", "0.4", "MB/s", dpi)
		if mb.lines != [2]string{"↑: 0.4 MB/s", "↓: 12 MB/s"} {
			t.Errorf("dpi %d: lines %q in MB/s", dpi, mb.lines)
		}
		mb.free()
		h := 48 * dpi / 96
		ink := speedInk(false, true) // amber
		pix, bmp, old := a.draw(a.width, h, ink)
		if pix == nil {
			t.Fatalf("dpi %d: no bitmap", dpi)
		}
		solid, edge := 0, 0
		for y := 0; y < h; y++ {
			for x := 0; x < a.width; x++ {
				p := pix[(y*a.width+x)*4:]
				if p[3] == 255 {
					solid++
					if p[0] != ink.B || p[1] != ink.G || p[2] != ink.R {
						t.Fatalf("dpi %d: solid ink is %v", dpi, p[:4])
					}
				}
				if p[3] > 0 && (y == 0 || y == h-1) {
					edge++
				}
			}
		}
		if solid < 20 || edge != 0 {
			t.Errorf("dpi %d: %d solid pixels, %d cut off at the top or bottom", dpi, solid, edge)
		}
		pSelectObj.Call(a.dc, old)
		pDeleteObj.Call(bmp)
		a.free()
		b.free()
	}
	if gdi1, _ := guiHandles(); gdi1-gdi0 > 2 {
		t.Errorf("GDI objects %d -> %d", gdi0, gdi1)
	}
}
