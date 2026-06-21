package pcns

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListenerStoresPacketBySourceIP(t *testing.T) {
	store := NewStore(time.Minute)
	address := freeUDPAddress(t)
	listener := NewListener(address, store, slog.New(slog.NewTextHandler(io.Discard, nil)))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- listener.Run(ctx)
	}()

	var listenConfig net.ListenConfig
	conn, err := listenConfig.ListenPacket(context.Background(), "udp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() {
		_ = conn.Close()
	}()

	remoteAddr, err := net.ResolveUDPAddr("udp", address)
	require.NoError(t, err)

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		_, err = conn.WriteTo([]byte("MASTATUS\n<BODY>\n4C=120.45\n</BODY>\n"), remoteAddr)
		require.NoError(t, err)

		localAddr := conn.LocalAddr().(*net.UDPAddr)
		got, ok := store.Get(localAddr.IP.String(), "4C")
		if ok && len(got) == 1 && got[0] == "120.45" {
			cancel()
			require.NoError(t, <-errCh)
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	assert.Fail(t, "listener did not store field by source IP")
}

func freeUDPAddress(t *testing.T) string {
	t.Helper()

	var listenConfig net.ListenConfig
	conn, err := listenConfig.ListenPacket(context.Background(), "udp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() {
		_ = conn.Close()
	}()

	return conn.LocalAddr().String()
}
