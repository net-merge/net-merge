package tun

import (
	"errors"
	"testing"

	"golang.org/x/sys/windows"
)

// RpcSs always starts automatically, so enableService must only read it, which needs no admin.
// TestNetSetupRepairLive covers the repair itself.
func TestEnableServiceLeavesEnabledServiceAlone(t *testing.T) {
	repaired, err := enableService("RpcSs")
	if err != nil || repaired {
		t.Fatalf("enableService(RpcSs) = %v, %v; want false, nil", repaired, err)
	}
}

func TestEnableServiceMissing(t *testing.T) {
	repaired, err := enableService("net-merge-no-such-service")
	if repaired || !errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		t.Fatalf("enableService(missing) = %v, %v; want false, ERROR_SERVICE_DOES_NOT_EXIST", repaired, err)
	}
}
