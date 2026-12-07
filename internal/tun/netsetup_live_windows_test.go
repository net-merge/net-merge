//go:build netsetuplive && windows

// The live test turns Windows' Network Setup Service off for about 20 seconds and creates a
// throwaway Wintun adapter, so it only runs when asked, elevated, with wintun.dll next to the test
// binary:
//
//	go test -c -tags netsetuplive -o tmp\tun.test.exe ./internal/tun
//	copy wintun.dll tmp\
//	tmp\tun.test.exe -test.run TestNetSetupRepairLive -test.v   (in an admin shell)
package tun

import (
	"errors"
	"testing"
	"time"

	"golang.org/x/sys/windows"
	wun "golang.zx2c4.com/wireguard/tun"
)

func TestNetSetupRepairLive(t *testing.T) {
	if !windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("needs an elevated shell")
	}
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		t.Fatal(err)
	}
	// Cleanups, not defers: defers run before the cleanup that restores the service needs the handle.
	t.Cleanup(func() { windows.CloseServiceHandle(scm) })
	n, _ := windows.UTF16PtrFromString(netSetupSvc)
	s, err := windows.OpenService(scm, n, windows.SERVICE_QUERY_CONFIG|windows.SERVICE_CHANGE_CONFIG|
		windows.SERVICE_QUERY_STATUS|windows.SERVICE_START|windows.SERVICE_STOP)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { windows.CloseServiceHandle(s) })
	was, err := serviceStartType(s)
	if err != nil {
		t.Fatal(err)
	}
	var st windows.SERVICE_STATUS
	if err := windows.QueryServiceStatus(s, &st); err != nil {
		t.Fatal(err)
	}
	wasRunning := st.CurrentState == windows.SERVICE_RUNNING
	t.Cleanup(func() {
		setStartType(t, s, was)
		if wasRunning {
			windows.StartService(s, 0, nil)
		}
	})

	// Off, the way an optimizer leaves it.
	setStartType(t, s, windows.SERVICE_DISABLED)
	if err := windows.ControlService(s, windows.SERVICE_CONTROL_STOP, &st); err != nil &&
		!errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(10 * time.Second); st.CurrentState != windows.SERVICE_STOPPED; {
		if time.Now().After(deadline) {
			t.Fatalf("service still in state %d", st.CurrentState)
		}
		time.Sleep(100 * time.Millisecond)
		if err := windows.QueryServiceStatus(s, &st); err != nil {
			t.Fatal(err)
		}
	}

	// Unrepaired, Windows cannot set the adapter up (#90). This waits out Wintun's 15 seconds.
	if dev, err := createTestAdapter(); err == nil {
		dev.Close()
		t.Fatal("adapter created with the service disabled: the test no longer reproduces #90")
	} else {
		t.Logf("service disabled, as expected: %v", err)
	}

	ensureNetSetup()
	if got, err := serviceStartType(s); err != nil || got != windows.SERVICE_DEMAND_START {
		t.Fatalf("start type after repair = %d, %v; want %d (manual)", got, err, windows.SERVICE_DEMAND_START)
	}
	start := time.Now()
	dev, err := createTestAdapter()
	if err != nil {
		t.Fatalf("after the repair: %v", err)
	}
	dev.Close()
	t.Logf("after the repair the adapter was created in %v", time.Since(start).Round(time.Millisecond))
}

// createTestAdapter makes an adapter with its own name and a random GUID, so a running net-merge
// is not disturbed.
func createTestAdapter() (wun.Device, error) {
	return wun.CreateTUNWithRequestedGUID("net-merge-test", nil, 1500)
}

func setStartType(t *testing.T, s windows.Handle, start uint32) {
	t.Helper()
	if err := windows.ChangeServiceConfig(s, windows.SERVICE_NO_CHANGE, start, windows.SERVICE_NO_CHANGE,
		nil, nil, nil, nil, nil, nil, nil); err != nil {
		t.Fatalf("set start type %d: %v", start, err)
	}
}
