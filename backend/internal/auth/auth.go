// Package auth reads the access token of a request, so that it can be passed on
// to OpenCloud. Nothing is checked here, that is up to OpenCloud.
package auth

import (
	"context"
	"net/http"
	"strings"
)

type contextKey struct{}

// FromContext returns the access token that Middleware found.
func FromContext(ctx context.Context) (string, bool) {
	token, ok := ctx.Value(contextKey{}).(string)
	return token, ok
}

// Middleware adds the access token to the context of a request. It lets
// requests without one pass.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
			if token = strings.TrimSpace(token); token != "" {
				r = r.WithContext(context.WithValue(r.Context(), contextKey{}, token))
			}
		}
		next.ServeHTTP(w, r)
	})
}
