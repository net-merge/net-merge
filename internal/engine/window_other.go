//go:build !windows

package engine

import "net"

type localWindow struct{}

func (*localWindow) observe(net.Conn, *Slot, int, bool) {}
func (*localWindow) release()                           {}
