// Package bootstrap wires every module together and runs the server
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/natrontech/spesr/backend/internal/common"
	"github.com/natrontech/spesr/backend/internal/config"
	"github.com/natrontech/spesr/backend/internal/customers"
	"github.com/natrontech/spesr/backend/internal/database"
	"github.com/natrontech/spesr/backend/internal/receipts"
)

// Run starts the server and blocks until ctx is canceled
func Run(ctx context.Context, cfg *config.Config) error {
	opts := &slog.HandlerOptions{Level: cfg.LogLevel}
	var logHandler slog.Handler = slog.NewTextHandler(os.Stderr, opts)
	if cfg.LogJSON {
		logHandler = slog.NewJSONHandler(os.Stderr, opts)
	}
	slog.SetDefault(slog.New(logHandler))
	slog.InfoContext(ctx, "Spesr is starting", slog.String("version", common.Version))

	receiptsDir := filepath.Join(cfg.DataDir, "receipts")
	err := os.MkdirAll(receiptsDir, 0o750)
	if err != nil {
		return fmt.Errorf("failed to create the data directory: %w", err)
	}
	db, err := database.Open(ctx, filepath.Join(cfg.DataDir, "spesr.db"))
	if err != nil {
		return err
	}
	defer db.Close()

	receiptService := receipts.New(db, receiptsDir)
	go receiptService.Prune(ctx)
	customerService := customers.New(cfg, db)
	if cfg.BexioClientID != "" {
		go customerService.KeepSynced(ctx)
	}

	_, handler := newRouter(cfg, db, receiptService, customerService)
	srv := &http.Server{
		Addr:              ":" + strconv.Itoa(cfg.Port),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		// Receipts are uploaded over slow mobile connections, and an export takes a while to build
		ReadTimeout:  2 * time.Minute,
		WriteTimeout: 5 * time.Minute,
		IdleTimeout:  2 * time.Minute,
	}

	// Once ctx ends, running requests get ten seconds to finish
	drained := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		drained <- srv.Shutdown(shutdownCtx)
	}()

	slog.InfoContext(ctx, "Server listening", slog.String("addr", srv.Addr))
	err = srv.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server failed: %w", err)
	}
	return <-drained
}
