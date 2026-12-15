package main

import (
	"testing"
	"time"

	"net-merge/internal/engine"
	"net-merge/internal/state"
)

func TestCheckApplyOfflineAndThroughRunningInstance(t *testing.T) {
	dir := t.TempDir()
	if err := checkApply(dir, state.CheckRequest{Mode: engine.CheckNetworkDNS}, false, time.Second); err != nil {
		t.Fatal(err)
	}
	sched := engine.NewScheduler(nil)
	stop, done := make(chan struct{}), make(chan struct{})
	defer func() { close(stop); <-done }()
	go func() { // what `run` does each poll
		defer close(done)
		tick := time.NewTicker(time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				if req, ok := state.TakeCheck(dir); ok {
					setCheck(dir, sched, req)
				}
			}
		}
	}()
	req := state.CheckRequest{Mode: engine.CheckCustomDNS, DNS: []string{"223.5.5.5", "119.29.29.29"}}
	if err := checkApply(dir, req, true, time.Second); err != nil {
		t.Fatal(err)
	}
	if c := sched.InternetCheck(); c.Mode != engine.CheckCustomDNS || len(c.DNS) != 2 {
		t.Fatalf("the running instance did not switch: %+v", c)
	}
	if err := checkApply(dir, state.CheckRequest{Mode: "custom", DNS: []string{"nope"}}, true, time.Second); err == nil {
		t.Fatal("sent a bad server")
	}
}
