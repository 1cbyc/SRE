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
	var value int
	if err := connection.QueryRow(ctx, "select 42").Scan(&value); err != nil || value != 42 {
		fmt.Fprintf(os.Stderr, "query: value=%d err=%v\n", value, err)
		os.Exit(1)
	}
	fmt.Println("go: PostgreSQL query passed")
}
