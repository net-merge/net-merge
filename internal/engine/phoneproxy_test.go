package engine

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

// serve answers every connection with reply after reading one request.
func serve(t *testing.T, reply string) net.Listener {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				if _, err := http.ReadRequest(bufio.NewReader(c)); err == nil {
					io.WriteString(c, reply)
				}
			}()
		}
	}()
	return ln
}

func TestDialThroughPhoneProxy(t *testing.T) {
	proxy := serve(t, "HTTP/1.1 200 Connection established\r\n\r\nhello")
	b := &Balancer{ConnectTimeout: 5 * time.Second, PhoneProxy: proxy.Addr().String()}
	c, err := b.dialLink(context.Background(), &net.Dialer{}, "tcp4", "192.0.2.1:443", net.IPv4(127, 0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if body, _ := io.ReadAll(c); string(body) != "hello" {
		t.Fatalf("data %q", body)
	}
	if b.ProxyCovers(net.IPv4(192, 168, 1, 4)) {
		t.Fatal("another adapter must not use the proxy")
	}
}

func TestPhoneProxyFallsBackToDirect(t *testing.T) {
	target := serve(t, "")
	refusing := serve(t, "HTTP/1.1 502 Bad Gateway\r\n\r\n")
	gone, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	gone.Close()

	for name, proxy := range map[string]string{"refuses": refusing.Addr().String(), "unreachable": gone.Addr().String()} {
		b := &Balancer{ConnectTimeout: 5 * time.Second, PhoneProxy: proxy}
		c, err := b.dialLink(context.Background(), &net.Dialer{}, "tcp4", target.Addr().String(), net.IPv4(127, 0, 0, 1))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if c.RemoteAddr().String() != target.Addr().String() {
			t.Fatalf("%s: connected to %s", name, c.RemoteAddr())
		}
		c.Close()
	}
}
