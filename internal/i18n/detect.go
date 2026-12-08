package i18n

import (
	"os"
	"strings"
)

// Detect returns the language to use when the user has not saved one: Chinese when the OS reports a
// Chinese locale, English otherwise. A language only works here once it has a Dict in i18n.go.
func Detect() Lang {
	if isChinese(osLocale()) || isChinese(envLocale()) {
		return LangZH
	}
	return LangEN
}

func isChinese(locale string) bool {
	locale = strings.ToLower(strings.TrimSpace(locale))
	if i := strings.IndexByte(locale, '.'); i >= 0 { // strip the encoding: zh_CN.UTF-8
		locale = locale[:i]
	}
	return strings.HasPrefix(locale, "zh")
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
