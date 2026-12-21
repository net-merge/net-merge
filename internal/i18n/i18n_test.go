package i18n

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for _, want := range []Lang{EN, ZH} {
		for _, s := range []string{string(want), strings.ToUpper(string(want)), " " + string(want) + " "} {
			if got, ok := Parse(s); !ok || got != want {
				t.Errorf("Parse(%q) = %q, %v; want %q, true", s, got, ok, want)
			}
		}
	}
	for in, want := range map[string]Lang{"zh-CN": ZH, "zh-Hans": ZH, "cn": ZH, "chinese": ZH, "简体中文": ZH, "en-US": EN, "English": EN} {
		if got, ok := Parse(in); !ok || got != want {
			t.Errorf("Parse(%q) = %q, %v; want %q, true", in, got, ok, want)
		}
	}
	for _, bad := range []string{"", "fr", "zh-TW", "jp", "中文简体"} {
		if got, ok := Parse(bad); ok {
			t.Errorf("Parse(%q) = %q, true; want false", bad, got)
		}
	}
}

func TestFallbackAndSwitch(t *testing.T) {
	t.Cleanup(func() { Set(EN) })
	Set(EN)
	if got := T("Quit"); got != "Quit" {
		t.Errorf("English: T(Quit) = %q", got)
	}
	Set(ZH)
	if got := T("Quit"); got != "退出" {
		t.Errorf("Chinese: T(Quit) = %q", got)
	}
	// A string with no translation must come back as it went in, never empty.
	if got := T("no translation for this"); got != "no translation for this" {
		t.Errorf("missing translation: %q", got)
	}
	if got := F("Custom DNS (%s)", "1.1.1.1"); got != "自定义 DNS（1.1.1.1）" {
		t.Errorf("F = %q", got)
	}
}

// TestMenuRowsTranslated guards the rows the tray menu, its submenus and the header show: a row
// whose English text changes without the dictionary following would silently fall back to English.
func TestMenuRowsTranslated(t *testing.T) {
	t.Cleanup(func() { Set(EN) })
	Set(ZH)
	for _, key := range []string{
		"Show ISP Names", "Use All Adapters", "Game Mode", "Auto-Pause", "Internet Check",
		"Cool Down Phone", "Start at Sign-In", "Check For Updates", "Show Speed", "Language",
		"Start Merging", "Pause Merging", "Quit", "Unlimited",
		"Merging", "Paused", "Paused: One Connection", "Turning On...", "Error: ",
		" (Update Available)", "Total", "max ", "cooling ", "up", "no internet", "checking",
		"Cloudflare + Google", "Microsoft + Apple", "AliDNS (China)", "Network's Own DNS", "Custom DNS",
	} {
		if _, ok := dictZH[key]; !ok {
			t.Errorf("no Chinese text for %q", key)
		}
		if T(key) == key && key != "Cloudflare + Google" {
			t.Errorf("Chinese text for %q is the English one", key)
		}
	}
	// The menu is covered by TestMenuRowsTranslated; a tip with a verb must translate too.
	if got := F("Custom DNS (%s)", "x"); got == "Custom DNS (x)" {
		t.Errorf("Custom DNS (…) is untranslated")
	}
}
