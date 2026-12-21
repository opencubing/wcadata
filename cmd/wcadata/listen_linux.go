//go:build amd64 || arm64

package main

import (
	"context"
	"net"
	"syscall"
)

// The syscall package defines SO_REUSEPORT on linux/arm64 only; x86 and ARM share the value.
const soReusePort = 0xf

// A new release binds the same port while the old one still serves it.
func listen(addr string) (net.Listener, error) {
	config := net.ListenConfig{Control: func(_, _ string, conn syscall.RawConn) error {
		var err error
		if controlErr := conn.Control(func(fd uintptr) {
			err = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, soReusePort, 1)
		}); controlErr != nil {
			return controlErr
		}
		return err
	}}
	return config.Listen(context.Background(), "tcp", addr)
}
