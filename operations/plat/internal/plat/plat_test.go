package plat

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlanDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	if err := Run([]string{"plan", "-name", "svc", "-stack", "go", "-dir", dir}, &out, &out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, manifestName)); !os.IsNotExist(err) {
		t.Fatalf("plan wrote a file: %v", err)
	}
	if !strings.Contains(out.String(), "create: platform.json") {
		t.Fatalf("unexpected plan: %s", out.String())
	}
}

func TestInitAndCheckMinimalProject(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	if err := Run([]string{"init", "-name", "svc", "-stack", "python", "-capabilities", "", "-dir", dir}, &out, &out); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".github/workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".github/workflows/ci.yml"), []byte("name: ci\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"check", "-dir", dir}, &out, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "uses 2 pinned assets") {
		t.Fatal(out.String())
	}
}

func TestInitRefusesOverwriteAndRollsBack(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, manifestName), []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := Run([]string{"init", "-name", "svc", "-stack", "go", "-dir", dir}, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "PLATFORM.md")); !os.IsNotExist(err) {
		t.Fatalf("partial file remained: %v", err)
	}
}

func TestBoundaryValidation(t *testing.T) {
	tests := [][]string{
		{"plan", "-name", "../bad", "-stack", "go"},
		{"plan", "-name", "svc", "-stack", "rust"},
		{"plan", "-name", "svc", "-stack", "go", "-capabilities", "magic"},
		{"plan", "-name", "svc", "-stack", "go", "-capabilities", "api,api"},
	}
	for _, args := range tests {
		if err := Run(args, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
			t.Errorf("Run(%v) succeeded", args)
		}
	}
}

func TestCheckRejectsTamperAndMissingEvidence(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	if err := Run([]string{"init", "-name", "svc", "-stack", "typescript", "-capabilities", "security", "-dir", dir}, &out, &out); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".github/workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := Run([]string{"check", "-dir", dir}, &out, &out)
	if err == nil || !strings.Contains(out.String(), "security evidence") {
		t.Fatalf("expected missing evidence: %v %s", err, out.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, manifestName))
	if err != nil {
		t.Fatal(err)
	}
	data = bytes.Replace(data, []byte(`"schema": 1`), []byte(`"schema": 2`), 1)
	if err := os.WriteFile(filepath.Join(dir, manifestName), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"check", "-dir", dir}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "unsupported schema") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCheckRejectsUnknownField(t *testing.T) {
	dir := t.TempDir()
	data := []byte(`{"schema":1,"project":"svc","stack":"go","capabilities":[],"assets":[],"extra":true}`)
	if err := os.WriteFile(filepath.Join(dir, manifestName), data, 0o600); err != nil {
		t.Fatal(err)
	}
	err := Run([]string{"check", "-dir", dir}, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCheckRejectsManifestSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "outside.json")
	if err := os.WriteFile(target, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, manifestName)); err != nil {
		t.Fatal(err)
	}
	err := Run([]string{"check", "-dir", dir}, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "regular file") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpdatePreviewsThenMigratesManifest(t *testing.T) {
	dir := t.TempDir()
	manifest, err := buildManifest("svc", "go", "api,security")
	if err != nil {
		t.Fatal(err)
	}
	for i := range manifest.Assets {
		manifest.Assets[i].Commit = strings.Repeat(string(rune('a'+i)), 40)
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, manifestName)
	if err := os.WriteFile(path, append(data, '\n'), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := Run([]string{"update", "-dir", dir}, &out, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "review: rerun with -write") {
		t.Fatalf("unexpected preview: %s", out.String())
	}
	unchanged, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(unchanged, append(data, '\n')) {
		t.Fatalf("preview changed manifest: %v", err)
	}

	out.Reset()
	if err := Run([]string{"update", "-write", "-dir", dir}, &out, &out); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("mode changed to %o", info.Mode().Perm())
	}
	updated, _, err := readManifest(path)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := buildManifest("svc", "go", "api,security")
	if !equalRefs(updated.Assets, want.Assets) {
		t.Fatal("manifest did not adopt current references")
	}
}

func TestUpdateRejectsUntrustedManifestShape(t *testing.T) {
	dir := t.TempDir()
	manifest, err := buildManifest("svc", "python", "")
	if err != nil {
		t.Fatal(err)
	}
	manifest.Assets[0].URL = "https://example.invalid/repository"
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, manifestName), data, 0o600); err != nil {
		t.Fatal(err)
	}
	err = Run([]string{"update", "-write", "-dir", dir}, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "names and URLs") {
		t.Fatalf("unexpected error: %v", err)
	}
}
