package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/dmamontov/periodic-table/apps/backend/internal/cli"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	err := cli.New(logger).ExecuteContext(ctx)

	stop()

	if err != nil {
		logger.Error("periodic", "error", err)
		os.Exit(1)
	}
}
