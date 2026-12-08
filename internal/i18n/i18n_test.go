package i18n

import (
	"os"
	"testing"
)

func TestDefaultsToEnglish(t *testing.T) {
	Set(LangEN)
	if got := S().StateMerging; got != "Merging" {
		t.Fatalf("default = %q, want English", got)
	}
}

func TestSetSwitchesLanguage(t *testing.T) {
	Set(LangZH)
	defer Set(LangEN)
	if Current() != LangZH {
		t.Fatalf("Current = %q, want zh", Current())
	}
	if got := S().StateMerging; got != "融合中" {
		t.Fatalf("zh merging = %q", got)
	}
	Set(LangEN)
	if got := S().StateMerging; got != "Merging" {
		t.Fatalf("back to en = %q", got)
	}
}

func TestParseAcceptsVariants(t *testing.T) {
	for _, c := range []struct {
		in   string
		want Lang
	}{
		{"en", LangEN}, {"en-US", LangEN}, {"English", LangEN},
		{"zh", LangZH}, {"zh-CN", LangZH}, {"zh_TW", LangZH}, {"中文", LangZH},
		{"", ""}, {"fr", ""}, {"japanese", ""},
	} {
		if got := Parse(c.in); got != c.want {
			t.Errorf("Parse(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestInitUsesSavedWhenKnown(t *testing.T) {
	defer Set(LangEN)
	Init("zh-CN")
	if Current() != LangZH {
		t.Fatalf("Init(zh-CN) = %q, want zh", Current())
	}
	Init("en")
	if Current() != LangEN {
		t.Fatalf("Init(en) = %q, want en", Current())
	}
}

func TestInitFallsBackToDetection(t *testing.T) {
	defer Set(LangEN)
	os.Unsetenv("LANG")
	os.Unsetenv("LC_ALL")
	os.Unsetenv("LC_MESSAGES")
	os.Unsetenv("LANGUAGE")
	// Unknown saved code forces detection; a clean env is English.
	Init("klingon")
	if Current() != LangEN {
		t.Fatalf("detected = %q, want en", Current())
	}
}

func TestStateTranslatesKnownWords(t *testing.T) {
	Set(LangZH)
	defer Set(LangEN)
	for _, c := range []struct{ in, want string }{
		{"up", "正常"}, {"no internet", "无网络"}, {"checking", "检测中"}, {"-", "-"},
		{"mystery", "mystery"}, // unknown words pass through
	} {
		if got := State(c.in); got != c.want {
			t.Errorf("State(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
