package engine

import (
	"net"
	"runtime"
	"sync"
	"testing"
	"time"

	"net-merge/internal/nics"
)

// udpFlowActivity.app was written by record (under u.mu) and read by untrackUDP (under the scheduler's
// mu): two locks that know nothing about each other. Run both over the same sockets: as long as
// record can still write the field, the race detector reports it.
func TestUDPAppIsNotWrittenWhileUntracked(t *testing.T) {
	s := NewScheduler([]nics.Nic{nic("A", "10.0.0.1", 1)})
	const n = 200
	socks := make([]*udpFlowActivity, n)
	for i := range socks {
		socks[i] = &udpFlowActivity{}
	}
	now := time.Now()
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for _, u := range socks {
			u.record(120, &net.UDPAddr{IP: net.IPv4(10, 1, 0, 1), Port: 27015}, now)
			runtime.Gosched()
		}
	}()
	go func() {
		defer wg.Done()
		for _, u := range socks {
			s.untrackUDP(s.slots[0], Fam4, u)
			runtime.Gosched()
		}
	}()
	wg.Wait()
}
