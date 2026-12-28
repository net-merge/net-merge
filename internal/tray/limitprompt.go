package tray

import (
	"fmt"
	"strings"

	"net-merge/internal/engine"
	"net-merge/internal/i18n"
)

// customCapPrompt is the question Custom... asks, naming the adapter the click was made on.
func customCapPrompt(adapter string) string {
	return fmt.Sprintf(i18n.S().CustomCapPrompt, adapter)
}

// parseCustomLimit reads a cap the way `net-merge limit` does. ok is false when ParseLimit refuses
// it, and the cap is then left as it was.
func parseCustomLimit(text string) (float64, bool) {
	mbitPerSec, err := engine.ParseLimit(text)
	if err != nil {
		return 0, false
	}
	return mbitPerSec, true
}

// customLimitPrefix is the start of a refusal, so a later cap that is accepted can clear it
// without clearing an unrelated error.
func customLimitPrefix() string {
	format := i18n.S().CustomCapBad
	if i := strings.Index(format, "%s"); i >= 0 {
		return format[:i]
	}
	return format
}

// customLimitError is what the menu reports for a speed it refused, in the interface language.
func customLimitError(text string) string {
	_, err := engine.ParseLimit(text)
	if err == nil {
		return ""
	}
	return fmt.Sprintf(i18n.S().CustomCapBad, err.Error())
}
