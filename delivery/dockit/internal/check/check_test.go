package check

import (
	"strings"
	"testing"
)

const pinned = "alpine:3.24@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func TestAcceptsHardenedMultiStageFile(t *testing.T) {
	input := "FROM " + pinned + " AS build\nRUN true\nFROM " + pinned + "\nUSER 10001:10001\nHEALTHCHECK CMD [\"/bin/true\"]\nENTRYPOINT [\"/app\"]\n"
	got, err := Reader(strings.NewReader(input))
	if err != nil || len(got) != 0 {
		t.Fatalf("Reader() = %#v, %v", got, err)
	}
}

func TestReportsUnsafeBoundaries(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"missing from", "RUN true\n", 1},
		{"mutable image and final controls", "FROM alpine:3.24\n", 4},
		{"root is not non-root", "FROM " + pinned + "\nUSER root\nHEALTHCHECK CMD true\nCMD [\"true\"]\n", 1},
		{"add rejected", "FROM " + pinned + "\nADD . /app\nUSER 1\nHEALTHCHECK CMD true\nCMD [\"true\"]\n", 1},
		{"disabled healthcheck", "FROM " + pinned + "\nUSER 1\nHEALTHCHECK NONE\nCMD [\"true\"]\n", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Reader(strings.NewReader(tt.input))
			if err != nil || len(got) != tt.want {
				t.Fatalf("Reader() findings = %#v, err = %v, want %d", got, err, tt.want)
			}
		})
	}
}
