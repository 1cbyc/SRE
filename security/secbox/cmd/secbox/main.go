package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/1cbyc/SRE/security/secbox/internal/scan"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	flags := flag.NewFlagSet("secbox", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	root := flags.String("root", ".", "repository root")
	format := flags.String("format", "text", "output format: text, json, or sarif")
	output := flags.String("output", "", "write output to a file instead of stdout")
	config := flags.String("config", ".secbox.json", "configuration path, relative to root")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "secbox: positional arguments are not accepted")
		return 2
	}

	report, err := scan.Repository(*root, *config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "secbox: %v\n", err)
		return 2
	}
	data, err := scan.Render(report, *format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "secbox: %v\n", err)
		return 2
	}
	if *output == "" {
		_, err = os.Stdout.Write(data)
	} else {
		err = os.WriteFile(*output, data, 0o600)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "secbox: write output: %v\n", err)
		return 2
	}
	if len(report.Findings) > 0 {
		return 1
	}
	return 0
}
