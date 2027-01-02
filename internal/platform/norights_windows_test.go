package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// The child tries what an administrator, and then the user, could do. Run elevated (as CI is) this shows
// that the rights are gone; otherwise there is less to lose, but it must still start.
func TestStartWithoutRights(t *testing.T) {
	if dir := os.Getenv("NET_MERGE_NO_RIGHTS_DIR"); dir != "" {
		admins, _ := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
		admin, err := windows.Token(0).IsMember(admins)
		fmt.Printf("admin=%v %v\n", admin, err)
		for name, d := range map[string]string{"programs": os.Getenv("ProgramFiles"), "user": dir} {
			f := filepath.Join(d, "net-merge-no-rights-test.txt")
			err := os.WriteFile(f, nil, 0o600)
			os.Remove(f)
			fmt.Printf("%s=%v\n", name, err == nil)
		}
		b, err := os.ReadFile(filepath.Join(dir, "status.json"))
		fmt.Printf("read=%s %v\n", b, err)
		os.Exit(0)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "status.json"), []byte("fine"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestStartWithoutRights$")
	cmd.Env = []string{"NET_MERGE_NO_RIGHTS_DIR=" + dir, "ProgramFiles=" + os.Getenv("ProgramFiles")}
	var out strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := StartWithoutRights(cmd); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	for _, want := range []string{"admin=false <nil>", "programs=false", "user=false", "read=fine <nil>"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in:\n%s", want, out.String())
		}
	}
}
