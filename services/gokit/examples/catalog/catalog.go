// Package catalog demonstrates adoption of the authentication boundary by an
// application-owned HTTP handler.
package catalog

import (
	"encoding/json"
	"net/http"

	"github.com/1cbyc/SRE/services/gokit/auth"
)

type item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Handler returns a protected catalog API.
func Handler(authenticator auth.Authenticator, writeFailure auth.FailureWriter) http.Handler {
	mux := http.NewServeMux()
	list := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]item{
			"items": {{ID: "example-1", Name: "Example item"}},
		})
	})
	mux.Handle("GET /items", auth.Require(authenticator, []string{"catalog:read"}, writeFailure, list))
	return mux
}
