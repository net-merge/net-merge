package tun

import (
	"os"
	"path/filepath"
	"testing"
)

// The weak-host file sits in Temp, where a program without admin rights can plant a link to a file of
// its choosing, and net-merge writes it while elevated. That file must stay untouched.
func TestWriteStrongHostFileDoesNotFollowAPlantedLink(t *testing.T) {
	const note = "ipv4 14 weakhostsend=enabled forwarding=disabled"
	for _, plant := range []struct {
		name string
		link func(old, new string) error
	}{
		{"symbolic", os.Symlink},
		{"hard", os.Link},
	} {
		t.Run(plant.name, func(t *testing.T) {
			dir := t.TempDir()
			victim := filepath.Join(dir, "victim.txt")
			if err := os.WriteFile(victim, []byte("do not touch"), 0o644); err != nil {
				t.Fatal(err)
			}
			old := strongHostFile
			strongHostFile = filepath.Join(dir, "net-merge-weakhost.txt")
			defer func() { strongHostFile = old }()
			if err := plant.link(victim, strongHostFile); err != nil {
				t.Skipf("cannot create a %s link here: %v", plant.name, err)
			}

			writeStrongHostFile([]byte(note))

			if b, err := os.ReadFile(victim); err != nil || string(b) != "do not touch" {
				t.Fatalf("wrote through the link: %q, %v", b, err)
			}
			if b, err := os.ReadFile(strongHostFile); err != nil || string(b) != note {
				t.Fatalf("the note is not in place: %q, %v", b, err)
			}
		})
	}
}
