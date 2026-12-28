//go:build !windows

package tray

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// askLimit reads a speed cap from standard input. The macOS and Linux menus have no text box, and a
// tray started at sign-in has no terminal, so this usually reads nothing and the cap stays as it is;
// `net-merge limit` sets the same cap from a terminal. ok is false when nothing could be read.
func askLimit(adapter string) (string, bool) {
	fmt.Printf("%s ", customCapPrompt(adapter))
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(line), true
}
