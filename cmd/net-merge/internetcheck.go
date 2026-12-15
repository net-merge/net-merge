package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"time"

	"net-merge/internal/engine"
	"net-merge/internal/platform"
	"net-merge/internal/state"
)

const internetCheckUsage = `usage: net-merge internet-check cloudflare-google|microsoft-apple|alidns|network
       net-merge internet-check <DNS server> [more DNS servers]   (up to 4, e.g. 223.5.5.5 119.29.29.29)

How net-merge tells that a connection reaches the internet. Change it when a connection shows
"no internet" although websites work on it: the network blocks 1.1.1.1 and 8.8.8.8.
  network   asks the DNS server each connection got from its router, ISP or phone`

func cmdInternetCheck(args []string) {
	fs := flag.NewFlagSet("internet-check", flag.ExitOnError)
	dir := fs.String("state-dir", state.DefaultDir(), "state directory")
	fs.Parse(args)
	if fs.NArg() == 0 {
		s, err := state.LoadSettings(*dir)
		if err != nil {
			die(err)
		}
		fmt.Printf("Internet check: %s\n\n%s\n", checkName(s), internetCheckUsage)
		return
	}
	req := state.CheckRequest{Mode: fs.Arg(0)}
	if !slices.Contains([]string{"cloudflare-google", engine.CheckMicrosoftApple, engine.CheckAliDNS, engine.CheckNetworkDNS}, req.Mode) {
		req = state.CheckRequest{Mode: engine.CheckCustomDNS, DNS: fs.Args()}
	}
	if err := checkApply(*dir, req, platform.InstanceRunning(), 4*time.Second); err != nil {
		fmt.Fprintln(os.Stderr, internetCheckUsage)
		die(err)
	}
	s, _ := state.LoadSettings(*dir)
	fmt.Printf("Internet check: %s\n", checkName(s))
}

func checkName(s state.Settings) string {
	switch s.InternetCheck {
	case engine.CheckDefault:
		return "cloudflare-google"
	case engine.CheckCustomDNS:
		return fmt.Sprintf("custom DNS %v", s.CustomDNS)
	}
	return s.InternetCheck
}

// checkApply saves the check, or hands it to the running instance and waits until it saved it.
func checkApply(dir string, req state.CheckRequest, running bool, wait time.Duration) error {
	if _, err := engine.ParseInternetCheck(req.Mode, req.DNS); err != nil {
		return err
	}
	if !running {
		s, _ := state.LoadSettings(dir) // a broken file is replaced
		s.ApplyCheck(req)
		return state.SaveSettings(dir, s)
	}
	if err := state.SendCheck(dir, req); err != nil {
		return err
	}
	var want state.Settings
	want.ApplyCheck(req)
	deadline := time.Now().Add(wait)
	for {
		if s, err := state.LoadSettings(dir); err == nil && s.InternetCheck == want.InternetCheck &&
			(req.Mode != engine.CheckCustomDNS || slices.Equal(s.CustomDNS, req.DNS)) {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("sent the internet check, but the running instance did not save it (it may need updating)")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// setCheck is what `run` does with a request from `net-merge internet-check`.
func setCheck(dir string, sched *engine.Scheduler, req state.CheckRequest) error {
	s, _ := state.LoadSettings(dir)
	s.ApplyCheck(req)
	c, err := s.Check()
	if err != nil {
		return err
	}
	if err := state.SaveSettings(dir, s); err != nil {
		return err
	}
	sched.SetInternetCheck(c)
	return nil
}
