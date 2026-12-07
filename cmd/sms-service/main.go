package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"smsservice/internal/infrastructure"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	config, err := infrastructure.LoadConfig()
	if err != nil {
		logger.Error("configuration_failed", "error", err.Error())
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := infrastructure.Run(ctx, config, os.Stdout); err != nil {
		logger.Error("server_failed", "error", err.Error())
		os.Exit(1)
	}
}
