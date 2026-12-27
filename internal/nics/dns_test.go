package nics

import (
	"fmt"
	"testing"
)

func TestParseScutilDNS(t *testing.T) {
	out := `DNS configuration

resolver #1
  nameserver[0] : 192.168.1.1
  nameserver[1] : fe80::1%en0
  if_index : 11 (en0)
  flags    : Request A records
  reach    : 0x00020002 (Reachable,Directly Reachable Address)

resolver #2
  domain   : local
  options  : mdns

DNS configuration (for scoped queries)

resolver #1
  nameserver[0] : 192.168.1.1
  nameserver[1] : 2001:db8::53
  if_index : 11 (en0)

resolver #2
  nameserver[0] : 172.20.10.1
  if_index : 14 (en5)

resolver #3
  nameserver[0] : 127.0.0.1
  nameserver[1] : ::1
  if_index : 15 (en6)
`
	if got := fmt.Sprint(parseScutilDNS(out)); got != "map[11:[192.168.1.1 2001:db8::53] 14:[172.20.10.1]]" {
		t.Fatal(got)
	}
}

func TestParseResolvectlDNS(t *testing.T) {
	out := `Global: 9.9.9.9
Link 2 (enp3s0): 192.168.1.1 1.1.1.1#cloudflare-dns.com fe80::1%2
Link 3 (wlp2s0):
Link 5 (usb0): 192.168.42.129 fec0:0:0:ffff::1
Link 6 (eth1): 127.0.0.1 ::1
Link 7 (eth2): 127.0.0.53 9.9.9.9
`
	if got := fmt.Sprint(parseResolvectlDNS(out)); got != "map[2:[192.168.1.1 1.1.1.1] 5:[192.168.42.129] 7:[9.9.9.9]]" {
		t.Fatal(got)
	}
}
