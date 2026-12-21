package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckJSONOutputAndExitStatus(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "valid.md")
	content := "# service operational runbook\n\nRunbook type: incident\nOwner: platform\nLast reviewed: 2026-10-16\n\n" +
		"## Current state\nKnown.\n## Roles\nAssigned.\n## Impact\nBounded.\n## Mitigation\nIn progress.\n" +
		"## Communication\nScheduled.\n## Handoff\nDocumented.\n## Closure\nVerified.\n"
	if err := os.WriteFile(valid, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	out := captureStdout(t, func() {
		if code := run([]string{"check", "--format", "json", valid}); code != 0 {
			t.Fatalf("exit code = %d", code)
		}
	})
	if !strings.Contains(out, `"findings":[]`) || !strings.Contains(out, `"valid":true`) {
		t.Fatalf("unexpected JSON: %s", out)
	}
}

func TestCheckRejectsUnknownFormat(t *testing.T) {
	if code := run([]string{"check", "--format", "xml", "runbook.md"}); code != 2 {
		t.Fatalf("exit code = %d", code)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()
	fn()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
