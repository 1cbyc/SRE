package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/1cbyc/SRE/delivery/tstkit/internal/runner"
)

func main() {
	os.Exit(run())
}

func run() int {
	config, err := runner.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "tstkit: %v\n", err)
		fmt.Fprintln(os.Stderr, "usage: tstkit [--image IMAGE] [--timeout DURATION] -- COMMAND [ARG...]")
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	exitCode, err := runner.Run(ctx, config, runner.PostgreSQLProvisioner{}, runner.Executor{}, os.Environ(), os.Stdin, os.Stdout, os.Stderr)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			fmt.Fprintf(os.Stderr, "tstkit: %v\n", err)
		}
		return exitCode
	}
	return exitCode
}
