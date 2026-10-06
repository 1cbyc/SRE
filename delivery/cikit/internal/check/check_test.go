package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const valid = `name: test
on:
  workflow_call:
permissions:
  contents: read
jobs:
  test:
    runs-on: ubuntu-24.04
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1
        with:
          persist-credentials: false
      - run: make ci
`

func TestValidWorkflow(t *testing.T) {
	findings, err := Source([]byte(valid))
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Fatalf("unexpected findings: %+v", findings)
	}
}

func TestRejectsUnexpectedRunnerAndJobCapabilities(t *testing.T) {
	source := strings.Replace(valid, "runs-on: ubuntu-24.04", "runs-on: self-hosted\n    environment: production\n    services: {}\n    continue-on-error: true", 1)
	findings, err := Source([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"ubuntu-24.04", "environment", "services", "continue-on-error"} {
		if !contains(findings, fragment) {
			t.Errorf("missing %q: %+v", fragment, findings)
		}
	}
}

func TestRejectsDuplicateKeysAndAliases(t *testing.T) {
	if _, err := Source([]byte(valid + "permissions:\n  contents: read\n")); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("expected duplicate-key error, got %v", err)
	}
	alias := "name: &label test\non:\n  workflow_call:\npermissions:\n  contents: read\njobs:\n  test:\n    name: *label\n    runs-on: ubuntu-24.04\n    timeout-minutes: 10\n    steps: []\n"
	if _, err := Source([]byte(alias)); err == nil || !strings.Contains(err.Error(), "aliases") {
		t.Fatalf("expected alias error, got %v", err)
	}
}

func TestFileRejectsSymlinkAndOversizedInput(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "workflow.yml")
	if err := os.WriteFile(target, []byte(valid), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.yml")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if _, err := File(link); err == nil || !strings.Contains(err.Error(), "regular file") {
		t.Fatalf("expected symlink rejection, got %v", err)
	}
	large := filepath.Join(dir, "large.yml")
	if err := os.WriteFile(large, make([]byte, maxWorkflowSize+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := File(large); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("expected size rejection, got %v", err)
	}
}

func TestRejectsUnsafeBoundaries(t *testing.T) {
	source := strings.NewReplacer(
		"workflow_call:", "push:\n  workflow_call:",
		"contents: read", "contents: write",
		"timeout-minutes: 10", "name: missing timeout",
		"@3d3c42e5aac5ba805825da76410c181273ba90b1", "@v7",
		"persist-credentials: false", "persist-credentials: true",
		"make ci", "echo ${{ inputs.command }}",
	).Replace(valid)
	findings, err := Source([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"only the workflow_call", "contents: read", "timeout-minutes", "full lowercase commit SHA", "persist-credentials", "must not interpolate"}
	for _, fragment := range want {
		if !contains(findings, fragment) {
			t.Errorf("missing finding containing %q: %+v", fragment, findings)
		}
	}
}

func TestRejectsInvalidYAML(t *testing.T) {
	if _, err := Source([]byte("jobs: [")); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestRejectsUnboundedTimeout(t *testing.T) {
	source := strings.Replace(valid, "timeout-minutes: 10", "timeout-minutes: 31", 1)
	findings, err := Source([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if !contains(findings, "1 through 30") {
		t.Fatalf("missing bounded timeout finding: %+v", findings)
	}
}

func TestRejectsMutableContainerAction(t *testing.T) {
	source := strings.Replace(valid, "actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1", "docker://alpine:3.23", 1)
	findings, err := Source([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if !contains(findings, "sha256 digest") {
		t.Fatalf("missing container digest finding: %+v", findings)
	}
}

func TestRejectsMissingJobs(t *testing.T) {
	findings, err := Source([]byte("on:\n  workflow_call:\npermissions:\n  contents: read\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !contains(findings, "at least one job") {
		t.Fatalf("missing jobs finding: %+v", findings)
	}
}

func TestFileReportsReadFailure(t *testing.T) {
	_, err := File(filepath.Join(t.TempDir(), "missing.yml"))
	if !os.IsNotExist(err) {
		t.Fatalf("expected missing file error, got %v", err)
	}
}

func contains(findings []Finding, fragment string) bool {
	for _, finding := range findings {
		if strings.Contains(finding.Message, fragment) {
			return true
		}
	}
	return false
}
