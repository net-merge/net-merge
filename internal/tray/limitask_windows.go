//go:build windows

package tray

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// askLimit asks for a speed cap with the dialog buildLimitDialog describes. ok is false when it is
// cancelled or cannot be shown, and the cap is then left as it was.
func askLimit(adapter string) (string, bool) {
	d := &limitDialog{prompt: customCapPrompt(adapter)}
	tpl := buildLimitDialog(d.prompt)
	r, _, _ := pDialogBoxIndirect.Call(0, uintptr(unsafe.Pointer(&tpl[0])), 0, windows.NewCallback(d.proc))
	if r != dlgOk {
		return "", false
	}
	return d.text, true
}

const (
	wmInitDialog = 0x0110
	wmCommand    = 0x0111
	wmClose      = 0x0010
)

// limitDialog is one showing of the cap dialog. The dialog manager calls proc on its own thread.
type limitDialog struct {
	prompt string
	edit   uintptr
	text   string
}

func (d *limitDialog) proc(hwnd, msg, wParam, _ uintptr) uintptr {
	switch msg {
	case wmInitDialog:
		d.edit, _, _ = pGetDlgItem.Call(hwnd, dlgEdit)
		pSetFocus.Call(d.edit)
		return 1
	case wmCommand:
		switch wParam & 0xFFFF {
		case dlgOk:
			d.text = windowText(d.edit)
			pEndDialog.Call(hwnd, dlgOk)
			return 1
		case dlgCancel:
			pEndDialog.Call(hwnd, dlgCancel)
			return 1
		}
	case wmClose:
		pEndDialog.Call(hwnd, dlgCancel)
		return 1
	}
	return 0
}

// windowText reads a control's text.
func windowText(hwnd uintptr) string {
	n, _, _ := pGetWindowTextLength.Call(hwnd)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	pGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf)
}

var (
	dlgUser32            = windows.NewLazySystemDLL("user32.dll")
	pDialogBoxIndirect   = dlgUser32.NewProc("DialogBoxIndirectParamW")
	pEndDialog           = dlgUser32.NewProc("EndDialog")
	pGetDlgItem          = dlgUser32.NewProc("GetDlgItem")
	pGetWindowText       = dlgUser32.NewProc("GetWindowTextW")
	pGetWindowTextLength = dlgUser32.NewProc("GetWindowTextLengthW")
	pSetFocus            = dlgUser32.NewProc("SetFocus")
)
