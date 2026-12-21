// Package auth provides an HTTP authentication boundary without choosing an
// identity provider or token format.
package auth

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
)

const maxCredentialLength = 4096

// ErrRejected is returned when a credential is not valid.
var ErrRejected = errors.New("credential rejected")

var bearerPattern = regexp.MustCompile(`^[A-Za-z0-9\-._~+/]+={0,2}$`)

// Principal is the authenticated identity available to application handlers.
type Principal struct {
	Subject string
	Scopes  map[string]struct{}
}

// Authenticator validates an opaque bearer credential. Implementations must
// not log the credential or return it in an error.
type Authenticator interface {
	Authenticate(context.Context, string) (Principal, error)
}

// FailureWriter renders an authentication or authorization failure.
type FailureWriter func(http.ResponseWriter, *http.Request, int, string, string)

type contextKey struct{}

// Require authenticates a request and requires every named scope.
func Require(authenticator Authenticator, scopes []string, writeFailure FailureWriter, next http.Handler) http.Handler {
	required := append([]string(nil), scopes...)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		credential, ok := bearerCredential(r.Header.Values("Authorization"))
		if !ok {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeFailure(w, r, http.StatusUnauthorized, "unauthenticated", "authentication required")
			return
		}

		principal, err := authenticator.Authenticate(r.Context(), credential)
		if err != nil || principal.Subject == "" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeFailure(w, r, http.StatusUnauthorized, "unauthenticated", "authentication required")
			return
		}
		principal.Scopes = cloneScopes(principal.Scopes)
		for _, scope := range required {
			if _, allowed := principal.Scopes[scope]; !allowed {
				writeFailure(w, r, http.StatusForbidden, "forbidden", "access denied")
				return
			}
		}

		ctx := context.WithValue(r.Context(), contextKey{}, principal)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// PrincipalFromContext returns the authenticated principal, if present.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(contextKey{}).(Principal)
	if !ok {
		return Principal{}, false
	}
	principal.Scopes = cloneScopes(principal.Scopes)
	return principal, true
}

func bearerCredential(values []string) (string, bool) {
	if len(values) != 1 || len(values[0]) > maxCredentialLength+7 {
		return "", false
	}
	value := values[0]
	if !strings.HasPrefix(value, "Bearer ") || strings.Contains(value[7:], " ") {
		return "", false
	}
	credential := value[7:]
	if credential == "" || len(credential) > maxCredentialLength || !bearerPattern.MatchString(credential) {
		return "", false
	}
	return credential, true
}

func cloneScopes(scopes map[string]struct{}) map[string]struct{} {
	cloned := make(map[string]struct{}, len(scopes))
	for scope := range scopes {
		cloned[scope] = struct{}{}
	}
	return cloned
}
