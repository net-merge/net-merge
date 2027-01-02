package tray

import (
	"os/exec"
	"strings"

	"net-merge/internal/logx"
)

func canAskLimit() bool { return true }

// askLimit asks with a standard macOS dialog. ok is false when it is cancelled.
func askLimit(prompt string) (string, bool) {
	out, err := exec.Command("/usr/bin/osascript",
		"-e", "on run argv", "-e", "activate",
		"-e", `text returned of (display dialog (item 1 of argv) default answer "" with title "net-merge")`,
		"-e", "end run", "--", prompt).CombinedOutput()
	if err != nil && !strings.Contains(string(out), "(-128)") { // -128 is Cancel
		logx.Printf("error: speed dialog: %v: %s\n", err, out)
	}
	return string(out), err == nil
}
