package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

func main() {
	databaseURL := os.Getenv("TSTKIT_DATABASE_URL")
	if databaseURL == "" {
		fmt.Fprintln(os.Stderr, "TSTKIT_DATABASE_URL is required")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	connection, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect: %v\n", err)
		os.Exit(1)
	}
	defer connection.Close(context.Background())
	if _, err := connection.Exec(ctx, `create table account (id bigint primary key, balance bigint not null check (balance >= 0))`); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}
	tx, err := connection.Begin(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "begin: %v\n", err)
		os.Exit(1)
	}
	if _, err := tx.Exec(ctx, `insert into account (id, balance) values (1, 100)`); err != nil {
		fmt.Fprintf(os.Stderr, "insert: %v\n", err)
		os.Exit(1)
	}
	if err := tx.Rollback(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "rollback: %v\n", err)
		os.Exit(1)
	}
	var count int
	if err := connection.QueryRow(ctx, `select count(*) from account`).Scan(&count); err != nil || count != 0 {
		fmt.Fprintf(os.Stderr, "rollback evidence: count=%d err=%v\n", count, err)
		os.Exit(1)
	}
	fmt.Println("go: migration and rollback passed")
}
