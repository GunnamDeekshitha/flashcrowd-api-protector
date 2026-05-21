package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/GunnamDeekshitha/flashcrowd-api-protector/internal/config"
	"github.com/GunnamDeekshitha/flashcrowd-api-protector/internal/limiter"
	"github.com/GunnamDeekshitha/flashcrowd-api-protector/internal/server"
)

func main() {
	// 0. Setup structured logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	slog.Info("Starting Flashcrowd API Protector...")

	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Initialize metrics and limiter
	metrics := limiter.NewMetrics()
	manager := limiter.NewAdaptiveManager(metrics, cfg)

	// 3. Setup HTTP server and routes
	mux := http.NewServeMux()
	server.SetupRoutes(mux, manager, metrics)

	port := ":" + cfg.Port
	srv := &http.Server{
		Addr:    port,
		Handler: mux,
	}

	// 4. Start the server in a goroutine
	go func() {
		slog.Info("Server listening", "port", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Server failed", "error", err)
			os.Exit(1)
		}
	}()

	// 5. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	// Listen for OS Interrupt (Ctrl+C) and SIGTERM (Docker/K8s shutdown)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Block until we receive our signal
	<-quit
	slog.Info("Server is shutting down...")

	// Create a deadline to wait for active requests to finish (e.g. 5 seconds)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Doesn't block if no connections, but will otherwise wait until the timeout deadline.
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}

	slog.Info("Server exiting")
}
