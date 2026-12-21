package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	valid := `{"timestamp":"2026-09-10T20:30:00Z","severity":"INFO","message":"ok","resource":{"service.name":"api","service.version":"1","service.instance.id":"api-1","deployment.environment.name":"test"}}`
	var stdout, stderr bytes.Buffer
	if code := run(nil, strings.NewReader(valid), &stdout, &stderr); code != 0 {
		t.Fatalf("run() = %d, stderr = %q", code, stderr.String())
	}
	if stdout.String() != "validated 1 record(s)\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunRejectsInvalidInputAndArguments(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		want int
	}{
		{"invalid input", nil, 1},
		{"too many files", []string{"one", "two"}, 2},
		{"missing file", []string{"missing.ndjson"}, 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(test.args, strings.NewReader("{}"), &stdout, &stderr); got != test.want {
				t.Fatalf("run() = %d, want %d", got, test.want)
			}
		})
	}
}
