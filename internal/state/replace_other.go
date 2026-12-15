//go:build !windows

package state

import "os"

// ReplaceFile renames tmp over dst.
func ReplaceFile(tmp, dst string) error { return os.Rename(tmp, dst) }
