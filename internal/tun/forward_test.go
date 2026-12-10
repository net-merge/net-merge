package tun

import (
	"io"
	"net"
	"testing"
	"time"
)

// halfClosed connects to a server that reads the request until the app half-closes, then runs
// answer on the connection. It returns the app's side, already half-closed, wrapped as On wraps it.
func halfClosed(t *testing.T, answer func(net.Conn)) net.Conn {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		if _, err := io.Copy(io.Discard, c); err != nil { // the request, until the app half-closes
			c.Close()
			return
		}
		answer(c)
	}()
	raw, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	c := &keepReading{Conn: raw}
	t.Cleanup(func() { c.Close() })
	c.CloseWrite()
	return c
}

// readAll is io.ReadAll that gives up after 3 s, so a relay that never ends fails the test.
func readAll(t *testing.T, c net.Conn) ([]byte, error) {
	t.Helper()
	type result struct {
		b   []byte
		err error
	}
	done := make(chan result, 1)
	go func() { b, err := io.ReadAll(c); done <- result{b, err} }()
	select {
	case r := <-done:
		return r.b, r.err
	case <-time.After(3 * time.Second):
		t.Fatal("the read never ended")
		return nil, nil
	}
}

// An app sends its request, half-closes, and keeps reading the answer. The half-close deadline
// tun2socks then sets must not cut a download that takes longer than it while data keeps coming.
func TestHalfClosedDownloadKeepsReading(t *testing.T) {
	c := halfClosed(t, func(s net.Conn) {
		defer s.Close()
		for range 5 {
			time.Sleep(100 * time.Millisecond)
			s.Write([]byte("a"))
		}
	})
	c.SetReadDeadline(time.Now().Add(300 * time.Millisecond)) // what tun2socks does once the app is done sending
	b, err := readAll(t, c)
	if err != nil || string(b) != "aaaaa" {
		t.Fatalf("read %q, %v", b, err)
	}
}

// A server that neither answers nor closes after the app is done must not keep the connection
// (two goroutines, buffers, a socket) forever: that piled up into gigabytes over hours (#119).
func TestHalfClosedSilentServerTimesOut(t *testing.T) {
	c := halfClosed(t, func(s net.Conn) {}) // never answers, never closes
	c.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	_, err := readAll(t, c)
	if ne, ok := err.(net.Error); !ok || !ne.Timeout() {
		t.Fatalf("want a timeout, got %v", err)
	}
}
