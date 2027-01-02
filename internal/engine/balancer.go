package engine

import (
	"context"
	"errors"
	"io"
	"net"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"net-merge/internal/nics"
)

// Balancer dials outbound flows through the Scheduler. Front-ends (SOCKS5 now, TUN later)
// only call DialTCP and Relay, so the balancing logic lives in one place.
type Balancer struct {
	S              *Scheduler
	ConnectTimeout time.Duration
	FailCooldown   time.Duration
	v6mode         atomic.Int32
}

// V6Mode decides what happens to IPv6 flows entering the TUN.
type V6Mode int32

const (
	// V6Auto balances IPv6 only when every adapter has it. When adapters differ, IPv6 flows are
	// refused so apps fall back to IPv4, which spreads over all adapters. (Apps that prefer IPv6
	// would otherwise funnel onto the few adapters that have it.)
	V6Auto V6Mode = iota
	// V6On always allows IPv6, balanced across the adapters that have it.
	V6On
	// V6Off refuses IPv6 entirely.
	V6Off
)

func ParseV6Mode(s string) (V6Mode, bool) {
	switch s {
	case "auto":
		return V6Auto, true
	case "on":
		return V6On, true
	case "off":
		return V6Off, true
	}
	return V6Auto, false
}

func (b *Balancer) SetV6Mode(m V6Mode) { b.v6mode.Store(int32(m)) }
func (b *Balancer) V6Mode() V6Mode     { return V6Mode(b.v6mode.Load()) }

// V6Allowed is consulted for every new IPv6 flow.
func (b *Balancer) V6Allowed() bool {
	switch b.V6Mode() {
	case V6Off:
		return false
	case V6On:
		return b.S.V6Usable()
	}
	return b.S.V6CoversAll()
}

// V6State describes the current IPv6 behaviour for `status` and the tray.
func (b *Balancer) V6State() string {
	switch b.V6Mode() {
	case V6Off:
		return "off (refused, apps use IPv4)"
	case V6On:
		return "on (balanced over the adapters that have IPv6)"
	}
	if b.S.V6CoversAll() {
		return "auto: balanced (every adapter has IPv6)"
	}
	return "auto: refused, apps fall back to IPv4 so every adapter is used (not every adapter has IPv6)"
}

func NewBalancer(s *Scheduler) *Balancer {
	return &Balancer{S: s, ConnectTimeout: 8 * time.Second, FailCooldown: 15 * time.Second}
}

// Windows socket error codes; the portable syscall.E* constants don't match them on Windows.
const (
	wsaeAddrNotAvail syscall.Errno = 10049
	wsaeNetDown      syscall.Errno = 10050
	wsaeNetUnreach   syscall.Errno = 10051
	wsaeTimedOut     syscall.Errno = 10060
	wsaeConnRefused  syscall.Errno = 10061
	wsaeHostUnreach  syscall.Errno = 10065
)

// SOCKS5 reply codes (also used as the generic failure reason).
const (
	repOK              = 0x00
	repFailure         = 0x01
	repNetUnreachable  = 0x03
	repHostUnreachable = 0x04
	repRefused         = 0x05
	repCmdUnsupported  = 0x07
	repAtypUnsupported = 0x08
)

type dialClass struct {
	rep      byte
	retry    bool // worth trying another NIC
	linkDown bool // this NIC itself is broken: sideline it
}

func classify(err error) dialClass {
	is := func(wsa, std syscall.Errno) bool { return errors.Is(err, wsa) || errors.Is(err, std) }
	var dns *net.DNSError
	var ne net.Error
	switch {
	case errors.As(err, &dns):
		return dialClass{rep: repHostUnreachable}
	case is(wsaeAddrNotAvail, syscall.EADDRNOTAVAIL), is(wsaeNetDown, syscall.ENETDOWN):
		return dialClass{rep: repNetUnreachable, retry: true, linkDown: true}
	case is(wsaeNetUnreach, syscall.ENETUNREACH):
		return dialClass{rep: repNetUnreachable, retry: true, linkDown: true}
	case is(wsaeHostUnreach, syscall.EHOSTUNREACH), is(wsaeTimedOut, syscall.ETIMEDOUT):
		return dialClass{rep: repHostUnreachable, retry: true}
	case is(wsaeConnRefused, syscall.ECONNREFUSED):
		return dialClass{rep: repRefused}
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &ne) && ne.Timeout():
		return dialClass{rep: repHostUnreachable, retry: true}
	}
	return dialClass{rep: repFailure}
}

// DialTCP connects to host:port over one NIC, failing over to the others on link-level errors.
// On success the caller owns the returned slot and must Relay or Release it.
func (b *Balancer) DialTCP(ctx context.Context, host string, port int) (net.Conn, *Slot, Family, error) {
	return b.dialTCP(ctx, host, port, (*net.Dialer).DialContext)
}

type tcpDialFunc func(*net.Dialer, context.Context, string, string) (net.Conn, error)

func (b *Balancer) dialTCP(ctx context.Context, host string, port int, dial tcpDialFunc) (net.Conn, *Slot, Family, error) {
	// The destination's family decides which NIC address is used; a host name stays IPv4.
	f, network := Fam4, "tcp4"
	if ip := net.ParseIP(host); ip != nil && ip.To4() == nil {
		f, network = Fam6, "tcp6"
	}
	address := net.JoinHostPort(host, strconv.Itoa(port))
	tried := map[string]struct{}{}
	var silent *Slot
	var silentAddr *slotAddr
	rep := byte(repFailure)
	var lastErr error = errors.New("no usable network adapter")
	if f == Fam6 {
		rep, lastErr = repNetUnreachable, errors.New("no usable IPv6 adapter")
	}
	for {
		sl, path := b.S.acquire(f, tried, 0)
		if sl == nil {
			return nil, nil, f, &dialError{rep: rep, err: lastErr}
		}
		tried[sl.key] = struct{}{}
		d := net.Dialer{
			LocalAddr: &net.TCPAddr{IP: path.addr.ip(f)},       // binding the source IP pins the flow to this NIC
			Control:   nics.ForceEgress(path.index, f == Fam6), // and this forces egress even if the TUN's routes match
			Timeout:   b.ConnectTimeout,
			KeepAlive: b.S.keepAlive(sl),
		}
		// The TUN gives all attempts together five seconds. A silent link could
		// exhaust that before the next adapter got a turn. Share the remaining
		// time, keeping the dialer's own Timeout as an upper bound.
		if deadline, ok := ctx.Deadline(); ok && path.candidates > 1 {
			now := time.Now()
			d.Deadline = now.Add(deadline.Sub(now) / time.Duration(path.candidates))
		}
		conn, err := dial(&d, ctx, network, address)
		if err == nil {
			if silent != nil {
				b.preferBackup(silent, silentAddr, f)
			}
			return conn, sl, f, nil
		}
		b.S.ReleaseFor(sl, f)
		c := classify(err)
		var dns *net.DNSError
		if !d.Deadline.IsZero() && errors.As(err, &dns) && dns.Timeout() {
			// A SOCKS hostname lookup shares this attempt's deadline. The
			// resolver timing out is not evidence against the selected link.
			c.retry = true
		} else if c.retry && ctx.Err() == nil {
			b.dialFailed(sl, f, path, c.linkDown)
			if !c.linkDown {
				silent, silentAddr = sl, path.addr
			}
		}
		rep, lastErr = c.rep, err
		if !c.retry || ctx.Err() != nil {
			return nil, nil, f, &dialError{rep: rep, err: err}
		}
	}
}

// A timeout alone could be the server. If the same dial succeeds over
// another adapter, spare the next few connections a repeat of that wait.
// Keep the silent path as a fallback and never extend a hard failure's cooldown.
func (b *Balancer) preferBackup(sl *Slot, addr *slotAddr, f Family) {
	b.S.mu.Lock()
	defer b.S.mu.Unlock()
	failed := sl.timedOut[f]
	if !sl.present || sl.addr.Load() != addr || failed.IsZero() || sl.heard[f].After(failed) || sl.carrying(f) {
		return
	}
	until := failed.Add(min(probeEveryDown, b.FailCooldown))
	if until.After(sl.downUntil[f]) {
		sl.downUntil[f] = until
	}
}

// A dial may finish after the adapter was unplugged and its slot reused.
// Don't sideline the replacement or bring its next probe forward.
func (b *Balancer) dialFailed(sl *Slot, f Family, path dialPath, linkDown bool) {
	b.S.mu.Lock()
	defer b.S.mu.Unlock()
	if !sl.present || sl.addr.Load() != path.addr {
		return
	}
	if linkDown {
		b.S.failLocked(sl, f, b.FailCooldown)
	} else {
		b.S.suspectLocked(sl, f)
	}
}

type dialError struct {
	rep byte
	err error
}

func (e *dialError) Error() string { return e.err.Error() }
func (e *dialError) Unwrap() error { return e.err }

var bufPool = sync.Pool{New: func() any { b := make([]byte, 128<<10); return &b }}

// Relay copies both directions until both sides finish, counting bytes on the slot, then
// closes both conns and releases the slot. Half-close is honoured so request/response
// protocols that shut down their write side still receive the reply.
func Relay(client, upstream net.Conn, sl *Slot, f Family, s *Scheduler) {
	activity := s.track(sl, f)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		pump(upstream, client, &sl.bytesOut[f], sl, false, activity)
	}()
	pump(client, upstream, &sl.bytesIn[f], sl, true, activity)
	// As in slotConn, count the download even if the client already
	// finished sending. A client lingering after the reply costs no slot.
	s.untrack(sl, f, activity)
	s.ReleaseFor(sl, f)
	wg.Wait()
	client.Close()
	upstream.Close()
}

func pump(dst, src net.Conn, counter *atomic.Int64, sl *Slot, down bool, activity *flowActivity) {
	var window localWindow
	defer window.release()
	bp := bufPool.Get().(*[]byte)
	defer bufPool.Put(bp)
	buf := *bp
	for {
		n, err := src.Read(buf)
		if n > 0 {
			window.observe(src, sl, n, true)
			activity.bytes.Add(int64(n))
			counter.Add(int64(n))
			if _, werr := sl.writePaced(dst, buf[:n], down); werr != nil {
				dst.Close()
				src.Close()
				return
			}
		}
		if err != nil {
			if err == io.EOF {
				if cw, ok := dst.(interface{ CloseWrite() error }); ok {
					cw.CloseWrite()
				} else {
					dst.Close()
				}
			} else {
				dst.Close()
				src.Close()
			}
			return
		}
	}
}
