package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const pinned = "alpine:3.24@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func TestAcceptsHardenedMultiStageFile(t *testing.T) {
	input := "FROM " + pinned + " AS build\nRUN true\nFROM build AS artifacts\nFROM " + pinned + "\nCOPY --from=artifacts /app /app\nUSER 10001:10001\nHEALTHCHECK CMD [\"/bin/true\"]\nENTRYPOINT [\"/app\"]\n"
	got, err := Reader(strings.NewReader(input))
	if err != nil || len(got) != 0 {
		t.Fatalf("Reader() = %#v, %v", got, err)
	}
}

func TestReportsUnsafeBoundaries(t *testing.T) {
	tests := []struct{ name, input, message string }{
		{"missing from", "RUN true\n", "Dockerfile has no FROM instruction"},
		{"mutable image", "FROM alpine:3.24\nUSER 1:1\nHEALTHCHECK CMD [\"true\"]\nCMD [\"true\"]\n", "base image must use a literal sha256 digest"},
		{"variable image", "ARG BASE=alpine\nFROM ${BASE}\nUSER 1:1\nHEALTHCHECK CMD [\"true\"]\nCMD [\"true\"]\n", "base image must use a literal sha256 digest"},
		{"root user", "FROM " + pinned + "\nUSER 0:0\nHEALTHCHECK CMD [\"true\"]\nCMD [\"true\"]\n", "USER must be a literal non-zero numeric UID:GID"},
		{"scratch still needs user", "FROM scratch\nHEALTHCHECK CMD [\"true\"]\nCMD [\"true\"]\n", "final stage must select a literal non-zero numeric UID:GID"},
		{"variable user", "FROM " + pinned + "\nUSER $APP_USER\nHEALTHCHECK CMD [\"true\"]\nCMD [\"true\"]\n", "USER must be a literal non-zero numeric UID:GID"},
		{"add continuation", "FROM " + pinned + "\nADD \\\n  . /app\nUSER 1:1\nHEALTHCHECK CMD [\"true\"]\nCMD [\"true\"]\n", "use COPY for local build inputs"},
		{"shell healthcheck", "FROM " + pinned + "\nUSER 1:1\nHEALTHCHECK CMD wget localhost\nCMD [\"true\"]\n", "HEALTHCHECK must use exec-form CMD"},
		{"shell entrypoint", "FROM " + pinned + "\nUSER 1:1\nHEALTHCHECK CMD [\"true\"]\nENTRYPOINT run-app\n", "ENTRYPOINT must use exec form"},
		{"external copy", "FROM " + pinned + "\nCOPY --from=alpine:latest /bin/true /bin/true\nUSER 1:1\nHEALTHCHECK CMD [\"true\"]\nCMD [\"true\"]\n", "external COPY --from source must use a sha256 digest"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Reader(strings.NewReader(tt.input))
			if err != nil {
				t.Fatal(err)
			}
			for _, finding := range got {
				if finding.Message == tt.message {
					return
				}
			}
			t.Fatalf("Reader() findings = %#v, want %q", got, tt.message)
		})
	}
}

func TestReaderRejectsUnterminatedContinuation(t *testing.T) {
	_, err := Reader(strings.NewReader("FROM " + pinned + " \\\n"))
	if err == nil || !strings.Contains(err.Error(), "unterminated") {
		t.Fatalf("Reader() error = %v", err)
	}
}

func TestFileRejectsSymlinkAndOversizedInput(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "Dockerfile")
	if err := os.WriteFile(target, []byte("FROM scratch\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if _, err := File(link); err == nil || !strings.Contains(err.Error(), "regular file") {
		t.Fatalf("File(symlink) error = %v", err)
	}
	large := filepath.Join(dir, "large")
	if err := os.WriteFile(large, make([]byte, maxDockerfileSize+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := File(large); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("File(large) error = %v", err)
	}
}
