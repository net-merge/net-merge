package engine

import (
	"net"
	"net/netip"
	"sync/atomic"
	"testing"

	"net-merge/internal/nics"
)

// A DNS server on a network that blocks the usual addresses still answers. The check counts a reply
// for its random name, found or not, and not a refusal or a reply to another query.
func TestDNSCheck(t *testing.T) {
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	var rcode atomic.Uint32
	go func() {
		buf := make([]byte, 512)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			r := append([]byte{}, buf[:n]...)
			r[2] |= 0x80 // a reply
			r[3] = r[3]&0xf0 | byte(rcode.Load())
			pc.WriteTo(r, from)
		}
	}()
	srv := netip.MustParseAddrPort(pc.LocalAddr().String())
	s := NewScheduler([]nics.Nic{nic("A", "127.0.0.1", 1)})
	c := InternetCheck{Mode: CheckCustomDNS, DNS: []netip.AddrPort{srv}}
	for _, tc := range []struct {
		rcode byte
		up    bool
	}{{0, true}, {3, true}, {2, false}, {5, false}} { // NOERROR, NXDOMAIN, SERVFAIL, REFUSED
		rcode.Store(uint32(tc.rcode))
		if got := probe(s.slots[0], Fam4, c); got != tc.up {
			t.Errorf("rcode %d: up=%v, want %v", tc.rcode, got, tc.up)
		}
	}
}

func TestDNSAnsweredIgnoresOtherReplies(t *testing.T) {
	id := [2]byte{1, 2}
	q := dnsQuery(id, "abc.check.net-merge.org")
	if _, ours := dnsAnswered(q, id); ours {
		t.Fatal("the query itself is not a reply")
	}
	r := append([]byte{}, q...)
	r[2] |= 0x80
	if _, ours := dnsAnswered(r, [2]byte{9, 9}); ours {
		t.Fatal("a reply to another id is not ours")
	}
	if ok, ours := dnsAnswered(r, id); !ok || !ours {
		t.Fatal("a NOERROR reply to our id counts")
	}
	if want := "\x03abc\x05check\x09net-merge\x03org\x00"; string(q[12:len(q)-4]) != want {
		t.Fatalf("name encoded as %q", q[12:len(q)-4])
	}
}

func TestParseInternetCheck(t *testing.T) {
	c, err := ParseInternetCheck(CheckCustomDNS, []string{"223.5.5.5", "[2400:3200::1]:5353"})
	if err != nil || c.DNS[0].String() != "223.5.5.5:53" || c.DNS[1].String() != "[2400:3200::1]:5353" {
		t.Fatalf("got %+v, %v", c, err)
	}
	if c, err := ParseInternetCheck("cloudflare-google", nil); err != nil || c.Mode != CheckDefault {
		t.Fatalf("cloudflare-google is the default: %+v, %v", c, err)
	}
	for _, bad := range [][]string{nil, {"example.com"}, {"0.0.0.0"}, {"224.0.0.1"}, {"fe80::1%en0"}, {"1.1.1.1", "2.2.2.2", "3.3.3.3", "4.4.4.4", "5.5.5.5"}} {
		if _, err := ParseInternetCheck(CheckCustomDNS, bad); err == nil {
			t.Errorf("accepted custom DNS %q", bad)
		}
	}
	if _, err := ParseInternetCheck("google", nil); err == nil {
		t.Error("accepted an unknown mode")
	}
}
