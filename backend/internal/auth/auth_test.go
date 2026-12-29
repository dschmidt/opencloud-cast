package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMiddleware(t *testing.T) {
	for name, test := range map[string]struct {
		header string
		want   string
	}{
		"bearer token":    {header: "Bearer abc", want: "Bearer abc"},
		"no header":       {},
		"empty token":     {header: "Bearer  "},
		"name and token":  {header: "Basic YWxhbjpkZW1v", want: "Basic YWxhbjpkZW1v"},
		"other scheme":    {header: "Digest abc"},
		"padded token":    {header: "Bearer  abc ", want: "Bearer abc"},
		"lowercase is no": {header: "bearer abc"},
	} {
		t.Run(name, func(t *testing.T) {
			var got string
			var found bool
			handler := Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				got, found = FromContext(r.Context())
			}))
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if test.header != "" {
				req.Header.Set("Authorization", test.header)
			}
			handler.ServeHTTP(httptest.NewRecorder(), req)
			if got != test.want || found != (test.want != "") {
				t.Errorf("got %q (found: %t), want %q", got, found, test.want)
			}
		})
	}
}
