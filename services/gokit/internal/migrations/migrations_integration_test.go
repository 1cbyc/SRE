//go:build integration

package migrations

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestApplyUpDownUp(t *testing.T) {
	databaseURL := os.Getenv("GOKIT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("GOKIT_TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = conn.Close(context.Background()) }()
	for _, direction := range []string{"up", "down", "up"} {
		if err := Apply(ctx, conn, direction); err != nil {
			t.Fatalf("Apply(%q): %v", direction, err)
		}
	}
	var tableName string
	if err := conn.QueryRow(ctx, "SELECT to_regclass('public.service_meta')::text").Scan(&tableName); err != nil {
		t.Fatalf("verify table: %v", err)
	}
	if tableName != "service_meta" {
		t.Fatalf("table = %q", tableName)
	}
}
