package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"net-merge/internal/engine"
)

const settingsVersion = 1

// Settings are the tray choices that have to outlive a restart. Start at sign-in launches a bare
// `net-merge tray`, so a choice that lived only in a flag would be lost there.
type Settings struct {
	// PhoneCooling holds a phone hotspot to a lower speed after long heavy use (engine/phone.go).
	PhoneCooling bool `json:"phone_cooling"`
	// GameMode keeps new connections off a link that carries a game or a call (engine/flowconn.go).
	GameMode bool `json:"game_mode"`
	// NoUpdateCheck is the unticked Check For Updates box. Stored the negative way: on by default.
	NoUpdateCheck bool `json:"no_update_check"`
	// HideSpeed is the unticked Show Speed box (macOS menu bar). Stored the negative way: on by default.
	HideSpeed bool `json:"hide_speed"`
	// Megabytes is the ticked "speeds in MB/s" box: speeds show in MB/s instead of Mbps. Off by default.
	Megabytes bool `json:"megabytes"`
	// MenuSpeeds is the ticked "live speeds in menu" box (GNOME only): off by default, because every
	// update makes GNOME Shell reload the menu.
	MenuSpeeds bool `json:"menu_speeds"`
	// PlainMenu makes a click on the Windows tray icon open the plain native menu instead of the drawn
	// one, for remote desktop and streaming tools that close the drawn menu as soon as it opens (#114).
	PlainMenu bool `json:"plain_menu"`
	// Language is the tray's UI language. Known codes: "en", "zh", "zht", "ja", "fr", "de", "es".
	// Empty means detect from the system, or English.
	Language string `json:"language,omitempty"`
	// InternetCheck is what tells whether an adapter reaches the internet (engine.ParseInternetCheck):
	// "" (Cloudflare and Google), "microsoft-apple", "alidns", "network" (each adapter's own DNS
	// servers) or "custom" (CustomDNS). For networks that block the usual addresses (#128, #130).
	InternetCheck string `json:"internet_check,omitempty"`
	// CustomDNS are the DNS servers of InternetCheck "custom", kept when another check is picked.
	CustomDNS []string `json:"custom_dns,omitempty"`
}

// Check is the internet check these settings ask for, or the default one if they make no sense.
func (s Settings) Check() (engine.InternetCheck, error) {
	c, err := engine.ParseInternetCheck(s.InternetCheck, s.CustomDNS)
	if err != nil {
		return engine.InternetCheck{}, fmt.Errorf("internet_check in settings.json: %w", err)
	}
	return c, nil
}

type settingsFile struct {
	Version int `json:"version"`
	Settings
}

// SettingsPath is where the settings live: next to limits.json, so on macOS they survive a reboot
// too (see LimitsPath).
func SettingsPath(dir string) string {
	return filepath.Join(limitsDir(dir), "settings.json")
}

// LoadSettings reads the saved settings. A missing file means the defaults, not an error.
func LoadSettings(dir string) (Settings, error) {
	b, err := os.ReadFile(SettingsPath(dir))
	if errors.Is(err, os.ErrNotExist) {
		return Settings{}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	var f settingsFile
	if err := json.Unmarshal(b, &f); err != nil {
		return Settings{}, fmt.Errorf("%s: %w", SettingsPath(dir), err)
	}
	return f.Settings, nil
}

// SaveSettings writes the settings atomically, so a crash mid-write cannot leave a broken file.
func SaveSettings(dir string, s Settings) error {
	if err := os.MkdirAll(limitsDir(dir), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(settingsFile{Version: settingsVersion, Settings: s}, "", "  ")
	if err != nil {
		return err
	}
	tmp := SettingsPath(dir) + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return ReplaceFile(tmp, SettingsPath(dir))
}
