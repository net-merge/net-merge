package dashboard

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const program = "#!/bin/sh\necho http://127.0.0.1:5/\necho \"$@\" $HOME > args\n"

// serve offers file as the release and expects one with the checksum of want.
func serve(t *testing.T, file, want string) {
	t.Helper()
	oldSums, oldReleases := sums, releases
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v"+Version+"/"+asset() {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, file)
	}))
	sums = fmt.Sprintf("# comment\n%x  other\n%x  %s\n", sha256.Sum256(nil), sha256.Sum256([]byte(want)), asset())
	releases = srv.URL
	t.Cleanup(func() { srv.Close(); sums, releases = oldSums, oldReleases })
}

func TestInstallRefusesAnotherFile(t *testing.T) {
	serve(t, program+"evil", program)
	dir := filepath.Join(t.TempDir(), "new")
	if err := Install(context.Background(), filepath.Join(dir, "dashboard")); err == nil || !strings.Contains(err.Error(), "expects") {
		t.Fatalf("Install = %v, want a refusal", err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("a refused file left %v", left)
	}
}

func TestInstallStartRemove(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in is a shell script")
	}
	serve(t, program, program)
	dir := t.TempDir()
	path := filepath.Join(dir, "dashboard")
	if Installed(path) {
		t.Fatal("installed before Install")
	}
	if err := Install(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	if !Installed(path) {
		t.Fatal("not installed after Install")
	}
	url, err := Start(path, dir)
	if err != nil || url != "http://127.0.0.1:5/" {
		t.Fatalf("Start = %q, %v", url, err)
	}
	if again, err := Start(path, dir); err != nil || again != url {
		t.Errorf("a second Start = %q, %v, want the running one at %q", again, err, url)
	}

	if err := os.WriteFile(path, []byte(program+"# changed\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if Installed(path) {
		t.Error("a changed file counts as installed")
	}
	if _, err := Start(path, dir); err == nil {
		t.Error("a changed file was started")
	}
	for range 2 { // removing what is gone is fine
		if err := Remove(path); err != nil {
			t.Error(err)
		}
	}
}

func TestStartRefusesAnotherAddress(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in is a shell script")
	}
	elsewhere := strings.Replace(program, "127.0.0.1:5", "127.0.0.1.evil.example", 1)
	serve(t, elsewhere, elsewhere)
	path := filepath.Join(t.TempDir(), "dashboard")
	if err := Install(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	if url, err := Start(path, t.TempDir()); err == nil {
		t.Errorf("Start = %q, want an error", url)
	}
}

// Without checksums for this system nothing is offered, and no file passes for the dashboard.
func TestNoChecksum(t *testing.T) {
	old := sums
	sums = "# none\n"
	defer func() { sums = old }()
	if Available() || matches(nil) {
		t.Error("a dashboard without a checksum is offered")
	}
}
