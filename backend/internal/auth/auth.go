// Package auth reads the credentials of a request, so that they can be passed on
// to OpenCloud. Nothing is checked here, that is up to OpenCloud.
package auth

import (
	"context"
	"net/http"
	"strings"
)

type contextKey struct{}

// FromContext returns the Authorization header that Middleware found.
func FromContext(ctx context.Context) (string, bool) {
	authorization, ok := ctx.Value(contextKey{}).(string)
	return authorization, ok
}

// Middleware adds the credentials to the context of a request: the access token
// of OpenCloud Web, or the name and app token that a player without a browser
// signs in with. It lets requests without them pass.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, scheme := range []string{"Bearer ", "Basic "} {
			if credentials, ok := strings.CutPrefix(r.Header.Get("Authorization"), scheme); ok {
				if credentials = strings.TrimSpace(credentials); credentials != "" {
					r = r.WithContext(context.WithValue(r.Context(), contextKey{}, scheme+credentials))
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}
