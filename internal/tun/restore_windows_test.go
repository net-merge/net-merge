package tun

import "testing"

// The weak-host restore file sits in Temp, so only the lines net-merge itself writes may reach netsh.
func TestOnlyRestoreLinesNetMergeWritesAreUsed(t *testing.T) {
	for _, ok := range []string{"ipv4 14 weakhostsend=enabled forwarding=disabled", "ipv6 7 weakhostsend=disabled forwarding=enabled"} {
		if !restoreLine.MatchString(ok) {
			t.Fatalf("refused its own line %q", ok)
		}
	}
	for _, bad := range []string{
		"ipv4 14 weakhostsend=enabled forwarding=disabled store=persistent",
		"ipv4 14 mtu=1 forwarding=disabled",
		"ipv4 x weakhostsend=enabled forwarding=disabled",
		"interface 14 weakhostsend=enabled forwarding=disabled",
		"ipv4 14 weakhostsend=enabled forwarding=disabled & calc",
	} {
		if restoreLine.MatchString(bad) {
			t.Fatalf("accepted %q", bad)
		}
	}
}
