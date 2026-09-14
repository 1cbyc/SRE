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
	"sort"
)

var evidence = map[string][]string{
	"api": {"openapi.yaml", "openapi.yml"}, "containers": {"Dockerfile"},
	"database": {"migrations"}, "observability": {"docs/observability.md"},
	"operations": {"RUNBOOK.md", "docs/runbook.md"}, "security": {"SECURITY.md"},
}

func checkCommand(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", ".", "project directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	manifestPath := filepath.Join(*dir, manifestName)
	manifestInfo, err := os.Lstat(manifestPath)
	if err != nil {
		return fmt.Errorf("inspect manifest: %w", err)
	}
	if !manifestInfo.Mode().IsRegular() {
		return errors.New("manifest must be a regular file")
	}
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("read manifest: %w", err)
	}
	if len(data) > 1<<20 {
		return errors.New("manifest exceeds 1 MiB")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		return fmt.Errorf("decode manifest: %w", err)
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		return errors.New("manifest must contain one JSON value")
	}
	if m.Schema != 1 {
		return fmt.Errorf("unsupported schema %d", m.Schema)
	}
	want, err := buildManifest(m.Project, m.Stack, joinCapabilities(m.Capabilities))
	if err != nil {
		return err
	}
	if !equalStrings(m.Capabilities, want.Capabilities) {
		return errors.New("capabilities must be unique and sorted")
	}
	if !equalRefs(m.Assets, want.Assets) {
		return errors.New("asset references do not match the catalog for this selection")
	}
	var missing []string
	if !hasEvidence(filepath.Join(*dir, "PLATFORM.md")) {
		missing = append(missing, "PLATFORM.md")
	}
	if !hasEvidence(filepath.Join(*dir, ".github/workflows")) {
		missing = append(missing, ".github/workflows")
	}
	for _, cap := range m.Capabilities {
		found := false
		for _, candidate := range evidence[cap] {
			if hasEvidence(filepath.Join(*dir, candidate)) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, cap+" evidence (one of: "+joinCapabilities(evidence[cap])+")")
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		for _, item := range missing {
			fmt.Fprintln(stdout, "missing:", item)
		}
		return errors.New("project does not satisfy its platform manifest")
	}
	fmt.Fprintf(stdout, "ok: %s uses %d pinned assets\n", m.Project, len(m.Assets))
	return nil
}

func hasEvidence(path string) bool {
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	if !info.IsDir() {
		return info.Mode().IsRegular() && info.Size() > 0
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if entry.Type().IsRegular() {
			child, statErr := entry.Info()
			if statErr == nil && child.Size() > 0 {
				return true
			}
		}
	}
	return false
}

func joinCapabilities(values []string) string {
	var out string
	for i, v := range values {
		if i > 0 {
			out += ","
		}
		out += v
	}
	return out
}
func equalRefs(a, b []Ref) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
