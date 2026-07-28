// Command openresourcebuild runs openresourcebuild's HTTP server:
// PAM-backed authentication plus the dashboard UI defined under
// internal/handler and internal/views.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/openresourcebuild/openresourcebuild/config"
	"github.com/openresourcebuild/openresourcebuild/internal/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("openresourcebuild: fatal", "error", err)
		os.Exit(1)
	}
}

// run builds and serves openresourcebuild until ctx is canceled by an
// interrupt or SIGTERM, then shuts down gracefully.
func run(logger *slog.Logger) error {
	srv, err := server.New(logger)
	if err != nil {
		return fmt.Errorf("build server: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info("starting openresourcebuild", "addr", config.ListenAddr)
	if err := srv.Run(ctx, config.ListenAddr); err != nil {
		return fmt.Errorf("run server: %w", err)
	}
	return nil
}
