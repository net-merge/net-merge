//go:build !windows

package icon

import _ "embed"

// Made from logo/tray-on.svg and logo/tray-off.svg by logo/build.py.
var (
	//go:embed tray-on.png
	trayOn []byte
	//go:embed tray-off.png
	trayOff []byte
)

// Tray is the icon in the format the tray library expects on this OS: its Linux backend decodes
// PNG but not ICO. It is in color while merging and gray while paused.
func Tray(on bool) []byte {
	if on {
		return trayOn
	}
	return trayOff
}
