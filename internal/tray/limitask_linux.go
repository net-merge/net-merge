package tray

import (
	"os/exec"
	"strings"
)

// limitDialog is the desktop's own text box: zenity (GNOME and most others) or kdialog (KDE). Nil without either.
func limitDialog(prompt string) *exec.Cmd {
	if path, err := exec.LookPath("zenity"); err == nil {
		prompt = strings.ReplaceAll(prompt, "_", "__") // a single one marks a shortcut key
		return exec.Command(path, "--entry", "--title=net-merge", "--text="+prompt)
	}
	if path, err := exec.LookPath("kdialog"); err == nil {
		return exec.Command(path, "--title", "net-merge", "--inputbox", prompt)
	}
	return nil
}

func canAskLimit() bool { return limitDialog("") != nil }

// askLimit asks with limitDialog. ok is false when it is cancelled.
func askLimit(prompt string) (string, bool) {
	cmd := limitDialog(prompt)
	if cmd == nil { // uninstalled since the menu was built
		return "", false
	}
	out, err := cmd.Output()
	return string(out), err == nil
}
