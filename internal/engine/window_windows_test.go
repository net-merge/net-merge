package engine

import (
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func windowPair(t *testing.T) (*net.TCPConn, *net.TCPConn) {
	t.Helper()
	ln, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	deadline := time.Now().Add(10 * time.Second)
	ln.SetDeadline(deadline)
	a, err := net.DialTCP("tcp4", nil, ln.Addr().(*net.TCPAddr))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() })
	b, err := ln.AcceptTCP()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Close() })
	a.SetDeadline(deadline)
	b.SetDeadline(deadline)
	if err := a.SetReadBuffer(256 << 10); err != nil {
		t.Fatal(err)
	}
	return a, b
}

func receiveBuffer(t *testing.T, c *net.TCPConn) int {
	t.Helper()
	raw, err := c.SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if e := raw.Control(func(fd uintptr) {
		n, err = windows.GetsockoptInt(windows.Handle(fd), windows.SOL_SOCKET, windows.SO_RCVBUF)
	}); e != nil {
		t.Fatal(e)
	}
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Check socket behavior, not wall-clock speed, which depends on host load.
func TestBulkLoopbackRead(t *testing.T) {
	for _, tt := range []struct {
		name  string
		limit float64
	}{
		{"uncapped", 0}, {"capped", 400},
	} {
		t.Run(tt.name, func(t *testing.T) {
			a, b := windowPair(t)
			sl := &Slot{}
			sl.setLimit(tt.limit)
			c := &slotConn{TCPConn: a, sl: sl, fam: Fam4, s: NewScheduler(nil)}
			defer c.Close()
			const size = bulkReadBytes
			done := make(chan error, 1)
			go func() { _, err := b.Write(make([]byte, size)); done <- err }()
			buf := make([]byte, size)
			if _, err := io.ReadFull(c, buf[:size-1]); err != nil {
				t.Fatal(err)
			}
			if n := receiveBuffer(t, a); n != 256<<10 {
				t.Fatalf("short read changed buffer to %d", n)
			}
			if _, err := io.ReadFull(c, buf[:1]); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			want := 256 << 10
			if tt.limit == 0 {
				want = localBuffer
			}
			if got := receiveBuffer(t, a); got != want {
				t.Fatalf("bulk receive buffer = %d, want %d", got, want)
			}
		})
	}
}

func TestLocalWindowGuards(t *testing.T) {
	c, _ := windowPair(t)
	sl := &Slot{}
	var w localWindow
	sl.active.Store(3)
	w.observe(c, sl, bulkReadBytes, false)
	w.release()
	if got := receiveBuffer(t, c); got != 256<<10 {
		t.Fatalf("busy adapter changed buffer to %d", got)
	}

	sl.active.Store(1)
	if err := c.SetReadBuffer(2 * localBuffer); err != nil {
		t.Fatal(err)
	}
	var large localWindow
	large.observe(c, sl, bulkReadBytes, false)
	large.release()
	if got := receiveBuffer(t, c); got != 2*localBuffer {
		t.Fatalf("larger buffer changed to %d", got)
	}

	// A failed socket option must not leak a window reservation.
	c.Close()
	var closed localWindow
	closed.observe(c, sl, bulkReadBytes, false)
	if n := len(localWindows); n != 0 {
		t.Fatalf("%d window reservations after close", n)
	}
}

func TestLocalWindowBudget(t *testing.T) {
	c, _ := windowPair(t)
	sl := &Slot{}
	// Leave one place. Concurrent reads should claim it exactly once.
	for i := 0; i < cap(localWindows)-1; i++ {
		select {
		case localWindows <- struct{}{}:
		default:
			t.Fatal("unexpected active local reader")
		}
		defer func() {
			select {
			case <-localWindows:
			default:
				t.Error("lost reservation")
			}
		}()
	}
	var w localWindow
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { w.observe(c, sl, bulkReadBytes/4, false) })
	}
	wg.Wait()
	defer w.release()
	if n := len(localWindows); n != cap(localWindows) {
		t.Fatalf("expected a full budget, got %d", n)
	}
	other, _ := windowPair(t)
	var refused localWindow
	refused.observe(other, sl, bulkReadBytes, false)
	refused.release()
	if got := receiveBuffer(t, other); got != 256<<10 {
		t.Fatalf("exceeded window budget, got %d", got)
	}
	w.release()
	w.release()
	if n := len(localWindows); n != cap(localWindows)-1 {
		t.Fatalf("budget after repeated close = %d", n)
	}
}

func TestLocalRelayWindow(t *testing.T) {
	src, send := windowPair(t)
	dst, receive := windowPair(t)
	sl := &Slot{}
	done := make(chan struct{})
	go func() {
		pump(dst, src, &sl.bytesIn[Fam4], sl, true, &flowActivity{})
		close(done)
	}()
	sent := make(chan error, 1)
	go func() {
		_, err := send.Write(make([]byte, 2*bulkReadBytes))
		send.CloseWrite()
		sent <- err
	}()
	n, err := io.Copy(io.Discard, receive)
	if err != nil || n != 2*bulkReadBytes {
		t.Fatalf("relay copied %d bytes, %v", n, err)
	}
	if err := <-sent; err != nil {
		t.Fatal(err)
	}
	<-done
	if got := receiveBuffer(t, src); got != relayWindow {
		t.Fatalf("relay buffer = %d, want %d", got, relayWindow)
	}
	if n := len(localWindows); n != 0 {
		t.Fatalf("relay retained %d windows", n)
	}
}
