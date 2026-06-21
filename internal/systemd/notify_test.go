package systemd

import (
	"net"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNotifyReadyNoSocket(t *testing.T) {
	t.Setenv("NOTIFY_SOCKET", "")

	notified, err := NotifyReady()
	require.NoError(t, err)
	require.False(t, notified)
}

func TestNotifyReadySendsReady(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "notify.sock")
	addr := &net.UnixAddr{Name: socket, Net: "unixgram"}
	conn, err := net.ListenUnixgram("unixgram", addr)
	require.NoError(t, err)
	defer func() {
		_ = conn.Close()
	}()

	t.Setenv("NOTIFY_SOCKET", socket)

	errCh := make(chan error, 1)
	msgCh := make(chan string, 1)
	go func() {
		buf := make([]byte, 128)
		n, _, err := conn.ReadFromUnix(buf)
		if err != nil {
			errCh <- err
			return
		}
		msgCh <- string(buf[:n])
	}()

	notified, err := NotifyReady()
	require.NoError(t, err)
	require.True(t, notified)

	select {
	case err := <-errCh:
		require.NoError(t, err)
	case msg := <-msgCh:
		require.Equal(t, "READY=1", msg)
	}
}

func TestSocketNameSupportsAbstractSocket(t *testing.T) {
	require.Equal(t, "\x00pcns-exporter", socketName("@pcns-exporter"))
	require.Equal(t, "/run/systemd/notify", socketName("/run/systemd/notify"))
}
