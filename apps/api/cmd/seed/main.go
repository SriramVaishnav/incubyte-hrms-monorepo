package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"time"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/config"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/database"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/seed"
)

var datasetDate = time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)

func main() {
	employeeCount := flag.Int("employees", 10000, "number of employees to create")
	randomSeed := flag.Uint64("seed", 42, "random seed")
	reset := flag.Bool("reset", false, "replace existing employees and salaries")
	flag.Parse()

	options := seed.Options{EmployeeCount: *employeeCount, RandomSeed: *randomSeed, AsOf: datasetDate}
	if err := run(options, *reset); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func run(options seed.Options, reset bool) error {
	startedAt := time.Now()
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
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

	dataset := seed.Generate(options)
	if err := seed.Store(ctx, pool, dataset, reset); err != nil {
		return err
	}
	slog.Info("seed complete",
		"employees", len(dataset.Employees),
		"salaryRecords", len(dataset.SalaryRecords),
		"duration", time.Since(startedAt).Round(time.Millisecond))
	return nil
}
