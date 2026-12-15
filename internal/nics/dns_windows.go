package nics

import (
	"net/netip"
	"unsafe"

	"golang.org/x/sys/windows"
)

func dnsServers() (map[int][]netip.Addr, error) {
	const flags = windows.GAA_FLAG_SKIP_UNICAST | windows.GAA_FLAG_SKIP_ANYCAST | windows.GAA_FLAG_SKIP_MULTICAST
	size := uint32(32 << 10)
	for try := 0; ; try++ {
		buf := make([]byte, size)
		aa := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, flags, 0, aa, &size)
		if err == windows.ERROR_BUFFER_OVERFLOW && try < 3 {
			continue
		}
		if err != nil {
			return nil, err
		}
		m := map[int][]netip.Addr{}
		for a := aa; a != nil; a = a.Next {
			for d := a.FirstDnsServerAddress; d != nil; d = d.Next {
				if d.Address.Sockaddr == nil {
					continue
				}
				ip := d.Address.IP().String()
				addDNS(m, int(a.IfIndex), ip)
				if a.Ipv6IfIndex != a.IfIndex {
					addDNS(m, int(a.Ipv6IfIndex), ip)
				}
			}
		}
		return m, nil
	}
}
