package tray

import (
	"os"
	"strings"
)

// GNOME Shell reloads the whole tray menu, icons included, on its UI thread each time any label
// changes, so live speeds are left out of the menu there unless the user ticks them on.
var gnomeMenu = strings.Contains(os.Getenv("XDG_CURRENT_DESKTOP"), "GNOME")
