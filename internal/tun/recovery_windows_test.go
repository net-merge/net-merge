package tun

import (
	"bytes"
	"context"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/link/loopback"
	"gvisor.dev/gvisor/pkg/tcpip/network/ipv4"
	"gvisor.dev/gvisor/pkg/tcpip/stack"
	"gvisor.dev/gvisor/pkg/tcpip/transport/tcp"
)

// Lose one data segment on the virtual link, leaving the TCP handshake and
// pure ACKs alone. The sender must recover even if there's no further data.
type loseSegment struct {
	stack.LinkEndpoint
	armed atomic.Bool
}

func (l *loseSegment) WritePackets(ps stack.PacketBufferList) (int, tcpip.Error) {
	for i, p := range ps.AsSlice() {
		if p.Data().Size() > 0 && l.armed.CompareAndSwap(true, false) {
			continue
		}
		var one stack.PacketBufferList
		one.PushBack(p)
		if n, err := l.LinkEndpoint.WritePackets(one); err != nil || n != 1 {
			return i + n, err
		}
	}
	return ps.Len(), nil
}

func TestWindowsTunnelTCPRecovery(t *testing.T) {
	for _, tc := range []struct {
		name   string
		size   int
		prefix int
	}{
		{"bulk", 256 << 10, 0},
		{"only segment", 512, 0},
		{"final segment", 512, 128 << 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			link := loopback.New()
			link.SetMTU(DefaultMTU)
			loss := &loseSegment{LinkEndpoint: link}
			s, addr := relayStack(t, loss)
			var recovery tcpip.TCPRecovery
			var sack tcpip.TCPSACKEnabled
			if err := s.TransportProtocolOption(tcp.ProtocolNumber, &recovery); err != nil {
				t.Fatal(err)
			}
			if err := s.TransportProtocolOption(tcp.ProtocolNumber, &sack); err != nil {
				t.Fatal(err)
			}
			if recovery&tcpip.TCPRACKLossDetection != 0 || !sack {
				t.Fatalf("virtual TCP recovery = %d, SACK = %t", recovery, sack)
			}

			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			dst, app := relayPair(t, ctx, s, addr)
			deadline, _ := ctx.Deadline()
			if err := dst.SetDeadline(deadline); err != nil {
				t.Fatal(err)
			}
			if err := app.SetDeadline(deadline); err != nil {
				t.Fatal(err)
			}
			if tc.prefix != 0 {
				// The reverse byte acknowledges the prefix before we arm the drop.
				checkTransfer(t, dst, app, tc.prefix)
				checkTransfer(t, app, dst, 1)
			}
			// Inspect the sender's timer directly. Wall-clock timing assertions
			// would include unrelated scheduling pauses on busy CI workers.
			id := stack.TransportEndpointID{
				LocalAddress: addr.Addr, LocalPort: addr.Port,
				RemoteAddress: addr.Addr, RemotePort: addr.Port + 1,
			}
			ep, ok := s.FindTransportEndpoint(ipv4.ProtocolNumber, tcp.ProtocolNumber, id, addr.NIC).(tcpip.Endpoint)
			if !ok {
				t.Fatal("missing virtual TCP sender")
			}
			var info tcpip.TCPInfoOption
			if err := ep.GetSockOpt(&info); err != nil {
				t.Fatal(err)
			}
			if info.RTO != max(100*time.Millisecond, info.RTT+4*info.RTTVar) {
				t.Fatalf("unexpected retransmission timeout %v for RTT %v, deviation %v", info.RTO, info.RTT, info.RTTVar)
			}
			before := s.Stats().TCP.Retransmits.Value()
			loss.armed.Store(true)
			// Recover before sending a FIN, even with no later segment to elicit an ACK.
			checkTransfer(t, dst, app, tc.size)
			if err := dst.CloseWrite(); err != nil {
				t.Fatal(err)
			}
			if n, err := app.Read(make([]byte, 1)); n != 0 || err != io.EOF {
				t.Fatalf("after half-close: got %d bytes, error %v", n, err)
			}
			if loss.armed.Load() || s.Stats().TCP.Retransmits.Value() == before {
				t.Fatal("expected a lost data segment and a retransmission")
			}
		})
	}
}

func checkTransfer(t *testing.T, from io.Writer, to io.Reader, size int) {
	t.Helper()
	want := make([]byte, size)
	for i := range want {
		want[i] = byte(i*17 + i/251)
	}
	if n, err := from.Write(want); err != nil || n != size {
		t.Fatalf("sent %d of %d bytes, error %v", n, size, err)
	}
	got := make([]byte, size)
	if n, err := io.ReadFull(to, got); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("received %d of %d bytes, error %v", n, size, err)
	}
}
