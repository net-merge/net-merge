package i18n

import (
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// sortedLang is a small helper used to sort the values of dicts deterministically in tests.
// It lives here (not in production) because nothing outside tests needs it.
func sortedLang[V any](m map[Lang]V) []Lang {
	out := make([]Lang, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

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
		// English
		{"en", LangEN}, {"en-US", LangEN}, {"English", LangEN}, {"inglés", LangEN},
		// Simplified Chinese
		{"zh", LangZH}, {"zh-CN", LangZH}, {"中文", LangZH}, {"简体中文", LangZH}, {"simplified", LangZH},
		// Traditional Chinese (zh-TW/zh-HK are now LangZHT, not LangZH)
		{"zht", LangZHT}, {"zh-tw", LangZHT}, {"zh-TW", LangZHT}, {"zh-HK", LangZHT}, {"繁體中文", LangZHT}, {"traditional", LangZHT},
		// Japanese
		{"ja", LangJA}, {"ja-JP", LangJA}, {"japanese", LangJA}, {"日本語", LangJA},
		// French
		{"fr", LangFR}, {"fr-FR", LangFR}, {"french", LangFR}, {"français", LangFR},
		// German
		{"de", LangDE}, {"de-DE", LangDE}, {"german", LangDE}, {"deutsch", LangDE},
		// Spanish
		{"es", LangES}, {"es-ES", LangES}, {"spanish", LangES}, {"español", LangES},
		// Unknown
		{"", ""}, {"klingon", ""}, {"xx", ""},
	} {
		if got := Parse(c.in); got != c.want {
			t.Errorf("Parse(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestLangNameReturnsSelfLabel(t *testing.T) {
	cases := []struct {
		lang Lang
		want string
	}{
		{LangEN, "English"},
		{LangZH, "中文"},
		{LangZHT, "繁體中文"},
		{LangJA, "日本語"},
		{LangFR, "Français"},
		{LangDE, "Deutsch"},
		{LangES, "Español"},
		{"unknown", "unknown"}, // unknown code falls back to raw string
	}
	for _, c := range cases {
		if got := LangName(c.lang); got != c.want {
			t.Errorf("LangName(%q) = %q, want %q", c.lang, got, c.want)
		}
	}
}

func TestAllContainsAllSeven(t *testing.T) {
	got := All()
	if len(got) != 7 {
		t.Fatalf("All() len = %d, want 7", len(got))
	}
	want := []Lang{LangEN, LangZH, LangZHT, LangJA, LangFR, LangDE, LangES}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("All()[%d] = %q, want %q", i, got[i], w)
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
	Init("ja-JP")
	if Current() != LangJA {
		t.Fatalf("Init(ja-JP) = %q, want ja", Current())
	}
	Init("fr")
	if Current() != LangFR {
		t.Fatalf("Init(fr) = %q, want fr", Current())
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

func TestDetectMapsLocales(t *testing.T) {
	env := []struct {
		key   string
		value string
		want  Lang
	}{
		{"LANG", "ja-JP.UTF-8", LangJA},
		{"LANG", "fr_FR.utf8", LangFR},
		{"LANG", "de_DE", LangDE},
		{"LANG", "es_ES.UTF-8", LangES},
		{"LANG", "zh_TW.UTF-8", LangZHT},
		{"LANG", "zh_HK", LangZHT},
		{"LANG", "zh_CN.UTF-8", LangZH},
		{"LANG", "en_US.UTF-8", LangEN},
	}
	for _, c := range env {
		t.Run(c.value, func(t *testing.T) {
			// Not Detect: on Windows the system's own locale comes before these variables.
			t.Setenv(c.key, c.value)
			if got, _ := fromLocale(envLocale()); got != c.want {
				t.Errorf("%s=%q gives %q, want %q", c.key, c.value, got, c.want)
			}
		})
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

// TestENAllFieldsFilled asserts that the English source Dict has no blank string fields.
// If someone accidentally empties an English field, every language would fall back to blank.
func TestENAllFieldsFilled(t *testing.T) {
	v := reflect.ValueOf(en)
	typ := v.Type()
	for i := 0; i < v.NumField(); i++ {
		f := v.Field(i)
		if f.Kind() != reflect.String {
			continue
		}
		if f.String() == "" {
			t.Errorf("en.%s is blank — English must have every string field filled", typ.Field(i).Name)
		}
	}
}

// TestCheckTextsFilled asserts that every Internet Check row has a title and a tip in every
// language, so the submenu is never blank after a switch.
func TestCheckTextsFilled(t *testing.T) {
	modes := []string{"", "microsoft-apple", "alidns", "network", "custom"}
	for _, l := range sortedLang(dicts) {
		Set(l)
		for _, mode := range modes {
			if got := CheckTitle(mode); got == "" || got == mode {
				t.Errorf("%s: CheckTitle(%q) = %q", l, mode, got)
			}
			if got := CheckTip(mode); got == "" {
				t.Errorf("%s: CheckTip(%q) is blank", l, mode)
			}
		}
	}
	Set(LangEN)
}

// TestFallbackFillsBlankFields asserts that every non-English Dict has no blank string
// fields (the init-time fallback must have filled them), and that every Dict has the same
// number of string fields as English. If a translation is missing a field, it shows English
// text — never a blank menu row.
func TestFallbackFillsBlankFields(t *testing.T) {
	enFields := reflect.ValueOf(en).NumField()

	sorted := sortedLang(dicts)
	for _, l := range sorted {
		d := dicts[l]
		v := reflect.ValueOf(d).Elem()
		typ := v.Type()

		if v.NumField() != enFields {
			t.Errorf("%s: has %d fields, want %d (same as English)", l, v.NumField(), enFields)
			continue
		}

		for i := 0; i < v.NumField(); i++ {
			f := v.Field(i)
			if f.Kind() != reflect.String {
				continue
			}
			if f.String() == "" {
				t.Errorf("%s.%s is blank — fallback should have filled it from English", l, typ.Field(i).Name)
			}
		}
	}
}

// A translation with a %s more or fewer than English breaks the row it formats.
func TestVerbsMatchEnglish(t *testing.T) {
	verbs := regexp.MustCompile(`%[a-z%]`)
	ev := reflect.ValueOf(en)
	for _, d := range dicts {
		dv := reflect.ValueOf(*d)
		for i := 0; i < dv.NumField(); i++ {
			if dv.Field(i).Kind() != reflect.String {
				continue
			}
			want := strings.Join(verbs.FindAllString(ev.Field(i).String(), -1), "")
			if got := strings.Join(verbs.FindAllString(dv.Field(i).String(), -1), ""); got != want {
				t.Errorf("%s.%s has verbs %q, English has %q", d.Lang, dv.Type().Field(i).Name, got, want)
			}
		}
	}
}
