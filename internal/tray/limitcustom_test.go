package tray

import (
	"strings"
	"testing"

	"net-merge/internal/i18n"
)

// A typed speed goes through the same check as `net-merge limit`. A refused one is asked again, with the
// reason, and Cancel leaves the cap alone.
func TestCustomLimitAsksUntilItGetsASpeed(t *testing.T) {
	for _, c := range []struct {
		typed []string
		want  float64
		ok    bool
	}{
		{[]string{"80"}, 80, true},
		{[]string{" 7.5\n"}, 7.5, true}, // zenity and osascript end the line
		{[]string{"unlimited"}, 0, true},
		{[]string{"fast", "0.01", "", "80"}, 80, true},
		{[]string{"fast"}, 0, false},
		{nil, 0, false},
	} {
		var prompts []string
		got, ok := customLimit("Ethernet 3", func(prompt string) (string, bool) {
			prompts = append(prompts, prompt)
			if len(prompts) > len(c.typed) {
				return "", false // Cancel
			}
			return c.typed[len(prompts)-1], true
		})
		if got != c.want || ok != c.ok {
			t.Errorf("%q: got %v, %v; want %v, %v", c.typed, got, ok, c.want, c.ok)
		}
		for i, p := range prompts {
			if !strings.Contains(p, "Ethernet 3") || strings.Contains(p, "\n\n") != (i > 0) {
				t.Errorf("%q: question %d is %q", c.typed, i, p)
			}
		}
	}
}

func TestCustomCapTextInEveryLanguage(t *testing.T) {
	defer i18n.Set(i18n.LangEN)
	for _, l := range i18n.All() {
		i18n.Set(l)
		d := i18n.S()
		if d.CustomCap == "" || d.CustomCapTip == "" || strings.Count(d.CustomCapPrompt, "%s") != 1 {
			t.Errorf("%s: bad custom cap text %q, %q, %q", l, d.CustomCap, d.CustomCapTip, d.CustomCapPrompt)
		}
		if got := customTitle(80); !strings.HasSuffix(got, " (80 Mbit/s)...") || strings.Count(got, "...") != 1 {
			t.Errorf("%s: the row in use reads %q", l, got)
		}
	}
}
