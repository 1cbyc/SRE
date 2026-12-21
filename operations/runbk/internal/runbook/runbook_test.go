package runbook

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEveryTemplateRendersAndChecks(t *testing.T) {
	for _, name := range Names() {
		t.Run(name, func(t *testing.T) {
			data, err := Render(name, Values{"orders", "platform", "2026-12-01"})
			if err != nil {
				t.Fatal(err)
			}
			findings, err := inspect(name+".md", strings.NewReader(string(data)))
			if err != nil {
				t.Fatal(err)
			}
			if len(findings) != 0 {
				t.Fatalf("findings: %+v", findings)
			}
		})
	}
}

func TestRenderRejectsInvalidBoundaryValues(t *testing.T) {
	tests := []Values{{"", "team", "2026-12-01"}, {"svc\n# injected", "team", "2026-12-01"}, {"svc", "", "2026-12-01"}, {"svc", "team", "tomorrow"}, {"{{SERVICE}}", "team", "2026-12-01"}, {strings.Repeat("s", maxValueLength+1), "team", "2026-12-01"}}
	for _, values := range tests {
		if _, err := Render("incident", values); err == nil {
			t.Errorf("Render(%+v) succeeded", values)
		}
	}
	if _, err := Render("other", Values{"svc", "team", "2026-12-01"}); err == nil {
		t.Error("unknown type succeeded")
	}
}

func TestCheckIgnoresFencedExamples(t *testing.T) {
	data, err := Render("incident", Values{"orders", "platform", "2026-12-01"})
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, []byte("\n```markdown\nRunbook type: other\nOwner: example\n## Impact\n```not a closing fence\n{{FIELD}}\n```\n")...)
	findings, err := inspect("example.md", strings.NewReader(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Fatalf("fenced example produced findings: %+v", findings)
	}
}

func TestCheckRejectsDuplicateRunbookType(t *testing.T) {
	data, err := Render("incident", Values{"orders", "platform", "2026-12-01"})
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, []byte("\nRunbook type: incident\n")...)
	findings, err := inspect("duplicate.md", strings.NewReader(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].Message != "duplicate metadata: Runbook type" {
		t.Fatalf("findings: %+v", findings)
	}
}

func TestCheckReportsUnresolvedMissingDuplicateAndEmpty(t *testing.T) {
	doc := "# {{SERVICE}}\n\nRunbook type: deployment\nOwner: team\nLast reviewed: 2026-12-01\n\n## Context\n## Context\nduplicate\n"
	findings, err := inspect("bad.md", strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"unresolved placeholder", "duplicate section: Context", "missing section: Preconditions"}
	for _, needle := range want {
		found := false
		for _, finding := range findings {
			if strings.Contains(finding.Message, needle) {
				found = true
			}
		}
		if !found {
			t.Errorf("missing %q in %+v", needle, findings)
		}
	}
}

func TestCheckRejectsInvalidReviewDate(t *testing.T) {
	data, err := Render("incident", Values{"orders", "platform", "2026-12-01"})
	if err != nil {
		t.Fatal(err)
	}
	data = []byte(strings.Replace(string(data), "Last reviewed: 2026-12-01", "Last reviewed: next week", 1))
	findings, err := inspect("bad-date.md", strings.NewReader(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || !strings.Contains(findings[0].Message, "invalid Last reviewed") {
		t.Fatalf("findings: %+v", findings)
	}
}

func TestWriteNewDoesNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runbook.md")
	if err := os.WriteFile(path, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteNew(path, []byte("replace")); err == nil {
		t.Fatal("overwrite succeeded")
	}
	got, _ := os.ReadFile(path)
	if string(got) != "keep" {
		t.Fatalf("content changed: %q", got)
	}
}

func TestCheckRejectsSymlinkAndLargeInput(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.md")
	if err := os.WriteFile(target, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.md")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if _, err := Check(link); err == nil {
		t.Error("symlink accepted")
	}
	large := filepath.Join(dir, "large.md")
	if err := os.WriteFile(large, make([]byte, maxSize+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Check(large); err == nil {
		t.Error("large input accepted")
	}
}
