// Package cmd defines the pcns-exporter command-line interface.
package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"pcns-exporter/internal/metrics"
	"pcns-exporter/internal/pcns"
	"pcns-exporter/internal/systemd"
)

const (
	defaultListenAddress     = ":9820"
	defaultPCNSListenAddress = pcns.DefaultUDPAddress
	defaultFieldTTL          = pcns.DefaultFieldTTL
	defaultLogLevel          = "info"
)

type config struct {
	configFile        string
	listenAddress     string
	pcnsListenAddress string
	fieldTTL          time.Duration
	logLevel          string
}

// Execute runs the root command.
func Execute() error {
	return newRootCommand().Execute()
}

func newRootCommand() *cobra.Command {
	cfg := &config{}
	v := viper.New()

	rootCmd := &cobra.Command{
		Use:   "pcns-exporter",
		Short: "Export collected APC PCNS data as Prometheus metrics",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := loadConfig(v, cfg); err != nil {
				return err
			}

			logger, err := newLogger(cfg.logLevel)
			if err != nil {
				return err
			}
			slog.SetDefault(logger)

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			ctx, cancel := context.WithCancel(ctx)
			defer cancel()

			store := pcns.NewStore(cfg.fieldTTL)
			go store.RunSweeper(ctx, cfg.fieldTTL/2)

			errCh := make(chan error, 2)
			readyCh := make(chan string, 2)

			server := metrics.NewServer(cfg.listenAddress, store, logger)
			go func() {
				errCh <- server.RunWithReady(ctx, func() {
					readyCh <- "metrics"
				})
			}()

			listener := pcns.NewListener(cfg.pcnsListenAddress, store, logger)
			go func() {
				errCh <- listener.RunWithReady(ctx, func() {
					readyCh <- "pcns"
				})
			}()

			ready := map[string]bool{}
			for len(ready) < 2 {
				select {
				case name := <-readyCh:
					ready[name] = true
				case runErr := <-errCh:
					cancel()
					if err2 := <-errCh; runErr == nil {
						runErr = err2
					}
					return runErr
				}
			}

			if notified, err := systemd.NotifyReady(); err != nil {
				cancel()
				if err2 := <-errCh; err2 != nil {
					logger.Error("service failed after systemd readiness notification failed", "error", err2)
				}
				return err
			} else if notified {
				logger.Info("notified systemd readiness")
			}

			runErr := <-errCh
			cancel()
			if err2 := <-errCh; runErr == nil {
				runErr = err2
			}
			return runErr
		},
	}

	rootCmd.PersistentFlags().StringVar(&cfg.configFile, "config", "", "config file path")
	rootCmd.Flags().String("listen-address", defaultListenAddress, "address for the metrics server to listen on")
	rootCmd.Flags().String("pcns-listen-address", defaultPCNSListenAddress, "address for the PCNS UDP listener to listen on")
	rootCmd.Flags().Duration("field-ttl", defaultFieldTTL, "TTL for raw PCNS fields in the in-memory store")
	rootCmd.Flags().String("log-level", defaultLogLevel, "log level: debug, info, warn, or error")

	mustBind(v, "listen-address", rootCmd.Flags().Lookup("listen-address"))
	mustBind(v, "pcns-listen-address", rootCmd.Flags().Lookup("pcns-listen-address"))
	mustBind(v, "field-ttl", rootCmd.Flags().Lookup("field-ttl"))
	mustBind(v, "log-level", rootCmd.Flags().Lookup("log-level"))

	v.SetEnvPrefix("PCNS_EXPORTER")
	v.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	v.AutomaticEnv()
	v.SetDefault("listen-address", defaultListenAddress)
	v.SetDefault("pcns-listen-address", defaultPCNSListenAddress)
	v.SetDefault("field-ttl", defaultFieldTTL)
	v.SetDefault("log-level", defaultLogLevel)

	return rootCmd
}

func loadConfig(v *viper.Viper, cfg *config) error {
	if cfg.configFile != "" {
		v.SetConfigFile(cfg.configFile)
		if err := v.ReadInConfig(); err != nil {
			return fmt.Errorf("read config: %w", err)
		}
	}

	cfg.listenAddress = v.GetString("listen-address")
	cfg.pcnsListenAddress = v.GetString("pcns-listen-address")
	cfg.fieldTTL = v.GetDuration("field-ttl")
	cfg.logLevel = v.GetString("log-level")
	return nil
}

func newLogger(levelName string) (*slog.Logger, error) {
	var level slog.Level
	switch strings.ToLower(levelName) {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn", "warning":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		return nil, fmt.Errorf("unsupported log level %q", levelName)
	}

	return slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: level,
	})), nil
}

func mustBind(v *viper.Viper, key string, flag *pflag.Flag) {
	if err := v.BindPFlag(key, flag); err != nil {
		panic(err)
	}
}
