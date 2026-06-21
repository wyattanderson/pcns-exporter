package pcns

import (
	"context"
	"errors"
	"log/slog"
	"net"
)

// DefaultUDPAddress is the default PCNS UDP status/configuration port.
const DefaultUDPAddress = ":3052"

// Listener receives PCNS UDP packets and stores their raw fields.
type Listener struct {
	address string
	store   *Store
	logger  *slog.Logger
}

// NewListener creates a PCNS UDP listener.
func NewListener(address string, store *Store, logger *slog.Logger) *Listener {
	if address == "" {
		address = DefaultUDPAddress
	}
	if logger == nil {
		logger = slog.Default()
	}

	return &Listener{
		address: address,
		store:   store,
		logger:  logger,
	}
}

// Run starts listening for PCNS UDP packets until ctx is canceled.
func (l *Listener) Run(ctx context.Context) error {
	return l.RunWithReady(ctx, nil)
}

// RunWithReady starts listening for PCNS UDP packets, calls ready after
// listening succeeds, and blocks until ctx is canceled.
func (l *Listener) RunWithReady(ctx context.Context, ready func()) error {
	var listenConfig net.ListenConfig
	conn, err := listenConfig.ListenPacket(ctx, "udp", l.address)
	if err != nil {
		return err
	}
	defer func() {
		_ = conn.Close()
	}()

	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	buf := make([]byte, 4096)
	l.logger.Info("starting PCNS UDP listener", "address", l.address)
	if ready != nil {
		ready()
	}

	for {
		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}

		packet, err := ParsePacket(buf[:n])
		if err != nil {
			l.logger.Debug("dropping invalid PCNS packet", "source", addr.String(), "error", err)
			continue
		}

		sourceIP := sourceIP(addr)
		l.store.PutPacket(sourceIP, packet)
		l.logger.Debug(
			"stored PCNS packet fields",
			"source_ip", sourceIP,
			"packet_type", packet.Type,
			"field_count", len(packet.Fields),
		)
	}
}

func sourceIP(addr net.Addr) string {
	switch typed := addr.(type) {
	case *net.UDPAddr:
		return typed.IP.String()
	default:
		host, _, err := net.SplitHostPort(addr.String())
		if err == nil {
			return host
		}
		return addr.String()
	}
}
