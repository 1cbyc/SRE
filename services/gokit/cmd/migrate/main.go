package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/1cbyc/SRE/services/gokit/internal/config"
	"github.com/1cbyc/SRE/services/gokit/internal/migrations"
	"github.com/jackc/pgx/v5"
)

func main() {
	if err := run(); err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) != 2 {
		return fmt.Errorf("usage: migrate up|down")
	}
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("configuration: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer func() { _ = conn.Close(context.Background()) }()
	if err := migrations.Apply(ctx, conn, os.Args[1]); err != nil {
		return err
	}
	slog.Info("migration complete", "direction", os.Args[1])
	return nil
}
