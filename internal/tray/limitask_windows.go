package tray

import (
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"

	"net-merge/internal/logx"
)

const (
	wmInitDialog = 0x0110
	wmCommand    = 0x0111
)

var (
	pDialogBoxIndirect = user32.NewProc("DialogBoxIndirectParamW")
	pEndDialog         = user32.NewProc("EndDialog")
	pGetDlgItemText    = user32.NewProc("GetDlgItemTextW")

	limitMu    sync.Mutex // one dialog at a time: limitProc leaves what was typed in limitTyped
	limitTyped string
	// Windows never frees a callback, so there is one for every dialog.
	limitProc = windows.NewCallback(func(hwnd, msg, wParam, _ uintptr) uintptr {
		switch id := wParam & 0xFFFF; {
		case msg == wmInitDialog:
			return 1 // put the cursor in the text box
		case msg == wmCommand && (id == dlgOk || id == dlgCancel): // also Enter, Esc and the close button
			var buf [64]uint16
			pGetDlgItemText.Call(hwnd, dlgEdit, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
			limitTyped = windows.UTF16ToString(buf[:])
			pEndDialog.Call(hwnd, id)
			return 1
		}
		return 0
	})
)

func canAskLimit() bool { return true }

// askLimit asks with the dialog buildLimitDialog describes. ok is false when it is cancelled.
func askLimit(prompt string) (string, bool) {
	limitMu.Lock()
	defer limitMu.Unlock()
	tpl := buildLimitDialog(prompt)
	r, _, err := pDialogBoxIndirect.Call(0, uintptr(unsafe.Pointer(&tpl[0])), 0, limitProc, 0)
	if r != dlgOk && r != dlgCancel {
		logx.Printf("error: speed dialog: %v\n", err)
	}
	return limitTyped, r == dlgOk
}
