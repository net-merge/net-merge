package state

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAliasesAndOptInSurviveReload(t *testing.T) {
	dir := t.TempDir()
	p, err := LoadTrayPreferences(dir)
	if err != nil || !p.LookupISP || p.Aliases == nil {
		t.Fatalf("missing-file defaults: %+v %v", p, err)
	}
	p.LookupISP = false // unticked: it has to stay off
	if err := SaveTrayPreferences(dir, p); err != nil {
		t.Fatal(err)
	}
	if err := SetAlias(dir, "Ethernet 5", "خط البيت"); err != nil {
		t.Fatal(err)
	}
	p, err = LoadTrayPreferences(dir)
	if err != nil || p.LookupISP || p.Aliases["Ethernet 5"] != "خط البيت" {
		t.Fatalf("lost preferences: %+v %v", p, err)
	}
	if p.AutoPause != nil {
		t.Fatalf("unset autoPause should stay nil for older files: %v", *p.AutoPause)
	}
	off := false
	if _, err := UpdateTrayPreferences(dir, func(p *TrayPreferences) { p.AutoPause = &off }); err != nil {
		t.Fatal(err)
	}
	p, err = LoadTrayPreferences(dir)
	if err != nil || p.AutoPause == nil || *p.AutoPause {
		t.Fatalf("autoPause=false did not survive reload: %+v %v", p, err)
	}
	if err := SetAlias(dir, "Ethernet 5", ""); err != nil {
		t.Fatal(err)
	}
	p, _ = LoadTrayPreferences(dir)
	if p.LookupISP || p.AutoPause == nil || *p.AutoPause || len(p.Aliases) != 0 {
		t.Fatalf("removing an alias changed another preference: %+v", p)
	}
	if filepath.Dir(TrayPreferencesPath(dir)) != filepath.Dir(LimitsPath(dir)) {
		t.Fatal("aliases must live beside limits.json")
	}
}

// A damaged file reads as the defaults (ISP names on), not as everything off. A change made by
// hand moves it aside, keeping its content, instead of failing on every click.
func TestDamagedPreferencesAreSetAsideByAChange(t *testing.T) {
	dir := t.TempDir()
	path := TrayPreferencesPath(dir)
	if err := os.WriteFile(path, []byte(`{"lookupISP":false,"aliases":{"Eth`), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := LoadTrayPreferences(dir)
	if !errors.Is(err, ErrDamagedPreferences) || !p.LookupISP || p.Aliases == nil {
		t.Fatalf("damaged file read as %+v, %v", p, err)
	}
	if err := SetAlias(dir, "Ethernet", "Test"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path + ".broken"); string(b) != `{"lookupISP":false,"aliases":{"Eth` {
		t.Fatalf("the damaged file was not kept: %q", b)
	}
	p, err = LoadTrayPreferences(dir)
	if err != nil || !p.LookupISP || p.Aliases["Ethernet"] != "Test" {
		t.Fatalf("after the change: %+v, %v", p, err)
	}
}

func TestAliasRequestsAreBoundedValidatedAndConsumed(t *testing.T) {
	dir := t.TempDir()
	want := AliasRequest{Adapter: "Ethernet 5", Alias: "Jio phone"}
	if err := SendAlias(dir, want); err != nil {
		t.Fatal(err)
	}
	if got, ok := TakeAlias(dir); !ok || got != want {
		t.Fatalf("got=%+v ok=%v", got, ok)
	}
	if _, ok := TakeAlias(dir); ok {
		t.Fatal("request was applied twice")
	}
	for _, raw := range []string{`{"adapter":"","alias":"X"}`, `{"adapter":"Ethernet","alias":"bad\nrow"}`, strings.Repeat("x", 8<<10)} {
		if err := os.WriteFile(filepath.Join(dir, "ctl", "alias"), []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, ok := TakeAlias(dir); ok {
			t.Fatal("accepted an invalid request")
		}
	}
	if err := SendAlias(dir, AliasRequest{Adapter: "Ethernet", Alias: strings.Repeat("ع", 81)}); err == nil {
		t.Fatal("accepted an overlong alias")
	}
}
