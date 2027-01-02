//go:build !windows

package platform

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

// dropRoot makes cmd run as the user who started net-merge through sudo, in none of root's groups.
func dropRoot(cmd *exec.Cmd) error {
	if os.Geteuid() != 0 {
		return nil
	}
	uid, err1 := strconv.ParseUint(os.Getenv("SUDO_UID"), 10, 32)
	gid, err2 := strconv.ParseUint(os.Getenv("SUDO_GID"), 10, 32)
	if err1 != nil || err2 != nil || uid == 0 {
		return errors.New("net-merge was started as root, not with sudo from your account, so there is no normal user to run it as")
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid)}}
	return nil
}
