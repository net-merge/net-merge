// Package dashboard installs and starts the optional web dashboard, github.com/net-merge/dashboard: a
// page with live speeds that only this computer can open, and that can't change anything.
//
// This net-merge carries the checksums of one dashboard release and runs no other file, so a file swapped
// on GitHub later, or on this computer, is refused.
package dashboard

import (
	"bufio"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"net-merge/internal/platform"
	"net-merge/internal/state"
)

// Version is the dashboard release that SHA256SUMS belongs to. Change both together.
const Version = "0.1.0"

//go:embed SHA256SUMS
var sums string

var releases = "https://github.com/net-merge/dashboard/releases/download" // tests use a local server

// maxSize guards against a wrong server; the dashboard is about 6 MB.
const maxSize = 64 << 20

func asset() string {
	name := "net-merge-dashboard-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

// checksum is what the dashboard for this system must have, or "" if there is none for it.
func checksum() string {
	for line := range strings.Lines(sums) {
		if f := strings.Fields(line); len(f) == 2 && strings.TrimPrefix(f[1], "*") == asset() {
			return f[0]
		}
	}
	return ""
}

// Available reports whether this net-merge knows a dashboard for this system.
func Available() bool { return checksum() != "" }

// Path is where the dashboard is kept: beside net-merge on Windows (Program Files), with the caps on
// macOS, both of which only an administrator can write to, and in the user's own folder on Linux.
func Path(stateDir string) (string, error) {
	if runtime.GOOS == "windows" {
		exe, err := os.Executable()
		return filepath.Join(filepath.Dir(exe), "net-merge-dashboard.exe"), err
	}
	return filepath.Join(filepath.Dir(state.TrayPreferencesPath(stateDir)), "net-merge-dashboard"), nil
}

// Installed reports whether path is the dashboard this net-merge expects. An older one is not.
func Installed(path string) bool {
	b, err := os.ReadFile(path)
	return err == nil && matches(b)
}

func matches(b []byte) bool {
	got := sha256.Sum256(b)
	return Available() && hex.EncodeToString(got[:]) == checksum()
}

// Install downloads the dashboard to path. The file is checked in memory, before any of it is on disk.
func Install(ctx context.Context, path string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releases+"/v"+Version+"/"+asset(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "net-merge")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download: %s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxSize))
	if err != nil {
		return err
	}
	if !matches(b) {
		return errors.New("the download is not the file this net-merge expects, so it was not installed")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "net-merge-dashboard-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(b)
	if err := errors.Join(err, tmp.Chmod(0o755), tmp.Close()); err != nil {
		return err
	}
	return state.ReplaceFile(tmp.Name(), path)
}

// running is the dashboard that Start started last. The tray runs Start and Remove one at a time.
var running struct {
	proc  *os.Process
	url   string
	ended chan struct{} // closed when it has ended
}

func isRunning() bool {
	if running.proc == nil {
		return false
	}
	select {
	case <-running.ended:
		return false
	default:
		return true
	}
}

// Remove takes the dashboard off this computer. It ends it first: Windows keeps the file of a running program.
func Remove(path string) error {
	if isRunning() {
		running.proc.Kill()
		<-running.ended
	}
	if err := os.Remove(path); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Start runs the dashboard without net-merge's rights, unless it still runs, and returns the address of its
// page. It ends by itself a few minutes after the page is closed.
func Start(path, stateDir string) (url string, err error) {
	if !Installed(path) {
		return "", errors.New("the installed file is not the one this net-merge expects")
	}
	if isRunning() {
		return running.url, nil
	}
	cmd := exec.Command(path, "-status", filepath.Join(stateDir, "status.json"), "-names", state.TrayPreferencesPath(stateDir))
	cmd.Dir = filepath.Dir(path)
	cmd.Env = []string{} // whatever is in ours is not its business
	out, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := platform.StartWithoutRights(cmd); err != nil {
		return "", err
	}
	late := time.AfterFunc(20*time.Second, func() { cmd.Process.Kill() }) // ends the read below
	line, err := bufio.NewReader(io.LimitReader(out, 200)).ReadString('\n')
	if !late.Stop() {
		err = errors.New("it did not start in time")
	}
	url = strings.TrimSpace(line)
	if err == nil && !strings.HasPrefix(url, "http://127.0.0.1:") {
		err = fmt.Errorf("unexpected address %q", url)
	}
	if err != nil {
		cmd.Process.Kill()
		cmd.Wait()
		return "", fmt.Errorf("starting it: %w", err)
	}
	ended := make(chan struct{})
	running.proc, running.url, running.ended = cmd.Process, url, ended
	go func() {
		cmd.Wait()
		close(ended)
	}()
	return url, nil
}
