package engine

import (
	"net"
	"sync/atomic"

	"golang.org/x/sys/windows"
)

// On Windows, concurrent loopback senders can spend milliseconds waiting
// for updates to a small receive window. SO_RCVBUF disables auto-tuning,
// so leave every off-host connection alone, including LAN destinations.
const (
	bulkReadBytes = 1 << 20
	localBuffer   = 4 << 20
	// A relay can read ahead of its second socket. Limit its backlog to
	// four copy buffers so the receiver can keep up on long transfers.
	relayWindow = 512 << 10
)

// Bound the total requested space for active local readers to 64 MiB.
var localWindows = make(chan struct{}, 16)

type localWindow struct {
	read  atomic.Int64
	state atomic.Uint32
}

const (
	windowIdle uint32 = iota
	windowGrown
	windowClosed
)

func localTCP(c net.Conn) *net.TCPConn {
	tcp, ok := c.(*net.TCPConn)
	if !ok {
		return nil
	}
	local, _ := tcp.LocalAddr().(*net.TCPAddr)
	remote, _ := tcp.RemoteAddr().(*net.TCPAddr)
	if local == nil || remote == nil || !local.IP.IsLoopback() || !remote.IP.IsLoopback() {
		return nil
	}
	return tcp
}

// Try only once, as the reader becomes a bulk transfer.
func (w *localWindow) observe(src net.Conn, sl *Slot, n int, relay bool) {
	if w.read.Load() >= bulkReadBytes {
		return
	}
	// Exactly one read crosses the threshold, even with concurrent readers.
	total := w.read.Add(int64(n))
	if total < bulkReadBytes || total-int64(n) >= bulkReadBytes {
		return
	}
	// Decide once per reader. With many parallel connections the existing
	// windows provide enough space and bigger buffers hurt throughput.
	if sl.active.Load() > 2 || sl.limit.Load() != nil {
		return
	}
	tcp := localTCP(src)
	if tcp == nil {
		return
	}
	select {
	case localWindows <- struct{}{}:
	default:
		return
	}
	want := localBuffer
	if relay {
		want = relayWindow
	}
	if !growLocalBuffer(tcp, want) || !w.state.CompareAndSwap(windowIdle, windowGrown) {
		// The socket option failed, or Close raced this read.
		<-localWindows
	}
}

func (w *localWindow) release() {
	if w.state.Swap(windowClosed) == windowGrown {
		<-localWindows
	}
}

// A best-effort optimization. Keep a larger buffer chosen by the caller.
func growLocalBuffer(c *net.TCPConn, want int) bool {
	raw, err := c.SyscallConn()
	if err != nil {
		return false
	}
	var grew bool
	err = raw.Control(func(fd uintptr) {
		h := windows.Handle(fd)
		size, e := windows.GetsockoptInt(h, windows.SOL_SOCKET, windows.SO_RCVBUF)
		if e == nil && size < want {
			grew = windows.SetsockoptInt(h, windows.SOL_SOCKET, windows.SO_RCVBUF, want) == nil
		}
	})
	return err == nil && grew
}
