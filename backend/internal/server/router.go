package server

import (
	"errors"
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"
	"github.com/opencloud-eu/opencloud/pkg/log"

	"github.com/dschmidt/opencloud-cast/backend/internal/auth"
	"github.com/dschmidt/opencloud-cast/backend/internal/opencloud"
)

// NewHandler returns the handler for all endpoints. They live under /api/cast,
// which whatever sits in front of OpenCloud sends to the service. Every answer
// is JSON, errors included.
func NewHandler(client *opencloud.Client, logger log.Logger, options Options) http.Handler {
	s := &Server{opencloud: client, logger: logger, options: options}
	r := chi.NewRouter()
	r.Use(secureHeaders, auth.Middleware)
	r.Route("/api/cast", func(r chi.Router) {
		r.Use(s.requireMember)
		r.Get("/targets", s.listTargets)
		r.Patch("/targets/{target}/rooms/{room}", s.changeRoom)
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "no such endpoint: "+r.URL.Path)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed for "+r.URL.Path)
	})
	return r
}

// secureHeaders keeps browsers from treating an answer as a page of OpenCloud Web, which
// has the same origin. The requests don't pass the proxy of OpenCloud, so its headers are missing.
func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

// requireMember only lets members of the configured group pass. OpenCloud
// checks the access token when it is asked for the groups of the user, on every
// request: nothing is cached, so leaving the group takes effect at once. It
// fails closed: without a configured group, and when OpenCloud does not answer,
// nobody gets through.
func (s *Server) requireMember(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := s.opencloud.Me(r.Context())
		switch {
		case errors.Is(err, opencloud.ErrUnauthorized):
			writeError(w, http.StatusUnauthorized, "a valid access token of OpenCloud is required")
		case err != nil:
			s.logger.Warn().Err(err).Str("path", r.URL.Path).Msg("could not ask OpenCloud for the user")
			writeError(w, http.StatusBadGateway, "OpenCloud did not answer as expected")
		case s.options.GroupID == "" || !slices.Contains(user.GroupIDs, s.options.GroupID):
			writeError(w, http.StatusForbidden, "you are not allowed to use the devices of this service")
		default:
			next.ServeHTTP(w, r)
		}
	})
}
