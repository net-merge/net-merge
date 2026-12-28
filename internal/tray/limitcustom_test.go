package tray

import (
	"strings"
	"sync"
	"testing"

	"net-merge/internal/i18n"
)

// Custom... carries the adapter the row showed when it was clicked and no speed of its own: the
// click handler asks for the speed afterwards, so this value must not be a cap.
func TestCustomLimitClickCarriesNoSpeed(t *testing.T) {
	u := &trayUI{}
	u.setRowName(0, "Ethernet 3")
	click := u.limitClickFor(0, customLimit)
	u.setRowName(0, "Wi-Fi")
	if !click.custom {
		t.Fatal("a click on Custom... is not marked as one")
	}
	if click.mbitPerSec != 0 {
		t.Fatalf("Custom... carries %v Mbit/s, it should carry none", click.mbitPerSec)
	}
	if click.name != "Ethernet 3" {
		t.Fatalf("the click carries %q, it was made on Ethernet 3", click.name)
	}
}

// The question is asked on the click's goroutine, with the adapter the row showed then, and a
// cancelled question returns nothing to apply.
func TestAskCustomLimitUsesTheAdapterAndCanBeCancelled(t *testing.T) {
	u := &trayUI{}
	var asked string
	u.askLimit = func(adapter string) (string, bool) {
		asked = adapter
		return "", false
	}
	text, ok := u.askCustomLimit("Ethernet 3")
	if ok || text != "" {
		t.Fatalf("a cancelled question returned %q, %v", text, ok)
	}
	if asked != "Ethernet 3" {
		t.Fatalf("asked %q, want Ethernet 3", asked)
	}
	if _, ok := u.askCustomLimit(""); ok {
		t.Fatal("a click with no adapter still asked")
	}
}

// The extra row a non-preset cap gets is reused for the next one, so a click must set the cap the
// row shows now, not the one it was created with.
func TestOtherLimitClickUsesTheCapItShowsNow(t *testing.T) {
	u := &trayUI{}
	u.setRowName(1, "Wi-Fi")
	u.setOtherMbps(1, 80)
	click := u.otherLimitClick(1)
	if click.name != "Wi-Fi" || click.mbitPerSec != 80 || click.custom {
		t.Fatalf("click = %+v, want Wi-Fi at 80", click)
	}
	u.setOtherMbps(1, 12.5) // the same row now shows a different cap
	click = u.otherLimitClick(1)
	if click.mbitPerSec != 12.5 {
		t.Fatalf("the click sets %v, the row shows 12.5", click.mbitPerSec)
	}
}

// The click handlers run in their own goroutines while the menu goroutine rewrites the cap the extra
// row shows, so that cap is read under the row lock.
func TestOtherLimitClickReadsTheCapSafely(t *testing.T) {
	u := &trayUI{}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := range 1000 {
			u.setOtherMbps(i%trayRows, float64(i))
		}
	}()
	go func() {
		defer wg.Done()
		for range 1000 {
			_ = u.otherLimitClick(0)
		}
	}()
	wg.Wait()
}

// A typed speed goes through ParseLimit, the same check `net-merge limit` uses, so the menu accepts
// and refuses exactly what the command does.
func TestApplyCustomLimitParsesLikeTheCommand(t *testing.T) {
	i18n.Set(i18n.LangEN)
	for _, c := range []struct {
		typed string
		want  float64
		ok    bool
	}{
		{"80", 80, true},
		{" 7.5 ", 7.5, true},
		{"0", 0, true},
		{"unlimited", 0, true},
		{"off", 0, true},
		{"", 0, false},
		{"fast", 0, false},
		{"0.01", 0, false}, // below the smallest cap ParseLimit accepts
	} {
		got, ok := parseCustomLimit(c.typed)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("parseCustomLimit(%q) = %v, %v; want %v, %v", c.typed, got, ok, c.want, c.ok)
		}
	}
}

// Cancelling the question, or typing a speed it refuses, must not report a cap to apply.
func TestApplyCustomLimitKeepsTheReason(t *testing.T) {
	i18n.Set(i18n.LangEN)
	_, ok := parseCustomLimit("lots")
	if ok {
		t.Fatal("a word was accepted as a speed")
	}
	if msg := customLimitError("lots"); !strings.Contains(msg, "Mbit/s") {
		t.Fatalf("the refusal %q does not say what to type", msg)
	}
}

// Every language names the row and the question, so a switch never shows a blank line. A missing
// translation falls back to English, which is still a sentence.
func TestCustomCapTextInEveryLanguage(t *testing.T) {
	defer i18n.Set(i18n.LangEN)
	for _, l := range i18n.All() {
		i18n.Set(l)
		d := i18n.S()
		if d.CustomCap == "" || d.CustomCapTip == "" || d.CustomCapPrompt == "" || d.CustomCapBad == "" {
			t.Errorf("%s has a blank custom-cap string", l)
		}
		if !strings.Contains(d.CustomCapPrompt, "%s") {
			t.Errorf("%s prompt %q does not name the adapter", l, d.CustomCapPrompt)
		}
		if !strings.Contains(customCapPrompt("Ethernet 3"), "Ethernet 3") {
			t.Errorf("%s prompt does not include the adapter name", l)
		}
	}
}
