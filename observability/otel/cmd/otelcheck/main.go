package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/1cbyc/SRE/observability/otel/internal/checker"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("otelcheck", flag.ContinueOnError)
	flags.SetOutput(stderr)
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() > 1 {
		fmt.Fprintln(stderr, "usage: otelcheck [FILE]")
		return 2
	}
	input := stdin
	var file *os.File
	if flags.NArg() == 1 && flags.Arg(0) != "-" {
		var err error
		file, err = os.Open(flags.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "open input: %v\n", err)
			return 2
		}
		defer file.Close()
		input = file
	}
	result, err := checker.Check(input)
	if err != nil {
		fmt.Fprintf(stderr, "invalid telemetry: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "validated %d record(s)\n", result.Records)
	return 0
}
