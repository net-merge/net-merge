package engine

import (
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"net-merge/internal/logx"
)

// proxyRetry is how long connections go out directly after the phone's proxy could not be reached,
// so that each one doesn't wait for it again.
const proxyRetry = 15 * time.Second

// ProxyCovers reports whether connections from the adapter address local go through the phone's
// proxy: the proxy has to be in the adapter's subnet (a phone's tethering is a /24).
func (b *Balancer) ProxyCovers(local net.IP) bool {
	host, _, err := net.SplitHostPort(b.PhoneProxy)
	if err != nil {
		return false
	}
	p, l := net.ParseIP(host).To4(), local.To4()
	mask := net.CIDRMask(24, 32)
	return p != nil && l != nil && p.Mask(mask).Equal(l.Mask(mask))
}

// dialLink connects to target from one adapter, through the phone's proxy if it is the phone's.
// If the proxy cannot be reached or refuses, the connection goes out directly.
func (b *Balancer) dialLink(ctx context.Context, d *net.Dialer, network, target string, local net.IP) (net.Conn, error) {
	if !b.ProxyCovers(local) || time.Now().UnixNano() < b.proxyDownUntil.Load() {
		return d.DialContext(ctx, network, target)
	}
	quick := *d
	quick.Timeout = 2 * time.Second
	c, err := quick.DialContext(ctx, "tcp4", b.PhoneProxy)
	if err != nil {
		if ctx.Err() == nil {
			b.proxyDownUntil.Store(time.Now().Add(proxyRetry).UnixNano())
			logx.Printf("phone proxy %s not reachable, going direct: %v\n", b.PhoneProxy, err)
		}
		return d.DialContext(ctx, network, target)
	}
	c.SetDeadline(time.Now().Add(b.ConnectTimeout))
	stop := context.AfterFunc(ctx, func() { c.Close() }) // the caller gave up: don't wait for the reply
	err = connectThrough(c, target)
	if !stop() || err != nil {
		c.Close()
		return d.DialContext(ctx, network, target)
	}
	c.SetDeadline(time.Time{})
	return c, nil
}

// connectThrough sends an HTTP CONNECT. It reads the reply a byte at a time, so nothing the server
// sends after it is taken from the connection.
func connectThrough(c net.Conn, target string) error {
	if _, err := fmt.Fprintf(c, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", target, target); err != nil {
		return err
	}
	var reply []byte
	var one [1]byte
	for !strings.HasSuffix(string(reply), "\r\n\r\n") {
		if len(reply) > 4096 {
			return fmt.Errorf("phone proxy: reply too long")
		}
		if _, err := io.ReadFull(c, one[:]); err != nil {
			return fmt.Errorf("phone proxy: %w", err)
		}
		reply = append(reply, one[0])
	}
	status, _, _ := strings.Cut(string(reply), "\r\n")
	if f := strings.Fields(status); len(f) < 2 || f[1] != "200" {
		return fmt.Errorf("phone proxy: %s", status)
	}
	return nil
}
