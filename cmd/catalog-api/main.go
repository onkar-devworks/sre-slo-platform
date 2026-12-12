// Command catalog-api serves the product catalog API with Prometheus metrics,
// health probes and graceful shutdown.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/onkar-devworks/sre-slo-platform/internal/chaos"
	"github.com/onkar-devworks/sre-slo-platform/internal/metrics"
	"github.com/onkar-devworks/sre-slo-platform/internal/server"
	"github.com/onkar-devworks/sre-slo-platform/internal/store"
)

// Set at build time with -ldflags.
var (
	version = "dev"
	commit  = "none"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(logger); err != nil {
		logger.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	addr := envOr("LISTEN_ADDR", ":8080")
	drain := envDuration("SHUTDOWN_DRAIN", 5*time.Second)

	m := metrics.New()
	m.BuildInfo.WithLabelValues(version, commit).Set(1)

	srv := server.New(server.Options{
		Store:       store.New(store.DefaultSeed()...),
		Metrics:     m,
		Chaos:       chaos.New(chaos.Config{}),
		Logger:      logger,
		EnableAdmin: envBool("ENABLE_ADMIN", false),
	})

	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      40 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", addr, "version", version, "commit", commit)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()
	srv.SetReady(true)

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	// Fail readiness first so load balancers stop routing, then drain.
	logger.Info("shutdown signal received; draining", "drain", drain.String())
	srv.SetReady(false)
	time.Sleep(drain)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	logger.Info("shutdown complete")
	return nil
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envBool(k string, def bool) bool {
	if b, err := strconv.ParseBool(os.Getenv(k)); err == nil {
		return b
	}
	return def
}

func envDuration(k string, def time.Duration) time.Duration {
	if d, err := time.ParseDuration(os.Getenv(k)); err == nil {
		return d
	}
	return def
}
