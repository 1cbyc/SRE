package main

import (
	"fmt"
	"os"

	"github.com/1cbyc/SRE/operations/plat/internal/plat"
)

func main() {
	if err := plat.Run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "plat:", err)
		os.Exit(2)
	}
}
