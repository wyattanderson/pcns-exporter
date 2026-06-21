// Package systemd provides minimal sd_notify support.
package systemd

import (
	"fmt"
	"net"
	"os"
)

// NotifyReady sends READY=1 to the systemd notification socket when enabled.
// It reports whether a notification socket was configured.
func NotifyReady() (bool, error) {
	socket := os.Getenv("NOTIFY_SOCKET")
	if socket == "" {
		return false, nil
	}

	addr := &net.UnixAddr{
		Name: socketName(socket),
		Net:  "unixgram",
	}

	conn, err := net.DialUnix("unixgram", nil, addr)
	if err != nil {
		return true, fmt.Errorf("connect notify socket: %w", err)
	}
	defer func() {
		_ = conn.Close()
	}()

	if _, err := conn.Write([]byte("READY=1")); err != nil {
		return true, fmt.Errorf("write notify socket: %w", err)
	}
	return true, nil
}

func socketName(socket string) string {
	if len(socket) > 0 && socket[0] == '@' {
		return "\x00" + socket[1:]
	}
	return socket
}
