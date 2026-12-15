package nics

import (
	"net/netip"
	"os/exec"
)

func dnsServers() (map[int][]netip.Addr, error) {
	out, err := exec.Command("/usr/sbin/scutil", "--dns").Output()
	if err != nil {
		return nil, err
	}
	return parseScutilDNS(string(out)), nil
}
