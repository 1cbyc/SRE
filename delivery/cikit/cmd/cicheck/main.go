package main

import (
	"fmt"
	"os"

	"github.com/1cbyc/SRE/delivery/cikit/internal/check"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: cicheck WORKFLOW [WORKFLOW ...]")
		os.Exit(2)
	}

	failed := false
	for _, path := range os.Args[1:] {
		findings, err := check.File(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
			failed = true
			continue
		}
		for _, finding := range findings {
			fmt.Fprintf(os.Stderr, "%s:%d:%d: %s\n", path, finding.Line, finding.Column, finding.Message)
			failed = true
		}
	}
	if failed {
		os.Exit(1)
	}
}
