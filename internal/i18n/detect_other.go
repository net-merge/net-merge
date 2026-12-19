//go:build !windows

package i18n

// osLocale is only meaningful on Windows; POSIX locales come from the environment (see detect.go).
func osLocale() string { return "" }
