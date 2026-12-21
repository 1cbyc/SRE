package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type authenticatorFunc func(context.Context, string) (Principal, error)

func (f authenticatorFunc) Authenticate(ctx context.Context, credential string) (Principal, error) {
	return f(ctx, credential)
}

func TestRequire(t *testing.T) {
	tests := []struct {
		name       string
		headers    []string
		principal  Principal
		authErr    error
		wantStatus int
		wantCalled bool
	}{
		{name: "accepted", headers: []string{"Bearer valid"}, principal: Principal{Subject: "user-1", Scopes: map[string]struct{}{"catalog:read": {}}}, wantStatus: http.StatusNoContent, wantCalled: true},
		{name: "missing", wantStatus: http.StatusUnauthorized},
		{name: "duplicate", headers: []string{"Bearer first", "Bearer second"}, wantStatus: http.StatusUnauthorized},
		{name: "wrong scheme", headers: []string{"Basic value"}, wantStatus: http.StatusUnauthorized},
		{name: "embedded space", headers: []string{"Bearer two values"}, wantStatus: http.StatusUnauthorized},
		{name: "control character", headers: []string{"Bearer value\t"}, wantStatus: http.StatusUnauthorized},
		{name: "oversized", headers: []string{"Bearer " + strings.Repeat("a", maxCredentialLength+1)}, wantStatus: http.StatusUnauthorized},
		{name: "rejected", headers: []string{"Bearer bad"}, authErr: ErrRejected, wantStatus: http.StatusUnauthorized, wantCalled: true},
		{name: "empty subject", headers: []string{"Bearer valid"}, principal: Principal{}, wantStatus: http.StatusUnauthorized, wantCalled: true},
		{name: "missing scope", headers: []string{"Bearer valid"}, principal: Principal{Subject: "user-1", Scopes: map[string]struct{}{}}, wantStatus: http.StatusForbidden, wantCalled: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			called := false
			authenticator := authenticatorFunc(func(_ context.Context, credential string) (Principal, error) {
				called = true
				if credential == "" {
					t.Fatal("empty credential reached authenticator")
				}
				return test.principal, test.authErr
			})
			failure := func(w http.ResponseWriter, _ *http.Request, status int, _, _ string) { w.WriteHeader(status) }
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				principal, ok := PrincipalFromContext(r.Context())
				if !ok || principal.Subject != "user-1" {
					t.Fatalf("principal = %#v, present = %v", principal, ok)
				}
				w.WriteHeader(http.StatusNoContent)
			})
			handler := Require(authenticator, []string{"catalog:read"}, failure, next)
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			for _, value := range test.headers {
				req.Header.Add("Authorization", value)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, req)
			if response.Code != test.wantStatus || called != test.wantCalled {
				t.Fatalf("status = %d, authenticator called = %v", response.Code, called)
			}
			if test.wantStatus == http.StatusUnauthorized && response.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Fatal("missing bearer challenge")
			}
		})
	}
}

func TestAuthenticatorErrorIsNotRendered(t *testing.T) {
	secret := errors.New("token secret-value rejected")
	authenticator := authenticatorFunc(func(context.Context, string) (Principal, error) { return Principal{}, secret })
	failure := func(w http.ResponseWriter, _ *http.Request, status int, _, message string) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(message))
	}
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Bearer secret-value")
	Require(authenticator, nil, failure, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(response, request)
	if strings.Contains(response.Body.String(), "secret") {
		t.Fatalf("response exposed credential: %q", response.Body.String())
	}
}
