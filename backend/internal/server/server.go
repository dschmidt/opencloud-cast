// Package server serves the API of the service, which the web app talks to.
package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/opencloud-eu/opencloud/pkg/log"

	"github.com/dschmidt/opencloud-cast/backend/internal/opencloud"
	"github.com/dschmidt/opencloud-cast/backend/internal/target"
)

// Server holds what the handlers need.
type Server struct {
	opencloud *opencloud.Client
	logger    log.Logger
	options   Options
	players   map[string]*player
	// streams fetches what does not come from OpenCloud
	streams *http.Client
}

// Options are the settings of the API.
type Options struct {
	// GroupID is the group in OpenCloud whose members may use the devices of the
	// service. Nobody may while it is empty.
	GroupID string
	// OpenCloudURL is the address of OpenCloud as users and devices know it.
	// What a device plays has to come from there.
	OpenCloudURL string
	// DeviceURL is the address under which the devices reach this service.
	DeviceURL string
	// Devices are what the service can play on.
	Devices []Device
}

// Device is one device from the configuration.
type Device struct {
	// ID names the device in the API. Clients never name one by its address.
	ID string
	// Name is what users see. Without one the device is asked for its own.
	Name string
	// Type names the kind of device, like "owntone".
	Type   string
	Driver target.Driver
}

// Target is a device as the API shows it.
type Target struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	// Kinds is what the device can play: "audio", "video", "image".
	Kinds []string `json:"kinds"`
	// Available is false while the device does not answer.
	Available bool          `json:"available"`
	Rooms     []target.Room `json:"rooms"`
}

// listTargets answers with all devices. One that does not answer is listed as
// not available, so that the others stay usable.
func (s *Server) listTargets(w http.ResponseWriter, r *http.Request) {
	targets := []Target{}
	for _, device := range s.options.Devices {
		t := Target{ID: device.ID, Name: device.Name, Type: device.Type, Kinds: []string{"audio"}, Rooms: []target.Room{}}
		rooms, err := device.Driver.Rooms(r.Context())
		if err != nil {
			s.logger.Warn().Err(err).Str("device", device.ID).Msg("the device did not answer")
		} else {
			t.Available, t.Rooms = true, rooms
		}
		if t.Name == "" && t.Available {
			t.Name, _ = device.Driver.Name(r.Context())
		}
		if t.Name == "" {
			t.Name = device.ID
		}
		targets = append(targets, t)
	}
	writeJSON(w, http.StatusOK, struct {
		Targets []Target `json:"targets"`
	}{targets})
}

// maxBody is far more than a change of a room needs.
const maxBody = 4096

// changeRoom switches a room on or off, or changes its volume or offset.
func (s *Server) changeRoom(w http.ResponseWriter, r *http.Request) {
	var device *Device
	for i := range s.options.Devices {
		if s.options.Devices[i].ID == chi.URLParam(r, "target") {
			device = &s.options.Devices[i]
		}
	}
	if device == nil {
		writeError(w, http.StatusNotFound, "no such device")
		return
	}
	var change target.RoomChange
	decoder := json.NewDecoder(io.LimitReader(r.Body, maxBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&change); err != nil {
		writeError(w, http.StatusBadRequest, "the body has to be JSON with selected, volume or offsetMs")
		return
	}
	err := change.Validate()
	if err == nil {
		err = device.Driver.SetRoom(r.Context(), chi.URLParam(r, "room"), change)
	}
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, target.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, target.ErrNoSuchRoom):
		writeError(w, http.StatusNotFound, "no such room")
	default:
		s.logger.Warn().Err(err).Str("device", device.ID).Msg("the device did not answer")
		writeError(w, http.StatusBadGateway, "the device did not answer as expected")
	}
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
