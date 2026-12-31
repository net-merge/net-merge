package tun

import (
	"context"
	"io"
	"math/rand"
	"net"
	"net/netip"
	"sync"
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

// A random TCP dispatcher seed can put the two endpoints on the same
// gVisor worker in one run and different workers in the next. Fix the seed
// and ports for the virtual endpoints only. Stack requires a safe source.
type benchSource struct {
	mu  sync.Mutex
	src rand.Source
}

func (r *benchSource) Seed(seed int64) {
	r.mu.Lock()
	r.src.Seed(seed)
	r.mu.Unlock()
}
func (r *benchSource) Int63() int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.src.Int63()
}

// All paths share the same virtual network interface and TCP workers, as
// they would when a single TUN adapter serves more than one connection.
func relayStack(b testing.TB, link stack.LinkEndpoint) (*stack.Stack, tcpip.FullAddress) {
	b.Helper()
	s := stack.New(stack.Options{
		RandSource:         &benchSource{src: rand.NewSource(1)},
		NetworkProtocols:   []stack.NetworkProtocolFactory{ipv4.NewProtocol},
		TransportProtocols: []stack.TransportProtocolFactory{tcp.NewProtocol},
	})
	b.Cleanup(s.Destroy)
	for _, apply := range stackOptions {
		if err := apply(s); err != nil {
			b.Fatal(err)
		}
	}
	if err := s.CreateNIC(1, stackLink(link)); err != nil {
		b.Fatal(err)
	}
	addr := tcpip.FullAddress{NIC: 1, Addr: tcpip.AddrFrom4([4]byte{127, 0, 0, 1}), Port: 8080}
	ip := tcpip.ProtocolAddress{Protocol: ipv4.ProtocolNumber, AddressWithPrefix: addr.Addr.WithPrefix()}
	if err := s.AddProtocolAddress(1, ip, stack.AddressProperties{}); err != nil {
		b.Fatal(err)
	}
	s.SetRouteTable([]tcpip.Route{{Destination: ip.AddressWithPrefix.Subnet(), NIC: 1}})
	return s, addr
}

func relayPair(b testing.TB, ctx context.Context, s *stack.Stack, addr tcpip.FullAddress) (*tcpConn, net.Conn) {
	ln, err := gonet.ListenTCP(s, addr, ipv4.ProtocolNumber)
	if err != nil {
		b.Fatal(err)
	}
	defer ln.Close()
	stop := context.AfterFunc(ctx, ln.Shutdown)
	defer stop()
	client := addr
	client.Port++
	app, err := gonet.DialTCPWithBind(ctx, s, client, addr, ipv4.ProtocolNumber)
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

// The download leg uses the pinned connection, the tun2socks tracker and
// its normal copy buffer. One operation delivers 256 KiB in total. Each
// path has its own virtual receiver on the same stack and shares one
// automatic scheduler. Segment counts include data and return ACKs.
func BenchmarkTUNDownload(b *testing.B) { benchTUNDownload(b, 1) }
func BenchmarkTUNHealthy(b *testing.B)  { benchTUNDownload(b, 2) }

func benchTUNDownload(b *testing.B, count int) {
	if b.N == 0 {
		b.Skip("no data to transfer")
	}
	const total = 256 << 10
	perPath := total / count
	ln, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		b.Fatal(err)
	}
	defer ln.Close()
	links := []nics.Nic{
		{Name: "a", IP: net.IPv4(127, 0, 0, 1), Weight: 1},
		{Name: "b", IP: net.IPv4(127, 0, 0, 2), Weight: 1},
	}
	s := engine.NewScheduler(links[:count])
	s.SetAuto(true)
	proxy := tunProxy{engine.NewBalancer(s)}
	link := loopback.New()
	link.SetMTU(DefaultMTU)
	stk, addr := relayStack(b, link)
	type path struct {
		producer                             *net.TCPConn
		src, app                             net.Conn
		dst                                  *tcpConn
		relayed, received                    int64
		sendErr, relayErr, closeErr, recvErr error
	}
	paths := make([]path, count)
	seen := make(map[string]bool)
	for i := range paths {
		ctx, cancel := context.WithTimeout(b.Context(), 30*time.Second)
		defer cancel()
		deadline, _ := ctx.Deadline()
		if err := ln.SetDeadline(deadline); err != nil {
			b.Fatal(err)
		}
		p := &paths[i]
		server := addr
		server.Port += uint16(2 * i) // relayPair binds the client on the next port
		p.dst, p.app = relayPair(b, ctx, stk, server)
		meta := &M.Metadata{Network: M.TCP, DstIP: netip.MustParseAddr("127.0.0.1"), DstPort: uint16(ln.Addr().(*net.TCPAddr).Port)}
		remote, err := proxy.DialContext(ctx, meta)
		if err != nil {
			b.Fatal(err)
		}
		p.src = statistic.NewTCPTracker(remote, meta, statistic.DefaultManager)
		defer p.src.Close()
		p.producer, err = ln.AcceptTCP()
		if err != nil {
			b.Fatal(err)
		}
		defer p.producer.Close()
		ip := p.producer.RemoteAddr().(*net.TCPAddr).IP.String()
		if seen[ip] || (ip != "127.0.0.1" && ip != "127.0.0.2") {
			b.Fatalf("unexpected or repeated source %s", ip)
		}
		seen[ip] = true
	}

	chunk := make([]byte, perPath)
	start := make(chan struct{})
	var ready, wg sync.WaitGroup
	deadline := time.Now().Add(time.Minute)
	for i := range paths {
		p := &paths[i]
		for _, c := range []net.Conn{p.producer, p.src, p.dst, p.app} {
			if err := c.SetDeadline(deadline); err != nil {
				b.Fatal(err)
			}
		}
	}
	ready.Add(3 * len(paths))
	for i := range paths {
		p := &paths[i]
		buf := buffer.Get(buffer.RelayBufferSize)
		defer buffer.Put(buf)
		sink := make([]byte, 256<<10)
		wg.Go(func() {
			ready.Done()
			<-start
			for range b.N {
				if _, err := p.producer.Write(chunk); err != nil {
					p.sendErr = err
					p.producer.Close()
					return
				}
			}
			p.sendErr = p.producer.CloseWrite()
		})
		wg.Go(func() {
			ready.Done()
			<-start
			p.relayed, p.relayErr = io.CopyBuffer(p.dst, p.src, buf)
			p.closeErr = p.dst.CloseWrite()
		})
		wg.Go(func() {
			ready.Done()
			<-start
			p.received, p.recvErr = io.CopyBuffer(struct{ io.Writer }{io.Discard}, p.app, sink)
		})
	}
	ready.Wait()
	counters := stk.Stats().TCP
	segments := counters.SegmentsSent.Value()
	retransmits := counters.Retransmits.Value()
	b.SetBytes(total)
	b.ResetTimer()
	close(start)
	wg.Wait()
	b.StopTimer()
	segments = counters.SegmentsSent.Value() - segments
	retransmits = counters.Retransmits.Value() - retransmits
	want := int64(b.N) * int64(perPath)
	for i, p := range paths {
		if p.sendErr != nil || p.relayErr != nil || p.closeErr != nil || p.recvErr != nil {
			b.Fatalf("path %d: send %v, relay %v, half-close %v, receive %v", i, p.sendErr, p.relayErr, p.closeErr, p.recvErr)
		}
		if p.relayed != want || p.received != want {
			b.Fatalf("path %d: relayed %d, received %d, want %d", i, p.relayed, p.received, want)
		}
	}
	mib := float64(b.N) * total / (1 << 20)
	b.ReportMetric(float64(segments)/mib, "segments/MiB")
	b.ReportMetric(float64(retransmits)/mib, "retransmits/MiB")
	stats := s.Snapshot()
	if len(stats) != len(paths) {
		b.Fatalf("got %d slots for %d paths", len(stats), len(paths))
	}
	for _, st := range stats {
		if !seen[st.IP] || st.BytesIn != want || st.LimitMbps != 0 {
			b.Fatalf("source %s: accounted %d, want %d, cap %g Mbit/s", st.IP, st.BytesIn, want, st.LimitMbps)
		}
	}
}
