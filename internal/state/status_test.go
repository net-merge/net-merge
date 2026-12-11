package state

import (
	"os"
	"path/filepath"
	"testing"
	"time"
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
