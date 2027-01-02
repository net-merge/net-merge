package tun

import (
	"fmt"
	"time"

	"github.com/xjasonlyu/tun2socks/v2/core/option"
	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/header"
	"gvisor.dev/gvisor/pkg/tcpip/stack"
)

func init() {
	// In the pinned gVisor, RACK can mark later segments sent in the same
	// clock tick as lost (tcp/rack.go, detectLoss). Bulk writes often share
	// a Windows tick. Keep ordinary SACK recovery on the virtual leg until
	// that tie-break is fixed. Host TCP is unaffected.
	stackOptions = append(stackOptions, option.WithTCPRecovery(0), func(s *stack.Stack) error {
		// Allow delayed ACKs on this local hop. Keep the RTT estimator,
		// exponential backoff and retry budget for repeated loss.
		minRTO := tcpip.TCPMinRTOOption(100 * time.Millisecond)
		if err := s.SetTransportProtocolOption(header.TCPProtocolNumber, &minRTO); err != nil {
			return fmt.Errorf("set virtual TCP minimum RTO: %s", err)
		}
		return nil
	})
	stackLink = func(link stack.LinkEndpoint) stack.LinkEndpoint { return handshakeLink{link} }
}

type handshakeLink struct{ stack.LinkEndpoint }

func (l handshakeLink) WritePackets(pkts stack.PacketBufferList) (int, tcpip.Error) {
	for _, p := range pkts.AsSlice() {
		// gVisor's SYN-ACK has no payload. Leave bulk data untouched.
		if p.TransportProtocolNumber != header.TCPProtocolNumber || p.Data().Size() != 0 {
			continue
		}
		h := header.TCP(p.TransportHeader().Slice())
		if len(h) >= header.TCPMinimumSize && h.Flags().Contains(header.TCPFlagSyn|header.TCPFlagAck) {
			// gVisor ignores a zero handshake RTT and keeps its hardcoded
			// one-second initial timeout until the first data ACK. Let the
			// monotonic clock advance before releasing the local SYN-ACK.
			time.Sleep(time.Microsecond)
			break
		}
	}
	return l.LinkEndpoint.WritePackets(pkts)
}
