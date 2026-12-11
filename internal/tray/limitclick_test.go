package tray

import (
	"sync"
	"testing"
)

// A cap is chosen in an adapter row's submenu. Rows are filled from the adapters that are present, in
// order, and rewritten on every refresh, so an adapter unplugged while the menu is open puts another
// one in the same row: the click must carry the adapter the row showed when it was clicked.
func TestLimitClickCarriesTheAdapterThatWasClicked(t *testing.T) {
	u := &trayUI{}
	u.setRowName(0, "Ethernet 3")   // the row the user looks at and clicks
	click := u.limitClickFor(0, 10) // what the click handler sends
	u.setRowName(0, "Wi-Fi")        // an adapter was unplugged; the row shows another one now
	if click.name != "Ethernet 3" {
		t.Fatalf("the click carries %q, it was made on Ethernet 3", click.name)
	}
	if click.mbitPerSec != 10 {
		t.Fatalf("the click carries %v Mbit/s, want 10", click.mbitPerSec)
	}
}

// The click handlers run in their own goroutines while the menu goroutine rewrites the rows, so the
// name a click carries is read under the row lock.
func TestLimitClickReadsRowNamesSafely(t *testing.T) {
	u := &trayUI{}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := range 1000 {
			u.setRowName(i%trayRows, "Ethernet 3")
		}
	}()
	go func() {
		defer wg.Done()
		for range 1000 {
			_ = u.limitClickFor(0, 10)
		}
	}()
	wg.Wait()
}
