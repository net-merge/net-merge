package state

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"net-merge/internal/logx"
)

// `net-merge on|off` polls status.json every 150 ms, so a write can land while a reader has the file
// open. On Windows a rename over a file someone has open fails, and a lost write is not just a missed
// update: Read sees a stale Updated, reports the instance as off, and `net-merge on` says it did not
// take effect while the tray menu shows it paused.
func TestWriteWhileAReaderHasStatusOpen(t *testing.T) {
	dir := t.TempDir()
	Write(dir, Status{Mode: "on", Updated: time.Now()})
	f, err := os.Open(filepath.Join(dir, "status.json"))
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(100*time.Millisecond, func() { f.Close() })

	Write(dir, Status{Mode: "off", Updated: time.Now()})

	st, ok := Read(dir)
	if !ok || st.Mode != "off" {
		t.Fatalf("the status did not update while a reader had it open: %+v, ok=%v", st, ok)
	}
}

// Write runs once a second: a failure that lasts is logged once, and again only after it cleared.
func TestWriteWarnsOncePerFailure(t *testing.T) {
	var buf bytes.Buffer
	logx.SetOutput(&buf)
	defer logx.SetOutput(os.Stdout)
	defer func() { lastWriteErr = "" }()
	failed := errors.New("access denied")
	for _, err := range []error{failed, failed, failed, nil, failed} {
		warnWrite("warning: updating the status: %v\n", err)
	}
	if n := strings.Count(buf.String(), "access denied"); n != 2 {
		t.Fatalf("logged %d times, want 2 (once per failure streak):\n%s", n, buf.String())
	}
}
