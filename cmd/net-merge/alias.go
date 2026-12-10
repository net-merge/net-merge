package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"net-merge/internal/i18n"
	"net-merge/internal/platform"
	"net-merge/internal/state"
)

func cmdAlias(args []string) {
	fs := flag.NewFlagSet("alias", flag.ExitOnError)
	dir := fs.String("state-dir", state.DefaultDir(), "state directory")
	fs.Parse(args)
	initLanguage(*dir)
	rest := fs.Args()
	if len(rest) < 1 || len(rest) > 2 {
		fmt.Fprintln(os.Stderr, i18n.S().CLI.AliasUsage)
		os.Exit(2)
	}
	name, alias := strings.TrimSpace(rest[0]), ""
	if len(rest) == 2 {
		alias = strings.TrimSpace(rest[1])
	}
	if err := aliasApply(*dir, name, alias, platform.InstanceRunning(), 4*time.Second); err != nil {
		die(err)
	}
	if alias == "" {
		fmt.Printf(i18n.S().CLI.AliasRemoved, name)
	} else {
		fmt.Printf(i18n.S().CLI.AliasSet, name, alias)
	}
}

func aliasApply(dir, name, alias string, running bool, wait time.Duration) error {
	if err := state.ValidateAlias(name, alias); err != nil {
		return err
	}
	if !running {
		return state.SetAlias(dir, name, alias)
	}
	if err := state.SendAlias(dir, state.AliasRequest{Adapter: name, Alias: alias}); err != nil {
		return err
	}
	deadline := time.Now().Add(wait)
	for {
		if p, err := state.LoadTrayPreferences(dir); err == nil && p.Aliases[name] == alias {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s", i18n.S().CLI.AliasNotSaved)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
