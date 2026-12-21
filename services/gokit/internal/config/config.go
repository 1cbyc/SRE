package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ServiceName      string
	Environment      string
	ListenAddress    string
	DatabaseURL      string
	LogLevel         string
	StartupTimeout   time.Duration
	ShutdownTimeout  time.Duration
	ReadinessTimeout time.Duration
	TelemetryEnabled bool
	OTLPEndpoint     string
}

func Load() (Config, error) {
	cfg := Config{
		ServiceName:      env("GOKIT_SERVICE_NAME", "gokit"),
		Environment:      env("GOKIT_ENVIRONMENT", "development"),
		ListenAddress:    env("GOKIT_LISTEN_ADDRESS", "127.0.0.1:8080"),
		DatabaseURL:      os.Getenv("GOKIT_DATABASE_URL"),
		LogLevel:         env("GOKIT_LOG_LEVEL", "info"),
		StartupTimeout:   10 * time.Second,
		ShutdownTimeout:  10 * time.Second,
		ReadinessTimeout: time.Second,
		TelemetryEnabled: false,
		OTLPEndpoint:     os.Getenv("GOKIT_OTLP_ENDPOINT"),
	}
	var err error
	if cfg.StartupTimeout, err = duration("GOKIT_STARTUP_TIMEOUT", cfg.StartupTimeout); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout, err = duration("GOKIT_SHUTDOWN_TIMEOUT", cfg.ShutdownTimeout); err != nil {
		return Config{}, err
	}
	if cfg.ReadinessTimeout, err = duration("GOKIT_READINESS_TIMEOUT", cfg.ReadinessTimeout); err != nil {
		return Config{}, err
	}
	if cfg.TelemetryEnabled, err = boolean("GOKIT_TELEMETRY_ENABLED", false); err != nil {
		return Config{}, err
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	var errs []error
	if !validName(c.ServiceName) {
		errs = append(errs, errors.New("GOKIT_SERVICE_NAME must contain only letters, digits, dots, underscores, or hyphens"))
	}
	if c.Environment == "" {
		errs = append(errs, errors.New("GOKIT_ENVIRONMENT must not be empty"))
	}
	if _, _, err := net.SplitHostPort(c.ListenAddress); err != nil {
		errs = append(errs, fmt.Errorf("GOKIT_LISTEN_ADDRESS: %w", err))
	}
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("GOKIT_DATABASE_URL is required"))
	} else if u, err := url.Parse(c.DatabaseURL); err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
		errs = append(errs, errors.New("GOKIT_DATABASE_URL must be a PostgreSQL URL with a host"))
	}
	if c.LogLevel != "debug" && c.LogLevel != "info" && c.LogLevel != "warn" && c.LogLevel != "error" {
		errs = append(errs, errors.New("GOKIT_LOG_LEVEL must be debug, info, warn, or error"))
	}
	if c.StartupTimeout <= 0 || c.ShutdownTimeout <= 0 || c.ReadinessTimeout <= 0 {
		errs = append(errs, errors.New("timeouts must be positive"))
	}
	if c.TelemetryEnabled && c.OTLPEndpoint == "" {
		errs = append(errs, errors.New("GOKIT_OTLP_ENDPOINT is required when telemetry is enabled"))
	}
	return errors.Join(errs...)
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func duration(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return parsed, nil
}

func boolean(key string, fallback bool) (bool, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s: %w", key, err)
	}
	return parsed, nil
}

func validName(value string) bool {
	if value == "" || len(value) > 63 {
		return false
	}
	for _, r := range value {
		if !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') && !(r >= '0' && r <= '9') && !strings.ContainsRune("._-", r) {
			return false
		}
	}
	return true
}
