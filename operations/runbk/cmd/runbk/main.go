package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/1cbyc/runbk/internal/runbook"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) == 0 {
		usage()
		return 2
	}
	switch args[0] {
	case "list":
		if len(args) != 1 {
			fmt.Fprintln(os.Stderr, "list accepts no arguments")
			return 2
		}
		for _, name := range runbook.Names() {
			d, _ := runbook.Lookup(name)
			fmt.Printf("%-10s %s\n", name, d.Purpose)
		}
		return 0
	case "new":
		return newRunbook(args[1:])
	case "check":
		return check(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		usage()
		return 2
	}
}

func newRunbook(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "new requires a runbook type")
		return 2
	}
	fs := flag.NewFlagSet("new", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	service := fs.String("service", "", "service or system name")
	owner := fs.String("owner", "", "owning team")
	review := fs.String("review-date", "", "review date in YYYY-MM-DD")
	out := fs.String("out", "", "new Markdown file")
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 0 {
		return 2
	}
	content, err := runbook.Render(args[0], runbook.Values{Service: *service, Owner: *owner, ReviewDate: *review})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if err = runbook.WriteNew(*out, content); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	fmt.Println(*out)
	return 0
}

func check(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "check requires at least one file")
		return 2
	}
	findings := 0
	for _, path := range args {
		got, err := runbook.Check(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
			return 2
		}
		for _, f := range got {
			fmt.Printf("%s:%d: %s\n", f.Path, f.Line, f.Message)
		}
		findings += len(got)
	}
	if findings > 0 {
		fmt.Printf("%d finding(s)\n", findings)
		return 1
	}
	fmt.Printf("checked %d file(s): no findings\n", len(args))
	return 0
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: runbk <list|new|check> [arguments]")
	fmt.Fprintln(os.Stderr, "types: "+strings.Join(runbook.Names(), ", "))
}
