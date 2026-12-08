package i18n

import (
	"os"
	"strings"
)

// Detect returns the language to use when the user has not saved one. It maps the OS locale to the
// closest Dict we ship; if nothing matches it falls back to English. A new language only auto-detects
// once isXxx() is added here and its Dict is registered in dicts.
func Detect() Lang {
	loc := osLocale()
	if loc == "" {
		loc = envLocale()
	}
	if l, ok := fromLocale(loc); ok {
		return l
	}
	return LangEN
}

// fromLocale matches a raw locale string (e.g. "ja-JP", "fr_FR.UTF-8", "de_DE") to one of our
// shipped Dicts. Returns ("", false) when nothing matches — callers fall back to English.
func fromLocale(locale string) (Lang, bool) {
	locale = canonicalizeLocale(locale)
	if locale == "" {
		return "", false
	}
	switch {
	case strings.HasPrefix(locale, "zh-hant"), strings.HasPrefix(locale, "zh-tw"),
		strings.HasPrefix(locale, "zh-hk"), strings.HasPrefix(locale, "zh-mo"):
		return LangZHT, true
	case strings.HasPrefix(locale, "zh"):
		return LangZH, true
	case strings.HasPrefix(locale, "ja"):
		return LangJA, true
	case strings.HasPrefix(locale, "fr"):
		return LangFR, true
	case strings.HasPrefix(locale, "de"):
		return LangDE, true
	case strings.HasPrefix(locale, "es"):
		return LangES, true
	case strings.HasPrefix(locale, "en"):
		return LangEN, true
	}
	return "", false
}

// canonicalizeLocale drops underscore, dash, dot, and encoding suffixes so "zh-CN.UTF-8", "zh_CN",
// and "zh" all collapse to "zh". Keeps the language prefix lowercase for matching.
func canonicalizeLocale(locale string) string {
	locale = strings.ToLower(strings.TrimSpace(locale))
	if locale == "" || locale == "c" || locale == "posix" {
		return ""
	}
	// strip encoding: "ja-JP.UTF-8" → "ja-JP"
	if i := strings.IndexByte(locale, '.'); i >= 0 {
		locale = locale[:i]
	}
	// normalize separators: "ja_JP" → "ja-jp"
	locale = strings.ReplaceAll(locale, "_", "-")
	return locale
}

// envLocale reads the usual POSIX locale variables. Windows sets none reliably, so osLocale handles
// it there.
func envLocale() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
		if v := os.Getenv(k); v != "" && v != "C" && v != "POSIX" {
			return v
		}
	}
	return ""
}
