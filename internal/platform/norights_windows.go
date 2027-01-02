package platform

import (
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var pCreateRestrictedToken = windows.NewLazySystemDLL("advapi32.dll").NewProc("CreateRestrictedToken")

// StartWithoutRights starts cmd without the administrator rights net-merge has: no administrator group, no
// privileges, and at low integrity, where it can't change the user's files or other programs either.
// Windows allows this without a password because the token is a weaker copy of our own.
func StartWithoutRights(cmd *exec.Cmd) error {
	var own, weak windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(),
		windows.TOKEN_DUPLICATE|windows.TOKEN_ASSIGN_PRIMARY|windows.TOKEN_QUERY|windows.TOKEN_ADJUST_DEFAULT, &own); err != nil {
		return err
	}
	defer own.Close()
	const disableMaxPrivilege, luaToken = 0x1, 0x4
	if ok, _, err := pCreateRestrictedToken.Call(uintptr(own), disableMaxPrivilege|luaToken, 0, 0, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(&weak))); ok == 0 {
		return err
	}
	defer weak.Close()
	low, err := windows.CreateWellKnownSid(windows.WinLowLabelSid)
	if err != nil {
		return err
	}
	label := windows.Tokenmandatorylabel{Label: windows.SIDAndAttributes{Sid: low, Attributes: windows.SE_GROUP_INTEGRITY}}
	if err := windows.SetTokenInformation(weak, windows.TokenIntegrityLevel, (*byte)(unsafe.Pointer(&label)), label.Size()); err != nil {
		return err
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Token: syscall.Token(weak), HideWindow: true}
	return cmd.Start()
}
