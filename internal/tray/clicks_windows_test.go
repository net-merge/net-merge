//go:build windows && amd64

package tray

import (
	"runtime"
	"slices"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The window belongs to one thread, as systray's does, and watch and the switch come from another. A
// click opens the drawn menu or reaches systray, never both, and every other message reaches systray.
func TestTrayClicksGoToOneMenu(t *testing.T) {
	var systrayGot []uintptr // written on the window's thread, read after SendMessage returned
	own := windows.NewCallback(func(hwnd, message, wParam, lParam uintptr) uintptr {
		if message == systrayMessage || message == wmAppTest {
			systrayGot = append(systrayGot, lParam)
			return 7
		}
		r, _, _ := pDefWindowProc.Call(hwnd, message, wParam, lParam)
		return r
	})
	made := make(chan uintptr)
	go func() {
		runtime.LockOSThread()
		class, _ := windows.UTF16PtrFromString("SystrayClass")
		inst, _, _ := pGetModuleHandle.Call(0)
		wc := struct {
			size, style                        uint32
			proc                               uintptr
			clsExtra, wndExtra                 int32
			inst, icon, cursor, bg, menu, name uintptr
			iconSm                             uintptr
		}{proc: own, inst: inst, name: uintptr(unsafe.Pointer(class))}
		wc.size = uint32(unsafe.Sizeof(wc))
		pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
		h, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(class)), 0, 0, 0, 0, 0, 0, 0, 0, inst, 0)
		made <- h
		var m [64]byte // MSG
		for {
			if r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0); int32(r) <= 0 {
				return
			}
			pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
	hwnd := <-made
	if hwnd == 0 {
		t.Fatal("no window")
	}
	if got := systrayWindow(); got != hwnd {
		t.Fatalf("systrayWindow found %#x, want %#x", got, hwnd)
	}

	popups := 0
	c := &trayClicks{popup: func() { popups++ }}
	c.watch(hwnd)
	pSendMessage := user32.NewProc("SendMessageW")
	send := func(message, lParam uintptr) uintptr {
		r, _, _ := pSendMessage.Call(hwnd, message, 0, lParam)
		return r
	}

	send(systrayMessage, wmLButtonUp)
	send(systrayMessage, wmRButtonUp)
	if popups != 2 || len(systrayGot) != 0 {
		t.Fatalf("drawn menu: %d popups, systray got %v", popups, systrayGot)
	}
	if r := send(wmAppTest, 5); r != 7 {
		t.Fatalf("another message returned %d, want systray's 7", r)
	}
	c.native.Store(true)
	send(systrayMessage, wmLButtonUp)
	send(systrayMessage, wmRButtonUp)
	if want := []uintptr{5, wmLButtonUp, wmRButtonUp}; popups != 2 || !slices.Equal(systrayGot, want) {
		t.Fatalf("native menu: %d popups, systray got %v, want %v", popups, systrayGot, want)
	}
	c.native.Store(false)
	send(systrayMessage, wmLButtonUp)
	if popups != 3 {
		t.Fatalf("back to the drawn menu: %d popups", popups)
	}
}

const wmAppTest = 0x8000 + 9
