package catalog

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/1cbyc/SRE/services/gokit/auth"
	"github.com/1cbyc/SRE/services/gokit/internal/httpapi"
)

type tokens map[string]auth.Principal

type nilChecker struct{}

func (nilChecker) Ping(context.Context) error { return nil }

func testLogger() *slog.Logger { return slog.New(slog.NewJSONHandler(io.Discard, nil)) }

func (values tokens) Authenticate(_ context.Context, token string) (auth.Principal, error) {
	principal, ok := values[token]
	if !ok {
		return auth.Principal{}, auth.ErrRejected
	}
	return principal, nil
}

func TestProtectedCatalogConsumer(t *testing.T) {
	authenticator := tokens{
		"reader": {Subject: "user-1", Scopes: map[string]struct{}{"catalog:read": {}}},
		"viewer": {Subject: "user-2", Scopes: map[string]struct{}{}},
	}
	tests := []struct {
		name       string
		token      string
		wantStatus int
		wantBody   string
	}{
		{name: "reader", token: "reader", wantStatus: http.StatusOK, wantBody: `"example-1"`},
		{name: "wrong scope", token: "viewer", wantStatus: http.StatusForbidden, wantBody: `"forbidden"`},
		{name: "unknown token", token: "unknown", wantStatus: http.StatusUnauthorized, wantBody: `"unauthenticated"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := httpapi.New(nilChecker{}, testLogger(), 0, Handler(authenticator, httpapi.WriteError))
			request := httptest.NewRequest(http.MethodGet, "/api/items", nil)
			request.Header.Set("Authorization", "Bearer "+test.token)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != test.wantStatus || !strings.Contains(response.Body.String(), test.wantBody) {
				t.Fatalf("response = %d %s", response.Code, response.Body.String())
			}
			if response.Header().Get("X-Request-ID") == "" {
				t.Fatal("missing request ID")
			}
		})
	}
}
