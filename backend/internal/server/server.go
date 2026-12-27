// Package server serves the API of the service, which the web app talks to.
package server

import (
	"encoding/json"
	"net/http"

	"github.com/opencloud-eu/opencloud/pkg/log"

	"github.com/dschmidt/opencloud-cast/backend/internal/opencloud"
)

// Server holds what the handlers need.
type Server struct {
	opencloud *opencloud.Client
	logger    log.Logger
	options   Options
}

// Options are the settings of the API.
type Options struct {
	// GroupID is the group in OpenCloud whose members may use the devices of the
	// service. Nobody may while it is empty.
	GroupID string
}

// Target is a device the service can play on.
type Target struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// listTargets answers with the devices the service can play on. There are none
// yet: the service has no driver for a device so far.
func (s *Server) listTargets(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, struct {
		Targets []Target `json:"targets"`
	}{Targets: []Target{}})
}

type problem struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, problem{Error: message})
}
