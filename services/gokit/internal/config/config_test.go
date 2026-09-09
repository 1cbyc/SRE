package config

import (
	"strings"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("GOKIT_DATABASE_URL", "postgresql://user:pass@localhost/db")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ListenAddress != "127.0.0.1:8080" || cfg.TelemetryEnabled {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadRejectsInvalidBoundaries(t *testing.T) {
	t.Setenv("GOKIT_DATABASE_URL", "https://example.com/db")
	t.Setenv("GOKIT_LISTEN_ADDRESS", "8080")
	t.Setenv("GOKIT_TELEMETRY_ENABLED", "true")
	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil")
	}
	message := err.Error()
	for _, expected := range []string{"DATABASE_URL", "LISTEN_ADDRESS", "OTLP_ENDPOINT"} {
		if !strings.Contains(message, expected) {
			t.Errorf("error %q does not contain %q", message, expected)
		}
	}
}
