package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
)

const (
	port         = 5433
	databaseName = "hrms"
	dataFolder   = "tmp/localdb"
)

func main() {
	if err := run(); err != nil {
		slog.Error("local database stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	root, err := filepath.Abs(dataFolder)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	postgres := embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().
		Version(embeddedpostgres.V17).
		Port(port).
		Database(databaseName).
		RuntimePath(filepath.Join(root, "runtime")).
		DataPath(filepath.Join(root, "data")))
	if err := postgres.Start(); err != nil {
		return err
	}
	slog.Info("local database ready", "port", port, "database", databaseName)

	<-ctx.Done()
	return postgres.Stop()
}
