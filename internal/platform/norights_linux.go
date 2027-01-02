package platform

import (
	"os/exec"
	"runtime"

	"golang.org/x/sys/unix"
)

// StartWithoutRights starts cmd without the network rights net-merge has. File capabilities end at exec,
// but NixOS's wrapper gives ambient ones, which a child would keep. Those belong to a thread, so they are
// cleared on one that ends here, and net-merge's own children elsewhere still get them.
func StartWithoutRights(cmd *exec.Cmd) error {
	if err := dropRoot(cmd); err != nil {
		return err
	}
	done := make(chan error)
	go func() {
		runtime.LockOSThread() // never unlocked: the thread ends with this goroutine
		if err := unix.Prctl(unix.PR_CAP_AMBIENT, unix.PR_CAP_AMBIENT_CLEAR_ALL, 0, 0, 0); err != nil {
			done <- err
			return
		}
		done <- cmd.Start()
	}()
	return <-done
}
