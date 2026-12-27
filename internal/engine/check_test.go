package engine

import (
	"net"
	"net/netip"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"net-merge/internal/nics"
)

func TestProbeFinishingAfterCheckChange(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("A", "10.0.0.1", 1)})
	sl := s.slots[0]
	s.SetState(sl, Fam4, true)
	jobs := s.probeDue()
	if len(jobs) != 1 {
		t.Fatalf("got %d probes, want one", len(jobs))
	}
	j := jobs[0]

	s.SetInternetCheck(InternetCheck{Mode: CheckNetworkDNS})
	s.SetState(j.sl, j.f, false) // the old TCP check times out
	j.sl.probing[j.f].Store(false)
	if sl.state[Fam4] != stateUp {
		t.Fatal("the previous check marked the adapter down")
	}
	if len(s.probeDue()) != 1 {
		t.Fatal("the new check was not due immediately")
	}
	s.SetState(sl, Fam4, false)
	if sl.state[Fam4] != stateDown {
		t.Fatal("the new check's result was ignored")
	}
}

func TestProbeFinishingAfterAddressChange(t *testing.T) {
	a := nic("A", "10.0.0.1", 1)
	a.IP6 = net.ParseIP("2001:db8::1")
	s := NewScheduler([]nics.Nic{a})
	sl := s.slots[0]
	jobs := s.probeDue()
	a.IP = net.ParseIP("10.0.0.2")
	s.Update([]nics.Nic{a})
	s.Fail(sl, Fam4, time.Minute)
	for _, j := range jobs {
		s.SetState(j.sl, j.f, true)
		j.sl.probing[j.f].Store(false)
	}
	if sl.state[Fam4] != stateUnknown || sl.downUntil[Fam4].IsZero() {
		t.Fatal("the old address's success cleared the new address's cooldown or marked it up")
	}
	if sl.state[Fam6] != stateUp {
		t.Fatal("discarded the unchanged family's probe")
	}
}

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

// Someone who picked Microsoft + Apple, or typed DNS servers of one family, did it to avoid the public
// resolvers, so neither family may be checked against them (#146).
func TestChecksThatAvoidPublicDNSNeverUseIt(t *testing.T) {
	for _, mode := range []string{CheckMicrosoftApple, CheckCustomDNS} {
		for _, f := range []Family{Fam4, Fam6} {
			got := targetsFor(mode, f)
			if len(got) == 0 {
				t.Errorf("%s: no targets for family %d", mode, f)
			}
			for _, a := range got {
				if slices.Contains(probeTargets[f], a) {
					t.Errorf("%s checks %s", mode, a)
				}
			}
		}
	}
	if !slices.Equal(targetsFor(CheckDefault, Fam6), probeTargets[Fam6]) {
		t.Error("the default check changed")
	}
}
