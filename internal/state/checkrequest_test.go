package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckRequestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if err := SendCheck(dir, CheckRequest{Mode: "custom", DNS: []string{"223.5.5.5"}}); err != nil {
		t.Fatal(err)
	}
	req, ok := TakeCheck(dir)
	if !ok || req.Mode != "custom" || req.DNS[0] != "223.5.5.5" {
		t.Fatalf("got %+v, %v", req, ok)
	}
	var s Settings
	s.ApplyCheck(req)
	s.ApplyCheck(CheckRequest{Mode: "network"})
	if c, err := s.Check(); err != nil || c.Mode != "network" || s.CustomDNS[0] != "223.5.5.5" {
		t.Fatalf("switching away from custom must keep its servers: %+v, %+v, %v", s, c, err)
	}
	s.ApplyCheck(CheckRequest{Mode: "custom"}) // the menu's Custom DNS item
	if c, err := s.Check(); err != nil || c.Mode != "custom" || c.DNS[0].String() != "223.5.5.5:53" {
		t.Fatalf("ticking Custom DNS must use the saved servers: %+v, %v", c, err)
	}
	if err := SendCheck(dir, CheckRequest{Mode: "custom"}); err == nil {
		t.Fatal("sent custom with no servers")
	}
}

// ctl/ is writable by every user: a planted request is checked again by the instance.
func TestTakeCheckRefusesAPlantedRequest(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "ctl"), 0o755)
	os.WriteFile(checkRequestPath(dir), []byte(`{"mode":"custom","dns":["0.0.0.0"]}`), 0o644)
	if req, ok := TakeCheck(dir); ok {
		t.Fatalf("took %+v", req)
	}
}
