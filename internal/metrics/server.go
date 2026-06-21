// Package metrics provides the Prometheus metrics HTTP server.
package metrics

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"pcns-exporter/internal/pcns"
)

// Server serves Prometheus metrics over HTTP.
type Server struct {
	address string
	store   *pcns.Store
	logger  *slog.Logger
}

// NewServer creates a metrics server that listens on address.
func NewServer(address string, store *pcns.Store, logger *slog.Logger) *Server {
	return &Server{
		address: address,
		store:   store,
		logger:  logger,
	}
}

// Run starts the metrics server and blocks until ctx is canceled or serving fails.
func (s *Server) Run(ctx context.Context) error {
	return s.RunWithReady(ctx, nil)
}

// RunWithReady starts the metrics server, calls ready after listening succeeds,
// and blocks until ctx is canceled or serving fails.
func (s *Server) RunWithReady(ctx context.Context, ready func()) error {
	mux := http.NewServeMux()
	registry := prometheus.NewRegistry()
	registry.MustRegister(NewCollector(s.store, s.logger))
	mux.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))

	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:              s.address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		s.logger.Info("starting metrics server", "address", s.address)
		if ready != nil {
			ready()
		}
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		s.logger.Info("stopping metrics server")
		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return <-errCh
	case err := <-errCh:
		return err
	}
}
