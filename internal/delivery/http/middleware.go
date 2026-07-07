package http

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/godgroup/recipe-api/internal/auth"
	"github.com/godgroup/recipe-api/internal/domain"
)

// jwtAuth guards admin routes: it requires a valid "Authorization: Bearer"
// token signed by our TokenManager.
func jwtAuth(tokens *auth.TokenManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			const prefix = "Bearer "
			if !strings.HasPrefix(header, prefix) {
				writeError(w, fmt.Errorf("%w: missing bearer token", domain.ErrUnauthorized))
				return
			}
			if _, err := tokens.Verify(strings.TrimPrefix(header, prefix)); err != nil {
				writeError(w, fmt.Errorf("%w: invalid or expired token", domain.ErrUnauthorized))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
