package dashboard

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The dashboard in these tests is this test program itself, started the way Start starts a dashboard. One
// whose file is called elsewhere names another computer.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "-status" {
		host := "127.0.0.1:5"
		if strings.Contains(filepath.Base(os.Args[0]), "elsewhere") {
			host = "127.0.0.1.evil.example"
		}
		fmt.Printf("http://%s/\n", host)
		time.Sleep(time.Minute) // still running when it is removed
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func standIn(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// tempDir is one that the user behind sudo can read too: the dashboard runs as them.
func tempDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(filepath.Dir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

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
	serve(t, "another program", "the dashboard")
	dir := filepath.Join(t.TempDir(), "new")
	if err := Install(context.Background(), filepath.Join(dir, "dashboard")); err == nil || !strings.Contains(err.Error(), "expects") {
		t.Fatalf("Install = %v, want a refusal", err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("a refused file left %v", left)
	}
}

func TestInstallStartRemove(t *testing.T) {
	program := standIn(t)
	serve(t, program, program)
	dir := tempDir(t)
	path := filepath.Join(dir, "dashboard.exe")
	if Installed(path) {
		t.Fatal("installed before Install")
	}
	if err := Install(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	if !Installed(path) {
		t.Fatal("not installed after Install")
	}

	if err := os.WriteFile(path, []byte(program+"changed"), 0o755); err != nil {
		t.Fatal(err)
	}
	if Installed(path) {
		t.Error("a changed file counts as installed")
	}
	if _, err := Start(path, dir); err == nil {
		t.Error("a changed file was started")
	}
	if err := Install(context.Background(), path); err != nil { // as when a new net-merge brings a new one
		t.Fatal(err)
	}

	url, err := Start(path, dir)
	if err != nil || url != "http://127.0.0.1:5/" {
		t.Fatalf("Start = %q, %v", url, err)
	}
	first := running.proc.Pid
	if again, err := Start(path, dir); err != nil || again != url || running.proc.Pid != first {
		t.Errorf("a second Start = %q, %v, want the running one at %q", again, err, url)
	}
	for range 2 { // removing what is gone is fine
		if err := Remove(path); err != nil {
			t.Error(err)
		}
	}
	if isRunning() {
		t.Error("the dashboard still runs after Remove")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the file is still there after Remove: %v", err)
	}
}

func TestStartRefusesAnotherAddress(t *testing.T) {
	program := standIn(t)
	serve(t, program, program)
	path := filepath.Join(tempDir(t), "elsewhere.exe")
	if err := Install(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	if url, err := Start(path, t.TempDir()); err == nil || !strings.Contains(err.Error(), "unexpected address") {
		t.Errorf("Start = %q, %v, want a refusal of its address", url, err)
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
