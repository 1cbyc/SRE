package migrations

import (
	"context"
	_ "embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

//go:embed 001_up.sql
var upSQL string

//go:embed 001_down.sql
var downSQL string

func Apply(ctx context.Context, conn *pgx.Conn, direction string) error {
	var statement string
	switch direction {
	case "up":
		statement = upSQL
	case "down":
		statement = downSQL
	default:
		return errors.New("migration direction must be up or down")
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, statement); err != nil {
		return fmt.Errorf("execute migration: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}
	return nil
}
