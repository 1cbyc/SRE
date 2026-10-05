package httpapi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type checkerFunc func(context.Context) error

func (f checkerFunc) Ping(ctx context.Context) error { return f(ctx) }

func TestHealthAndRequestID(t *testing.T) {
	handler := New(checkerFunc(func(context.Context) error { return nil }), slog.New(slog.NewJSONHandler(io.Discard, nil)), time.Second, nil)
	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	req.Header.Set(requestIDHeader, "caller-123")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	if response.Code != http.StatusOK || response.Header().Get(requestIDHeader) != "caller-123" {
		t.Fatalf("status = %d, request ID = %q", response.Code, response.Header().Get(requestIDHeader))
	}
}

func TestInvalidRequestIDIsReplaced(t *testing.T) {
	handler := New(checkerFunc(func(context.Context) error { return nil }), slog.Default(), time.Second, nil)
	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	req.Header.Set(requestIDHeader, "bad value\n")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	requestID := response.Header().Get(requestIDHeader)
	if requestID == "bad value" || len(requestID) != 32 {
		t.Fatalf("replacement request ID = %q", requestID)
	}
}

func TestReadinessFailureIsStable(t *testing.T) {
	handler := New(checkerFunc(func(context.Context) error { return errors.New("database unavailable") }), slog.Default(), time.Second, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if response.Code != http.StatusServiceUnavailable || !strings.Contains(response.Body.String(), `"code":"not_ready"`) || strings.Contains(response.Body.String(), "database unavailable") {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
}

func TestUnknownRouteHasStableError(t *testing.T) {
	handler := New(checkerFunc(func(context.Context) error { return nil }), slog.Default(), time.Second, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/missing", nil))
	if response.Code != http.StatusNotFound || !strings.Contains(response.Body.String(), `"code":"not_found"`) {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
}
