package engine

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"testing/synctest"
	"time"

	"net-merge/internal/nics"
)

// tun2socks gives the whole connection five seconds. Simulate a link that
// silently drops the SYN and a second one that can still reach the server.
func TestDialTCPReservesTimeForFailover(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewScheduler([]nics.Nic{nic("silent", "10.0.0.1", 1), nic("backup", "10.0.0.2", 1)})
		first, backup := s.slots[0], s.slots[1]
		s.SetState(first, Fam4, true) // prefer it over the not-yet-probed backup
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		client, server := net.Pipe()
		defer client.Close()
		defer server.Close()
		start := time.Now()
		dial := func(d *net.Dialer, ctx context.Context, _, _ string) (net.Conn, error) {
			if d.LocalAddr.(*net.TCPAddr).IP.Equal(first.ip(Fam4)) {
				if !d.Deadline.IsZero() {
					var stop context.CancelFunc
					ctx, stop = context.WithDeadline(ctx, d.Deadline)
					defer stop()
				}
				<-ctx.Done()
				return nil, ctx.Err()
			}
			if !d.Deadline.IsZero() || ctx.Err() != nil {
				t.Fatal("last adapter did not get all the remaining time")
			}
			return client, nil
		}
		c, sl, f, err := NewBalancer(s).dialTCP(ctx, "192.0.2.1", 443, dial)
		if err != nil || c != client || sl != backup || f != Fam4 {
			t.Fatalf("failover did not reach the backup: %v", err)
		}
		defer s.ReleaseFor(sl, f)
		if elapsed := time.Since(start); elapsed != 2500*time.Millisecond {
			t.Fatalf("backup started after %v, want 2.5s", elapsed)
		}
		if first.active.Load() != 0 || !first.suspect[Fam4] {
			t.Fatal("timed-out link should be released and due for a probe")
		}
		// A new request should not pay for the same timeout. The silent
		// adapter is still an option if the backup cannot be used.
		if next := s.Acquire(nil); next != backup {
			t.Fatal("next connection would repeat the timeout")
		}
		s.Release(backup)
		if next := s.Acquire(map[string]struct{}{backup.key: {}}); next != first {
			t.Fatal("no last-resort path")
		}
		s.Release(first)
		time.Sleep(probeEveryDown)
		if next := s.Acquire(nil); next != first {
			t.Fatal("short retry cooldown did not expire")
		}
		s.Release(first)
	})
}

func TestFailoverDoesNotPenalizeWorkingLink(t *testing.T) {
	for _, scenario := range []string{"both fail", "downloading", "probe passed", "reattached"} {
		t.Run(scenario, func(t *testing.T) {
			n := nic("first", "10.0.0.1", 1)
			m := nic("backup", "10.0.0.2", 1)
			s := NewScheduler([]nics.Nic{n, m})
			first := s.slots[0]
			s.SetState(first, Fam4, true)
			if scenario == "downloading" {
				first.rateIn[Fam4] = 1_000_000
			}
			client, server := net.Pipe()
			defer client.Close()
			defer server.Close()
			calls := 0
			dial := func(*net.Dialer, context.Context, string, string) (net.Conn, error) {
				calls++
				if calls == 1 || scenario == "both fail" {
					return nil, context.DeadlineExceeded
				}
				switch scenario {
				case "probe passed":
					s.SetState(first, Fam4, true)
				case "reattached":
					n.Index++
					s.Update([]nics.Nic{n, m})
					s.Suspect(first, Fam4)
				}
				return client, nil
			}
			_, sl, f, err := NewBalancer(s).dialTCP(t.Context(), "192.0.2.1", 443, dial)
			if err == nil {
				s.ReleaseFor(sl, f)
			}
			if calls != 2 || (err != nil) != (scenario == "both fail") || !first.downUntil[Fam4].IsZero() {
				t.Fatalf("attempts %d, result %v, cooldown %v", calls, err, first.downUntil[Fam4])
			}
		})
	}
}

func TestDialTCPKeepsTimeoutWithoutAnAlternativeOrDeadline(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("first", "10.0.0.1", 1), nic("second", "10.0.0.2", 1)})
	b := NewBalancer(s)
	b.ConnectTimeout = time.Second
	calls := 0
	dial := func(d *net.Dialer, _ context.Context, _, _ string) (net.Conn, error) {
		calls++
		if !d.Deadline.IsZero() || d.Timeout != b.ConnectTimeout {
			t.Fatalf("unexpected deadline %v or timeout %v", d.Deadline, d.Timeout)
		}
		return nil, wsaeConnRefused
	}
	// Two links but no caller deadline.
	b.dialTCP(context.Background(), "192.0.2.1", 443, dial)
	// A failed link should not shorten a working link's time to connect.
	s.SetState(s.slots[1], Fam4, false)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	b.dialTCP(ctx, "192.0.2.1", 443, dial)
	if calls != 2 {
		t.Fatalf("got %d attempts, want one per refused connection", calls)
	}
}

func TestDialTCPCancellationStopsFailover(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("first", "10.0.0.1", 1), nic("second", "10.0.0.2", 1)})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	calls := 0
	dial := func(*net.Dialer, context.Context, string, string) (net.Conn, error) {
		calls++
		cancel()
		return nil, context.DeadlineExceeded
	}
	_, _, _, err := NewBalancer(s).dialTCP(ctx, "192.0.2.1", 443, dial)
	if calls != 1 || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("calls=%d, err=%v", calls, err)
	}
	for _, sl := range s.slots {
		if sl.active.Load() != 0 || !sl.timedOut[Fam4].IsZero() {
			t.Fatalf("%s: caller cancellation leaked a slot or counted against the adapter", sl.Name)
		}
	}
}

func TestOldDialCannotSidelineReconnectedLink(t *testing.T) {
	for _, failure := range []error{wsaeAddrNotAvail, context.DeadlineExceeded} {
		n := nic("tether", "10.0.0.1", 1)
		n.Index = 3
		s := NewScheduler([]nics.Nic{n})
		sl := s.slots[0]
		dial := func(*net.Dialer, context.Context, string, string) (net.Conn, error) {
			n.Index = 7
			s.Update([]nics.Nic{n})
			return nil, failure
		}
		_, _, _, err := NewBalancer(s).dialTCP(t.Context(), "192.0.2.1", 443, dial)
		if !errors.Is(err, failure) || !sl.downUntil[Fam4].IsZero() || !sl.timedOut[Fam4].IsZero() {
			t.Fatalf("stale %v affected the replacement link: %v", failure, err)
		}
	}
}

func TestDialTCPDNSFailure(t *testing.T) {
	for _, timeout := range []bool{true, false} {
		s := NewScheduler([]nics.Nic{nic("a", "10.0.0.1", 1), nic("b", "10.0.0.2", 1)})
		calls := 0
		dial := func(*net.Dialer, context.Context, string, string) (net.Conn, error) {
			calls++
			return nil, &net.DNSError{IsTimeout: timeout}
		}
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		NewBalancer(s).dialTCP(ctx, "example.invalid", 443, dial)
		cancel()
		if timeout && calls != 2 || !timeout && calls != 1 {
			t.Fatalf("DNS timeout=%v: %d attempts", timeout, calls)
		}
		for _, sl := range s.slots {
			if !sl.timedOut[Fam4].IsZero() {
				t.Fatal("resolver failure counted against an adapter")
			}
		}
	}
}

func TestSocksFailureAfterHandshakeDeadline(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	server.SetDeadline(time.Now().Add(-time.Second))
	go socksRefuse(server, repHostUnreachable)
	client.SetReadDeadline(time.Now().Add(2 * time.Second))
	var reply [10]byte
	if _, err := io.ReadFull(client, reply[:]); err != nil || reply[1] != repHostUnreachable {
		t.Fatalf("missing SOCKS failure reply: %v, %v", reply, err)
	}
}
