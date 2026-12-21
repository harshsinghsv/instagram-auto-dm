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

	"github.com/joho/godotenv"

	"instagram-autodm/internal/api"
	"instagram-autodm/internal/auth"
	"instagram-autodm/internal/config"
	"instagram-autodm/internal/crypto"
	"instagram-autodm/internal/db"
	"instagram-autodm/internal/meta"
	"instagram-autodm/internal/queue"
	"instagram-autodm/internal/ratelimit"
	"instagram-autodm/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	if err := godotenv.Load(); err != nil {
		logger.Info("no .env file found; reading environment variables directly")
	}

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config error", "err", err)
		os.Exit(1)
	}

	cipher, err := crypto.NewTokenCipher(cfg.TokenEncKeyHex)
	if err != nil {
		logger.Error("token cipher error", "err", err)
		os.Exit(1)
	}
	if !cipher.Enabled() {
		logger.Warn("TOKEN_ENC_KEY not set; IG access tokens stored unencrypted (dev only)")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	conn, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database init error", "err", err)
		os.Exit(1)
	}
	defer conn.Close()
	logger.Info("database connected and migrated")

	pgStore := store.NewPostgresStore(conn)
	authMgr := auth.NewManager(cfg.JWTSecret, 7*24*time.Hour)
	metaClient := meta.NewClient(cfg.GraphAPIVersion)
	limiter := ratelimit.NewSlidingWindow(cfg.RateLimitPerMin, time.Minute)

	pool := queue.NewWorkerPool(pgStore, metaClient, cipher, limiter, cfg, logger)
	pool.Start(ctx)

	srv := api.NewServer(pgStore, cfg, authMgr, cipher, logger)
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           srv.Router(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("http server listening", "port", cfg.Port, "graph_version", cfg.GraphAPIVersion)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server error", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down gracefully")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
	pool.Wait()
	logger.Info("server stopped cleanly")
}
