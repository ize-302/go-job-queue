package main

import (
	"cloud-platform-aws/app/internal/common"
	"cloud-platform-aws/app/internal/config"
	"cloud-platform-aws/app/internal/db"
	"cloud-platform-aws/app/internal/health"
	"cloud-platform-aws/app/internal/jobs"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
)

func newHandler(cfg config.Config, pinger health.Pinger, store jobs.Queue, logger *slog.Logger) http.Handler {
	router := chi.NewMux()

	humaCfg := huma.DefaultConfig("Cloud Platform API", "1.0.0")
	humaCfg.Info.Description = "Job queue API backed by PostgreSQL"
	humaCfg.DocsRenderer = huma.DocsRendererSwaggerUI
	humaCfg.CreateHooks = nil // disable $schema
	humaCfg.DocsPath = "/swagger"
	huma.NewError = func(status int, message string, errs ...error) huma.StatusError {
		return &common.MyError{
			Data:    nil,
			Status:  status,
			Message: message,
		}
	}

	api := humachi.New(router, humaCfg)
	apiGroup := huma.NewGroup(api, "/api")

	// Health probes stay at root paths for ALB/Kubernetes checks
	health.NewHealthHandler(api, pinger, cfg.AppEnv, logger).RegisterRoutes()

	// Jobs routes under /api/jobs
	jobService := jobs.NewJobService(store, logger)
	jobs.NewJobHandler(apiGroup, jobService).RegisterRoutes()

	return common.CorsMiddleware(router)
}

func main() {
	// allow docker HEALTHCHECK to work inside of distroless images without curl or /bnin/sh
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(runHealthCheck())
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid config", "error", err)
		os.Exit(1)
	}

	// cancel root context when CTRL+C (SIGINT) is fired or container stops (SIGTERM)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		logger.Error("failed to connect to postgres", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	store := jobs.NewPostgresStore(pool)
	handler := newHandler(cfg, pool, store, logger)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       65 * time.Second, // > 60s AWS ALB default idle timeout
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("api server listening", "addr", srv.Addr, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		logger.Error("server crashed", "error", err)
		os.Exit(1)
	case <-ctx.Done():
		logger.Info("shutdown signal received, draining HTTP connections")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
	logger.Info("api server stopped cleanly")
}

func runHealthCheck() int {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/healthz")
	if err != nil {
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
