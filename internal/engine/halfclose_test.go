package engine

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"

	"net-merge/internal/nics"
)

// Some clients finish sending the request before they start reading the file.
// Hold the replies open while more downloads arrive, all before the first Tick.
func TestHalfClosedDownloadsStayActive(t *testing.T) {
	needLoopbackAliases(t)
	for _, mode := range []string{"pinned", "SOCKS5"} {
		t.Run(mode, func(t *testing.T) {
			ln, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			port := ln.Addr().(*net.TCPAddr).Port
			phone := nic("phone", "127.0.0.3", 1)
			phone.Phone = true
			links := []nics.Nic{nic("Wi-Fi", "127.0.0.2", 1), phone}
			var s *Scheduler
			var proxy string
			if mode == "SOCKS5" {
				s, proxy = startProxy(t, links)
			} else {
				s = NewScheduler(links)
			}
			b := NewBalancer(s)
			s.SetAuto(true)
			for _, sl := range s.slots {
				sl.peak[Fam4] = 50 * bytesPerMbit
			}

			seen := map[string]int{}
			deadline := time.Now().Add(10 * time.Second)
			ln.SetDeadline(deadline)
			for range 8 {
				var c net.Conn
				if proxy != "" {
					c = socksConnect(t, proxy, port).Conn
				} else {
					c, err = b.DialPinned(t.Context(), "127.0.0.1", port)
					if err != nil {
						t.Fatal(err)
					}
				}
				t.Cleanup(func() { c.Close() })
				c.SetDeadline(deadline)
				server, err := ln.AcceptTCP()
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { server.Close() })
				server.SetDeadline(deadline)
				seen[server.RemoteAddr().(*net.TCPAddr).IP.String()]++
				if _, err := io.WriteString(c, "get"); err != nil {
					t.Fatal(err)
				}
				if err := c.(interface{ CloseWrite() error }).CloseWrite(); err != nil {
					t.Fatal(err)
				}
				if request, err := io.ReadAll(server); err != nil || string(request) != "get" {
					t.Fatalf("request %q, error %v", request, err)
				}
				chunk := bytes.Repeat([]byte{0x5a}, 4096)
				if _, err := server.Write(chunk); err != nil {
					t.Fatal(err)
				}
				got := make([]byte, len(chunk))
				if _, err := io.ReadFull(c, got); err != nil || !bytes.Equal(got, chunk) {
					t.Fatalf("bad reply, error %v", err)
				}
			}
			if seen["127.0.0.2"] != 4 || seen["127.0.0.3"] != 4 {
				t.Fatalf("want a 4/4 split, got %v", seen)
			}
			for _, st := range s.Snapshot() {
				if st.Active != 4 || st.BytesIn != 4*4096 {
					t.Fatalf("%s: active %d, received %d", st.Name, st.Active, st.BytesIn)
				}
			}
			s.Tick(time.Second)
			s.Tick(flowIdleAfter)
			s.mu.Lock()
			defer s.mu.Unlock()
			for _, sl := range s.slots {
				if n := sl.busy(Fam4); n != 0 {
					t.Fatalf("%s still has %d busy flows after going idle", sl.Name, n)
				}
			}
		})
	}
}
