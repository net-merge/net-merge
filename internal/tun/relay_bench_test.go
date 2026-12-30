package tun

import (
	"context"
	"io"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/xjasonlyu/tun2socks/v2/buffer"
	M "github.com/xjasonlyu/tun2socks/v2/metadata"
	"github.com/xjasonlyu/tun2socks/v2/tunnel/statistic"
	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/adapters/gonet"
	"gvisor.dev/gvisor/pkg/tcpip/link/loopback"
	"gvisor.dev/gvisor/pkg/tcpip/network/ipv4"
	"gvisor.dev/gvisor/pkg/tcpip/stack"
	"gvisor.dev/gvisor/pkg/tcpip/transport/tcp"

	"net-merge/internal/engine"
	"net-merge/internal/nics"
)

// A virtual app and its end of the TUN relay, entirely inside gVisor.
func relayPair(b *testing.B, ctx context.Context) (*tcpConn, net.Conn) {
	b.Helper()
	s := stack.New(stack.Options{
		NetworkProtocols:   []stack.NetworkProtocolFactory{ipv4.NewProtocol},
		TransportProtocols: []stack.TransportProtocolFactory{tcp.NewProtocol},
	})
	b.Cleanup(s.Destroy)
	link := loopback.New()
	link.SetMTU(DefaultMTU)
	if err := s.CreateNIC(1, link); err != nil {
		b.Fatal(err)
	}
	addr := tcpip.FullAddress{NIC: 1, Addr: tcpip.AddrFrom4([4]byte{127, 0, 0, 1}), Port: 8080}
	ip := tcpip.ProtocolAddress{Protocol: ipv4.ProtocolNumber, AddressWithPrefix: addr.Addr.WithPrefix()}
	if err := s.AddProtocolAddress(1, ip, stack.AddressProperties{}); err != nil {
		b.Fatal(err)
	}
	s.SetRouteTable([]tcpip.Route{{Destination: ip.AddressWithPrefix.Subnet(), NIC: 1}})
	ln, err := gonet.ListenTCP(s, addr, ipv4.ProtocolNumber)
	if err != nil {
		b.Fatal(err)
	}
	defer ln.Close()
	stop := context.AfterFunc(ctx, ln.Shutdown)
	defer stop()
	app, err := gonet.DialContextTCP(ctx, s, addr, ipv4.ProtocolNumber)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { app.Close() })
	c, err := ln.Accept()
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { c.Close() })
	return &tcpConn{TCPConn: c.(*gonet.TCPConn)}, app
}

// BenchmarkTUNDownload runs the TCP download leg from a real loopback socket
// through the pinned connection and tun2socks' copy path to the virtual app.
// It requires no driver, routes or internet access. Each iteration adds 256 KiB
// to one continuous transfer, e.g. -bench BenchmarkTUNDownload -benchtime=256x.
func BenchmarkTUNDownload(b *testing.B) {
	ctx, cancel := context.WithTimeout(b.Context(), 10*time.Second)
	defer cancel()
	dst, app := relayPair(b, ctx)
	ln, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		b.Fatal(err)
	}
	defer ln.Close()
	if err := ln.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		b.Fatal(err)
	}
	s := engine.NewScheduler([]nics.Nic{{Name: "loopback", IP: net.IPv4(127, 0, 0, 1), Weight: 1}})
	meta := &M.Metadata{Network: M.TCP, DstIP: netip.MustParseAddr("127.0.0.1"), DstPort: uint16(ln.Addr().(*net.TCPAddr).Port)}
	remote, err := (tunProxy{engine.NewBalancer(s)}).DialContext(ctx, meta)
	if err != nil {
		b.Fatal(err)
	}
	src := statistic.NewTCPTracker(remote, meta, statistic.DefaultManager)
	defer src.Close()
	producer, err := ln.AcceptTCP()
	if err != nil {
		b.Fatal(err)
	}
	defer producer.Close()
	deadline := time.Now().Add(time.Minute)
	for _, c := range []net.Conn{producer, src, dst, app} {
		if err := c.SetDeadline(deadline); err != nil {
			b.Fatal(err)
		}
	}

	chunk := make([]byte, 256<<10)
	want := int64(len(chunk)) * int64(b.N)
	buf := buffer.Get(buffer.RelayBufferSize)
	defer buffer.Put(buf)
	sent := make(chan error, 1)
	type result struct {
		n   int64
		err error
	}
	received := make(chan result, 1)
	b.SetBytes(int64(len(chunk)))
	b.ResetTimer()
	go func() {
		for range b.N {
			if _, err := producer.Write(chunk); err != nil {
				producer.Close()
				sent <- err
				return
			}
		}
		sent <- producer.CloseWrite()
	}()
	go func() {
		n, err := io.CopyBuffer(struct{ io.Writer }{io.Discard}, app, make([]byte, len(chunk)))
		received <- result{n, err}
	}()
	n, err := io.CopyBuffer(dst, src, buf)
	closeErr := dst.CloseWrite()
	r, sendErr := <-received, <-sent
	b.StopTimer()
	if err != nil || sendErr != nil || closeErr != nil || r.err != nil {
		b.Fatalf("send %v, copy %v, half-close %v, receive %v", sendErr, err, closeErr, r.err)
	}
	if counted := s.Snapshot()[0].BytesIn; n != want || r.n != want || counted != want {
		b.Fatalf("relayed %d, received %d, accounted %d, want %d", n, r.n, counted, want)
	}
}
