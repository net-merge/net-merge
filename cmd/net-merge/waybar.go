package main

import (
	"encoding/json"
	"html"
	"strings"

	"net-merge/internal/state"
	"net-merge/internal/tray"
)

// waybarJSON is one line for a waybar custom module ("return-type": "json"): the total speed as the
// text, each adapter in the tooltip, and the class "on" or "off". Waybar reads text as markup. Speeds are in
// the unit picked in the tray (tray.SetMegabytes).
func waybarJSON(st *state.Status, on bool) string {
	out := struct {
		Text    string `json:"text"`
		Tooltip string `json:"tooltip"`
		Class   string `json:"class"`
	}{"off", "net-merge is off", "off"}
	if on {
		var down, up float64
		lines := []string{"net-merge is on (" + strings.TrimSpace(tray.RateUnit()) + ")"}
		for _, n := range st.NICs {
			if !n.Present {
				continue
			}
			down, up = down+n.LinkIn, up+n.LinkOut
			lines = append(lines, html.EscapeString(n.Name)+"  ↓"+tray.Rate(n.LinkIn)+" ↑"+tray.Rate(n.LinkOut))
		}
		out.Text, out.Tooltip, out.Class = "↓"+tray.Rate(down)+" ↑"+tray.Rate(up), strings.Join(lines, "\n"), "on"
	}
	b, _ := json.Marshal(out)
	return string(b)
}
