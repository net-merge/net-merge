package tray

import (
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows itself reads the template here: the real dialog opens, a speed is typed, and OK or Cancel is pressed.
func TestLimitDialogOpens(t *testing.T) {
	class, _ := windows.UTF16PtrFromString("#32770") // every dialog's window class
	title, _ := windows.UTF16PtrFromString("net-merge")
	typed, _ := windows.UTF16PtrFromString("80")
	find, post := user32.NewProc("FindWindowW"), user32.NewProc("PostMessageW")
	setText, getItem := user32.NewProc("SetDlgItemTextW"), user32.NewProc("GetDlgItem")
	visible := user32.NewProc("IsWindowVisible")
	type answer struct {
		text string
		ok   bool
	}
	for _, button := range []uintptr{dlgOk, dlgCancel, dlgOk} {
		got := make(chan answer, 1)
		go func() {
			text, ok := askLimit("Speed cap for AT&T, in Mbit/s (0 for unlimited):")
			got <- answer{text, ok}
		}()
		var hwnd uintptr
		for end := time.Now().Add(10 * time.Second); hwnd == 0 && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			select {
			case a := <-got:
				t.Fatalf("the dialog did not open: %+v", a)
			default:
			}
			hwnd, _, _ = find.Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)))
			// Windows shows a dialog once it has all its controls. Before that, some can still be missing.
			if shown, _, _ := visible.Call(hwnd); shown == 0 {
				hwnd = 0
			}
		}
		if hwnd == 0 {
			t.Fatal("no dialog after 10 seconds")
		}
		for _, id := range []uintptr{dlgEdit, dlgOk, dlgCancel} {
			if h, _, _ := getItem.Call(hwnd, id); h == 0 {
				t.Errorf("control %d is missing", id)
			}
		}
		setText.Call(hwnd, dlgEdit, uintptr(unsafe.Pointer(typed)))
		post.Call(hwnd, wmCommand, button, 0)
		select {
		case a := <-got:
			if a.ok != (button == dlgOk) || a.ok && a.text != "80" {
				t.Errorf("button %d: got %+v", button, a)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("the dialog did not close")
		}
	}
}
