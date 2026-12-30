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

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/auth"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/config"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/database"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/mailer"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/server"
)

const (
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if err := cfg.ValidateServer(); err != nil {
		return err
	}

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := database.Migrate(pool); err != nil {
		return err
	}

	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           server.NewRouter(pool, auth.NewTokens(cfg.AuthSecret), newCodeSender(cfg), cfg.AuthSecret),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	serveErrors := make(chan error, 1)
	go func() {
		slog.Info("server started", "port", cfg.Port)
		serveErrors <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serveErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		return httpServer.Shutdown(shutdownCtx)
	}
}

func newCodeSender(cfg config.Config) auth.CodeSender {
	if cfg.ResendAPIKey == "" {
		slog.Warn("RESEND_API_KEY is not set, verification codes are only logged")
		return mailer.Log{}
	}
	return mailer.NewResend(cfg.ResendAPIKey, cfg.EmailFrom)
}
