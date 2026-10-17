package plat

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const manifestName = "platform.json"

type Manifest struct {
	Schema       int      `json:"schema"`
	Project      string   `json:"project"`
	Stack        string   `json:"stack"`
	Capabilities []string `json:"capabilities"`
	Assets       []Ref    `json:"assets"`
}

type Ref struct {
	Name   string `json:"name"`
	Commit string `json:"commit"`
	URL    string `json:"url"`
}

var projectPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,62}$`)

func Run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: plat <plan|init|check|update> [options]")
	}
	switch args[0] {
	case "plan", "init":
		return planOrInit(args[0], args[1:], stdout, stderr)
	case "check":
		return checkCommand(args[1:], stdout, stderr)
	case "update":
		return updateCommand(args[1:], stdout, stderr)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func planOrInit(command string, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(stderr)
	stack := fs.String("stack", "", "go, python, or typescript")
	name := fs.String("name", "", "project name")
	dir := fs.String("dir", ".", "target directory")
	capabilities := fs.String("capabilities", "api,containers,database,observability,operations,security", "comma-separated capabilities")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	m, err := buildManifest(*name, *stack, *capabilities)
	if err != nil {
		return err
	}
	files, err := render(m)
	if err != nil {
		return err
	}
	if command == "plan" {
		fmt.Fprintf(stdout, "target: %s\n", filepath.Clean(*dir))
		for _, file := range sortedKeys(files) {
			fmt.Fprintf(stdout, "create: %s\n", file)
		}
		fmt.Fprintln(stdout, "review: each upstream file before copying it into the project")
		return nil
	}
	return writeExclusive(*dir, files, stdout)
}

func buildManifest(name, stack, capabilities string) (Manifest, error) {
	if !projectPattern.MatchString(name) {
		return Manifest{}, errors.New("name must start with a lowercase letter and contain 2 to 63 lowercase letters, digits, or hyphens")
	}
	base, ok := stackAsset[stack]
	if !ok {
		return Manifest{}, errors.New("stack must be go, python, or typescript")
	}
	wanted := map[string]bool{base: true, "cikit": true}
	var caps []string
	seen := map[string]bool{}
	if capabilities != "" {
		for _, cap := range strings.Split(capabilities, ",") {
			if seen[cap] {
				return Manifest{}, fmt.Errorf("duplicate capability %q", cap)
			}
			assets, ok := capabilityAssets[cap]
			if !ok {
				return Manifest{}, fmt.Errorf("unknown capability %q", cap)
			}
			seen[cap], caps = true, append(caps, cap)
			for _, name := range assets {
				wanted[name] = true
			}
		}
	}
	sort.Strings(caps)
	var names []string
	for name := range wanted {
		names = append(names, name)
	}
	sort.Strings(names)
	refs := make([]Ref, 0, len(names))
	for _, name := range names {
		a := catalog[name]
		refs = append(refs, Ref{Name: name, Commit: a.Commit, URL: "https://github.com/1cbyc/" + name})
	}
	return Manifest{Schema: 1, Project: name, Stack: stack, Capabilities: caps, Assets: refs}, nil
}

func render(m Manifest) (map[string][]byte, error) {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')
	var doc bytes.Buffer
	fmt.Fprintf(&doc, "# Platform adoption for %s\n\n", m.Project)
	fmt.Fprintln(&doc, "This file exposes the source assets and the review required before adoption. Copy only the parts the project needs. Do not run upstream commands without reviewing them.")
	fmt.Fprintln(&doc)
	fmt.Fprintln(&doc, "## Selected assets")
	fmt.Fprintln(&doc)
	for _, ref := range m.Assets {
		fmt.Fprintf(&doc, "- `%s` at `%s`: %s\n", ref.Name, ref.Commit, catalog[ref.Name].Purpose)
	}
	fmt.Fprintln(&doc)
	fmt.Fprintln(&doc, "## Adoption checks")
	fmt.Fprintln(&doc)
	fmt.Fprintln(&doc, "- [ ] Compare the chosen service foundation with the project requirements.")
	fmt.Fprintln(&doc, "- [ ] Inspect every copied file and retain its license and attribution where required.")
	fmt.Fprintln(&doc, "- [ ] Record deliberate deviations from the referenced commit.")
	fmt.Fprintln(&doc, "- [ ] Run the project's format, lint, type, test, build, and security gates.")
	fmt.Fprintln(&doc, "- [ ] Test rollback and failure behavior for enabled operational capabilities.")
	return map[string][]byte{manifestName: data, "PLATFORM.md": doc.Bytes()}, nil
}

func sortedKeys(files map[string][]byte) []string {
	keys := make([]string, 0, len(files))
	for k := range files {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func writeExclusive(dir string, files map[string][]byte, stdout io.Writer) error {
	clean, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(clean, 0o755); err != nil {
		return fmt.Errorf("create target: %w", err)
	}
	var created []string
	rollback := func() {
		for _, path := range created {
			_ = os.Remove(path)
		}
	}
	for _, name := range sortedKeys(files) {
		path := filepath.Join(clean, name)
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			rollback()
			return fmt.Errorf("refusing to overwrite %s: %w", name, err)
		}
		created = append(created, path)
		if _, err = file.Write(files[name]); err == nil {
			err = file.Sync()
		}
		closeErr := file.Close()
		if err == nil {
			err = closeErr
		}
		if err != nil {
			rollback()
			return fmt.Errorf("write %s: %w", name, err)
		}
	}
	for _, name := range sortedKeys(files) {
		fmt.Fprintf(stdout, "created: %s\n", filepath.Join(clean, name))
	}
	return nil
}
