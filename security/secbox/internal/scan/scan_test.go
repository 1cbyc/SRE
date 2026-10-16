package scan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepositoryClean(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".github/workflows/ci.yml", "name: ci\npermissions: read-all\njobs:\n  check:\n    timeout-minutes: 10\n    steps:\n      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1\n        with:\n          persist-credentials: false\n      - run: go test ./...\n")
	write(t, root, "Dockerfile", "FROM example.invalid/base@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\nUSER 10001:10001\n")
	report, err := Repository(root, ".secbox.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Findings) != 0 {
		t.Fatalf("findings = %#v", report.Findings)
	}
}

func TestRepositoryFindsPolicyFailures(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".github/workflows/ci.yml", "permissions: write-all\njobs:\n  check:\n    steps:\n      - uses: actions/checkout@v4\n      - run: echo '${{ github.event.issue.title }}'\n")
	write(t, root, "Dockerfile", "FROM alpine:latest\nUSER root\n")
	write(t, root, "deploy.sh", "exit 0\n")
	write(t, root, ".env.production", "TOKEN=example\n")
	report, err := Repository(root, ".secbox.json")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"actions/write-all", "actions/job-timeout", "actions/unpinned-use", "actions/checkout-credentials", "actions/untrusted-interpolation", "docker/mutable-base", "docker/nonroot-user", "repo/sensitive-file", "repo/shell-file"}
	for _, rule := range want {
		if !hasRule(report, rule) {
			t.Errorf("missing rule %s in %#v", rule, report.Findings)
		}
	}
}

func TestRunBlockInterpolation(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".github/workflows/ci.yaml", "permissions: {}\njobs:\n  check:\n    timeout-minutes: 5\n    steps:\n      - run: |\n          printf '%s' '${{ github.event.pull_request.title }}'\n")
	report, err := Repository(root, ".secbox.json")
	if err != nil {
		t.Fatal(err)
	}
	if !hasRule(report, "actions/untrusted-interpolation") {
		t.Fatal("missing interpolation finding")
	}
}

func TestLocalAndDockerActionsAreAccepted(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".github/workflows/ci.yml", "permissions: {}\njobs:\n  check:\n    timeout-minutes: 5\n    steps:\n      - uses: ./local\n      - uses: docker://alpine@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\n")
	report, err := Repository(root, ".secbox.json")
	if err != nil {
		t.Fatal(err)
	}
	if hasRule(report, "actions/unpinned-use") {
		t.Fatal(report.Findings)
	}
}

func TestReusableWorkflowMustBePinnedWithoutJobTimeout(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".github/workflows/ci.yml", "permissions: {}\njobs:\n  shared:\n    uses: example/repository/.github/workflows/ci.yml@main\n")
	report, err := Repository(root, ".secbox.json")
	if err != nil {
		t.Fatal(err)
	}
	if !hasRule(report, "actions/unpinned-use") {
		t.Fatal("missing reusable workflow pinning finding")
	}
	if hasRule(report, "actions/job-timeout") {
		t.Fatal("reusable workflow caller cannot declare timeout-minutes")
	}
}

func TestFinalDockerStageMustBeNonRoot(t *testing.T) {
	root := t.TempDir()
	digest := "@sha256:" + strings.Repeat("a", 64)
	write(t, root, "Dockerfile.build", "FROM builder.invalid/go"+digest+"\nUSER 1000\nFROM runtime.invalid/base"+digest+"\n")
	report, err := Repository(root, ".secbox.json")
	if err != nil {
		t.Fatal(err)
	}
	if !hasRule(report, "docker/nonroot-user") {
		t.Fatal("missing final-stage finding")
	}
}

func TestIgnoreIsNarrowByRuleAndPath(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".env.example", "SAFE=example\n")
	write(t, root, "task.sh", "exit 0\n")
	write(t, root, ".secbox.json", `{"ignore":{"repo/sensitive-file":[".env.example"]}}`)
	report, err := Repository(root, ".secbox.json")
	if err != nil {
		t.Fatal(err)
	}
	if hasRule(report, "repo/sensitive-file") {
		t.Fatal(report.Findings)
	}
	if !hasRule(report, "repo/shell-file") {
		t.Fatal("rule-scoped ignore suppressed another rule")
	}
}

func TestExcludedDirectory(t *testing.T) {
	root := t.TempDir()
	write(t, root, "fixtures/bad.sh", "exit 0\n")
	write(t, root, ".secbox.json", `{"exclude":["fixtures/**"]}`)
	report, err := Repository(root, ".secbox.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Findings) != 0 {
		t.Fatal(report.Findings)
	}
}

func TestDefaultDirectoriesAndSymlinksAreSkipped(t *testing.T) {
	root := t.TempDir()
	write(t, root, "vendor/bad.sh", "exit 0\n")
	outside := filepath.Join(t.TempDir(), "secret.key")
	write(t, filepath.Dir(outside), filepath.Base(outside), "not-a-key")
	if err := os.Symlink(outside, filepath.Join(root, "linked.key")); err != nil {
		t.Fatal(err)
	}
	report, err := Repository(root, ".secbox.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Findings) != 0 {
		t.Fatal(report.Findings)
	}
}

func TestInvalidConfiguration(t *testing.T) {
	tests := map[string]string{
		"unknown field":   `{"extra":true}`,
		"unknown rule":    `{"ignore":{"missing/rule":["x"]}}`,
		"invalid pattern": `{"exclude":["["]}`,
		"trailing value":  `{} {}`,
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			write(t, root, ".secbox.json", body)
			if _, err := Repository(root, ".secbox.json"); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestSensitiveContentFindsExactFormatsWithoutLeakingValues(t *testing.T) {
	root := t.TempDir()
	awsKey := "AKIA" + "ABCDEFGHIJKLMNOP"
	githubToken := "ghp" + "_abcdefghijklmnopqrstuvwxyz0123456789"
	privateKey := "-----BEGIN " + "PRIVATE KEY-----"
	write(t, root, "config.txt", "key="+awsKey+"\ntoken="+githubToken+"\n"+privateKey+"\n")
	report, err := Repository(root, ".secbox.json")
	if err != nil {
		t.Fatal(err)
	}
	if !hasRule(report, "repo/credential-content") || !hasRule(report, "repo/private-key-content") {
		t.Fatalf("findings = %#v", report.Findings)
	}
	for _, finding := range report.Findings {
		if strings.Contains(finding.Message, awsKey) || strings.Contains(finding.Message, githubToken) {
			t.Fatalf("finding leaks credential: %#v", finding)
		}
	}
}

func TestMalformedWorkflowFailsClosed(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".github/workflows/ci.yml", "jobs: [\n")
	if _, err := Repository(root, ".secbox.json"); err == nil {
		t.Fatal("malformed workflow accepted")
	}
}

func TestRenderFormats(t *testing.T) {
	report := Report{Version: version, Findings: []Finding{{Rule: "repo/shell-file", Level: "error", Path: "bad.sh", Line: 1, Message: "bad"}}}
	for _, format := range []string{"json", "sarif"} {
		data, err := Render(report, format)
		if err != nil {
			t.Fatal(err)
		}
		var value map[string]any
		if err := json.Unmarshal(data, &value); err != nil {
			t.Fatalf("%s: %v", format, err)
		}
	}
	text, err := Render(report, "text")
	if err != nil || !strings.Contains(string(text), "bad.sh:1") {
		t.Fatalf("text = %q, %v", text, err)
	}
	if _, err := Render(report, "xml"); err == nil {
		t.Fatal("expected unknown format error")
	}
}

func TestMissingAndNonDirectoryRootsFail(t *testing.T) {
	if _, err := Repository(filepath.Join(t.TempDir(), "missing"), ".secbox.json"); err == nil {
		t.Fatal("missing root accepted")
	}
	root := t.TempDir()
	write(t, root, "file", "data")
	if _, err := Repository(filepath.Join(root, "file"), ".secbox.json"); err == nil {
		t.Fatal("file root accepted")
	}
}

func write(t *testing.T, root, name, body string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}
func hasRule(report Report, rule string) bool {
	for _, f := range report.Findings {
		if f.Rule == rule {
			return true
		}
	}
	return false
}
