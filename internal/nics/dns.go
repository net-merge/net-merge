package nics

import (
	"bufio"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"
)

// dnsCache keeps what the OS said about every adapter's DNS servers for a while: probes ask often,
// and on macOS and Linux each answer costs running a command.
var dnsCache struct {
	sync.Mutex
	at time.Time
	m  map[int][]netip.Addr
}

// DNSServers are the DNS servers the OS uses for the adapter with this index: the ones its router,
// ISP or phone handed out, or the ones set by hand. Link-local IPv6 servers are left out (they need a
// zone to be dialed), and so are servers on this computer. Nil if the OS does not say.
func DNSServers(index int) []netip.Addr {
	dnsCache.Lock()
	defer dnsCache.Unlock()
	if dnsCache.m == nil || time.Since(dnsCache.at) > 30*time.Second {
		dnsCache.m, _ = dnsServers() // a failure counts as "the OS does not say" until the next read
		if dnsCache.m == nil {
			dnsCache.m = map[int][]netip.Addr{}
		}
		dnsCache.at = time.Now()
	}
	return dnsCache.m[index]
}

// addDNS adds a server read from the OS if it can be dialed and is not there yet.
func addDNS(m map[int][]netip.Addr, index int, s string) {
	a, err := netip.ParseAddr(strings.TrimSpace(s))
	if err != nil {
		return
	}
	a = a.Unmap()
	// A loopback server (dnscrypt-proxy, AdGuard Home) cannot be reached through the adapter, so asking
	// it says nothing about the adapter.
	// fec0:0:0:ffff::1-3 are Windows' placeholders for "no IPv6 DNS server".
	if a.IsUnspecified() || a.IsLoopback() || a.IsLinkLocalUnicast() || a.Zone() != "" || netip.MustParsePrefix("fec0::/10").Contains(a) {
		return
	}
	for _, b := range m[index] {
		if b == a {
			return
		}
	}
	m[index] = append(m[index], a)
}

// parseScutilDNS reads `scutil --dns` (macOS): every resolver that names an interface, as
//
//	nameserver[0] : 192.168.1.1
//	if_index : 6 (en0)
func parseScutilDNS(out string) map[int][]netip.Addr {
	m := map[int][]netip.Addr{}
	var servers []string
	index := -1
	flush := func() {
		for _, s := range servers {
			if index > 0 {
				addDNS(m, index, s)
			}
		}
		servers, index = nil, -1
	}
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		key, val, ok := strings.Cut(line, " : ")
		switch {
		case strings.HasPrefix(line, "resolver #"):
			flush()
		case ok && strings.HasPrefix(key, "nameserver["):
			servers = append(servers, val)
		case ok && strings.TrimSpace(key) == "if_index":
			n, _, _ := strings.Cut(val, " ")
			index, _ = strconv.Atoi(n)
		}
	}
	flush()
	return m
}

// parseResolvectlDNS reads `resolvectl dns` (Linux with systemd-resolved), one line per link:
//
//	Link 3 (wlp2s0): 192.168.1.1 1.1.1.1#cloudflare-dns.com fe80::1%3
func parseResolvectlDNS(out string) map[int][]netip.Addr {
	m := map[int][]netip.Addr{}
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		rest, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "Link ")
		if !ok {
			continue
		}
		n, rest, _ := strings.Cut(rest, " ")
		index, err := strconv.Atoi(n)
		if err != nil {
			continue
		}
		_, list, ok := strings.Cut(rest, "):")
		if !ok {
			continue
		}
		for _, s := range strings.Fields(list) {
			s, _, _ = strings.Cut(s, "#") // DNS-over-TLS server name
			addDNS(m, index, s)
		}
	}
	return m
}
