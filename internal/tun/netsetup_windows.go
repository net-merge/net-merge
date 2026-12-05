package tun

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"

	"net-merge/internal/logx"
)

// Windows' Network Setup Service configures every new network adapter. PC optimizer tools like to
// disable it, and then Windows never starts the adapter net-merge creates: Wintun gives up after
// 15 seconds with "problem code: 0x38" (#90). net-merge runs elevated, so before creating the
// adapter it puts the service back to its Windows default: manual, started when Windows needs it.
const netSetupSvc = "NetSetupSvc"

func ensureNetSetup() {
	repaired, err := enableService(netSetupSvc)
	if repaired {
		logx.Printf("note: Windows' Network Setup Service was disabled (a PC optimizer may have done that); " +
			"set it back to manual, its default: Windows needs it to create net-merge's adapter.\n")
	}
	if err != nil {
		logx.Printf("warning: Windows' Network Setup Service: %v\n", err)
	}
}

// enableService sets a disabled service to manual start and starts it. It reports whether the
// service was disabled; it changes nothing otherwise.
func enableService(name string) (repaired bool, err error) {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return false, err
	}
	defer windows.CloseServiceHandle(scm)
	n, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return false, err
	}
	// Query rights only, so the usual case (not disabled) needs nothing more.
	q, err := windows.OpenService(scm, n, windows.SERVICE_QUERY_CONFIG)
	if err != nil {
		return false, err
	}
	start, err := serviceStartType(q)
	windows.CloseServiceHandle(q)
	if err != nil || start != windows.SERVICE_DISABLED {
		return false, err
	}
	s, err := windows.OpenService(scm, n, windows.SERVICE_CHANGE_CONFIG|windows.SERVICE_START)
	if err != nil {
		return false, err
	}
	defer windows.CloseServiceHandle(s)
	// SERVICE_NO_CHANGE everywhere else: only the start type moves.
	if err := windows.ChangeServiceConfig(s, windows.SERVICE_NO_CHANGE, windows.SERVICE_DEMAND_START,
		windows.SERVICE_NO_CHANGE, nil, nil, nil, nil, nil, nil, nil); err != nil {
		return false, err
	}
	// Windows would start it on demand; starting it now saves the adapter that wait.
	if err := windows.StartService(s, 0, nil); err != nil && !errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
		return true, err
	}
	return true, nil
}

func serviceStartType(s windows.Handle) (uint32, error) {
	// uint64s, not bytes: Windows writes a struct of pointers here, which must be 8-byte aligned, and
	// a small []byte may be put on the stack with no alignment at all (that crashed in QueryServiceConfig).
	buf := make([]uint64, 128)
	for {
		var need uint32
		size := uint32(len(buf) * 8)
		cfg := (*windows.QUERY_SERVICE_CONFIG)(unsafe.Pointer(&buf[0]))
		err := windows.QueryServiceConfig(s, cfg, size, &need)
		if err == nil {
			return cfg.StartType, nil
		}
		if !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) || need <= size {
			return 0, err
		}
		buf = make([]uint64, (need+7)/8)
	}
}
