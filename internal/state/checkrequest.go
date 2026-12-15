package state

import (
	"encoding/json"
	"os"
	"path/filepath"

	"net-merge/internal/engine"
)

// CheckRequest asks a running instance to switch its internet check (`net-merge internet-check`).
// It crosses ctl/ like a limit request, so the instance treats it as hostile and checks it again.
type CheckRequest struct {
	Mode string   `json:"mode"`
	DNS  []string `json:"dns,omitempty"`
}

func checkRequestPath(dir string) string { return filepath.Join(dir, "ctl", "check") }

func SendCheck(dir string, req CheckRequest) error {
	if _, err := engine.ParseInternetCheck(req.Mode, req.DNS); err != nil {
		return err
	}
	ctl := filepath.Join(dir, "ctl")
	if err := os.MkdirAll(ctl, 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(req)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(ctl, "check-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return ReplaceFile(tmp.Name(), checkRequestPath(dir))
}

// TakeCheck consumes a pending request; see TakeLimit for why it is renamed aside first.
func TakeCheck(dir string) (CheckRequest, bool) {
	p := checkRequestPath(dir)
	taken := p + ".taken"
	os.Remove(taken)
	if err := os.Rename(p, taken); err != nil {
		return CheckRequest{}, false
	}
	defer os.Remove(taken)
	b, ok := readLimitRequest(taken) // bounded regular-file read; no symlinks/FIFOs on Unix
	var req CheckRequest
	if !ok || json.Unmarshal(b, &req) != nil {
		return CheckRequest{}, false
	}
	if _, err := engine.ParseInternetCheck(req.Mode, req.DNS); err != nil {
		return CheckRequest{}, false
	}
	return req, true
}

// ApplyCheck stores a request in the settings: the mode, and the servers when it brings some (a
// click on Custom DNS in the menu brings none and keeps the saved ones).
func (s *Settings) ApplyCheck(req CheckRequest) {
	s.InternetCheck = req.Mode
	if req.Mode == "cloudflare-google" {
		s.InternetCheck = engine.CheckDefault
	}
	if req.Mode == engine.CheckCustomDNS && len(req.DNS) > 0 {
		s.CustomDNS = req.DNS
	}
}
