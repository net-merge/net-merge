package state

import (
	"encoding/json"
	"os"
	"path/filepath"

	"net-merge/internal/i18n"
)

// LanguageRequest asks a running tray to switch its interface language (`net-merge language zh`).
// It crosses ctl/ like a check request, so the instance treats it as hostile and parses it again
// instead of trusting it.
type LanguageRequest struct {
	Language string `json:"language"`
}

func languageRequestPath(dir string) string { return filepath.Join(dir, "ctl", "language") }

// SendLanguage drops the request for a running instance.
func SendLanguage(dir, lang string) error {
	l, ok := i18n.Parse(lang)
	if !ok {
		return i18n.ErrUnknown
	}
	ctl := filepath.Join(dir, "ctl")
	if err := os.MkdirAll(ctl, 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(LanguageRequest{Language: string(l)})
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(ctl, "language-*.tmp")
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
	return ReplaceFile(tmp.Name(), languageRequestPath(dir))
}

// TakeLanguage consumes a pending request; see TakeLimit for why it is renamed aside first.
func TakeLanguage(dir string) (i18n.Lang, bool) {
	p := languageRequestPath(dir)
	taken := p + ".taken"
	os.Remove(taken)
	if err := os.Rename(p, taken); err != nil {
		return "", false
	}
	defer os.Remove(taken)
	b, ok := readLimitRequest(taken)
	var req LanguageRequest
	if !ok || json.Unmarshal(b, &req) != nil {
		return "", false
	}
	l, ok := i18n.Parse(req.Language)
	if !ok {
		return "", false
	}
	return l, true
}
