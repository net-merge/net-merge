//go:build windows

package i18n

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var kernel32 = windows.NewLazySystemDLL("kernel32.dll")
var procGetUserDefaultLocaleName = kernel32.NewProc("GetUserDefaultLocaleName")

// osLocale reads the user's locale name from Windows, e.g. "zh-CN". Returns "" when it cannot.
func osLocale() string {
	buf := make([]uint16, 85) // LOCALE_NAME_MAX_LENGTH
	r, _, _ := procGetUserDefaultLocaleName.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if r == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}
