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
	"gvisor.dev/gvisor/pkg/tcpip/stack"
	"gvisor.dev/gvisor/pkg/tcpip/transport/tcp"
)

// Lose one data segment on the virtual link, leaving the TCP handshake and
// pure ACKs alone. The sender must recover even if there's no further data.
type loseSegment struct {
	stack.LinkEndpoint
	dropped atomic.Bool
}

func (l *loseSegment) WritePackets(ps stack.PacketBufferList) (int, tcpip.Error) {
	for i, p := range ps.AsSlice() {
		if p.Data().Size() > 0 && l.dropped.CompareAndSwap(false, true) {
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
		name string
		size int
	}{
		{"bulk", 256 << 10},
		{"only segment", 512},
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
			dst.SetWriteDeadline(deadline)
			app.SetReadDeadline(deadline)
			want := make([]byte, tc.size)
			for i := range want {
				want[i] = byte(i*17 + i/251)
			}
			if _, err := dst.Write(want); err != nil {
				t.Fatal(err)
			}
			// Recover before sending a FIN, even with no later segment to elicit an ACK.
			got := make([]byte, len(want))
			if n, err := io.ReadFull(app, got); err != nil || !bytes.Equal(got, want) {
				t.Fatalf("received %d of %d bytes, error %v", n, len(want), err)
			}
			if err := dst.CloseWrite(); err != nil {
				t.Fatal(err)
			}
			if n, err := app.Read(got[:1]); n != 0 || err != io.EOF {
				t.Fatalf("after half-close: got %d bytes, error %v", n, err)
			}
			if !loss.dropped.Load() || s.Stats().TCP.Retransmits.Value() == 0 {
				t.Fatal("expected a lost data segment and a retransmission")
			}
		})
	}
}
