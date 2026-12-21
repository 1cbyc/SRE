package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/1cbyc/SRE/operations/runbk/internal/runbook"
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
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	format := fs.String("format", "text", "output format: text or json")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	paths := fs.Args()
	if len(paths) == 0 {
		fmt.Fprintln(os.Stderr, "check requires at least one file")
		return 2
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintln(os.Stderr, "format must be text or json")
		return 2
	}
	findings := 0
	all := []runbook.Finding{}
	for _, path := range paths {
		got, err := runbook.Check(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
			return 2
		}
		if *format == "text" {
			for _, f := range got {
				fmt.Printf("%s:%d: %s\n", f.Path, f.Line, f.Message)
			}
		}
		all = append(all, got...)
		findings += len(got)
	}
	if *format == "json" {
		result := struct {
			Files    int               `json:"files"`
			Findings []runbook.Finding `json:"findings"`
			Valid    bool              `json:"valid"`
		}{len(paths), all, findings == 0}
		if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
			fmt.Fprintln(os.Stderr, "write JSON:", err)
			return 2
		}
	}
	if findings > 0 {
		if *format == "text" {
			fmt.Printf("%d finding(s)\n", findings)
		}
		return 1
	}
	if *format == "text" {
		fmt.Printf("checked %d file(s): no findings\n", len(paths))
	}
	return 0
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: runbk <list|new|check> [arguments]")
	fmt.Fprintln(os.Stderr, "types: "+strings.Join(runbook.Names(), ", "))
}
