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
