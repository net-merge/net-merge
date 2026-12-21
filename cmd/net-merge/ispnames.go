package main

import (
	"flag"
	"fmt"
	"os"

	"net-merge/internal/state"
)

// cmdISPNames saves the tray's Show ISP Names choice without the tray, for the Windows installer's
// tick box. A tray that is already running picks it up at its next start.
func cmdISPNames(args []string) {
	fs := flag.NewFlagSet("isp-names", flag.ExitOnError)
	dir := fs.String("state-dir", state.DefaultDir(), "state directory")
	fs.Parse(args)
	if fs.NArg() != 1 || (fs.Arg(0) != "on" && fs.Arg(0) != "off") {
		fmt.Fprintln(os.Stderr, "usage: net-merge isp-names on|off")
		os.Exit(2)
	}
	if err := setISPNames(*dir, fs.Arg(0) == "on"); err != nil {
		die(err)
	}
	fmt.Printf("Show ISP Names is %s from the tray's next start.\n", fs.Arg(0))
}

func setISPNames(dir string, on bool) error {
	_, err := state.UpdateTrayPreferences(dir, func(p *state.TrayPreferences) { p.LookupISP = on })
	return err
}

// cmdUpdateCheck saves the tray's Check For Updates choice without the tray, for the Windows
// installer's tick box. A tray that is already running picks it up at its next start.
func cmdUpdateCheck(args []string) {
	fs := flag.NewFlagSet("update-check", flag.ExitOnError)
	dir := fs.String("state-dir", state.DefaultDir(), "state directory")
	fs.Parse(args)
	if fs.NArg() != 1 || (fs.Arg(0) != "on" && fs.Arg(0) != "off") {
		fmt.Fprintln(os.Stderr, "usage: net-merge update-check on|off")
		os.Exit(2)
	}
	if err := setUpdateCheck(*dir, fs.Arg(0) == "on"); err != nil {
		die(err)
	}
	fmt.Printf("Check For Updates is %s from the tray's next start.\n", fs.Arg(0))
}

// setUpdateCheck keeps the other settings; an unreadable settings.json is an error, not replaced.
func setUpdateCheck(dir string, on bool) error {
	s, err := state.LoadSettings(dir)
	if err != nil {
		return err
	}
	s.NoUpdateCheck = !on
	return state.SaveSettings(dir, s)
}
