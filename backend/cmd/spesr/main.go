// Command spesr serves the API and the embedded frontend, and prints the OpenAPI spec with `spesr openapi`
package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/natrontech/spesr/backend/internal/bootstrap"
	"github.com/natrontech/spesr/backend/internal/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	run := serve
	if len(os.Args) > 1 && os.Args[1] == "openapi" {
		run = printOpenAPI
	}
	err := run(ctx)
	if err != nil {
		slog.Error("Spesr stopped", slog.Any("error", err))
		os.Exit(1) //nolint:gocritic // The process ends anyway, so the signal handler needs no cleanup
	}
}

func serve(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	return bootstrap.Run(ctx, cfg)
}

func printOpenAPI(context.Context) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(bootstrap.OpenAPI())
}
