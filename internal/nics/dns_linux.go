package nics

import (
	"net/netip"
	"os/exec"
)

// ponytail: systemd-resolved only (Ubuntu, Fedora, Debian desktops). Without it the check falls back to
// the fixed addresses; read NetworkManager (nmcli) if someone needs it there.
func dnsServers() (map[int][]netip.Addr, error) {
	out, err := exec.Command("resolvectl", "dns").Output()
	if err != nil {
		return nil, err
	}
	return parseResolvectlDNS(string(out)), nil
}
