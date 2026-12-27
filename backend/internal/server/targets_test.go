package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/dschmidt/opencloud-cast/backend/internal/target"
)

// speakers is a device with two rooms that remembers its changes.
type speakers struct {
	name    string
	err     error
	changes map[string]target.RoomChange
}

func (s *speakers) Name(context.Context) (string, error) { return s.name, s.err }

func (s *speakers) Rooms(context.Context) ([]target.Room, error) {
	if s.err != nil {
		return nil, s.err
	}
	return []target.Room{
		{ID: "1", Name: "Kitchen", Type: "airplay", Selected: true, Volume: 0.5, InSync: true},
		{ID: "2", Name: "Bathroom", Type: "chromecast", OffsetMs: 60},
	}, nil
}

func (s *speakers) SetRoom(_ context.Context, id string, change target.RoomChange) error {
	if s.err != nil {
		return s.err
	}
	if id != "1" && id != "2" {
		return target.ErrNoSuchRoom
	}
	if s.changes == nil {
		s.changes = map[string]target.RoomChange{}
	}
	s.changes[id] = change
	return nil
}

func patch(handler http.Handler, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPatch, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestTargetsListTheDevicesWithTheirRooms(t *testing.T) {
	handler := handlerFor(t, "speakers", openCloud(t),
		Device{ID: "home", Driver: &speakers{name: "Home"}},
		Device{ID: "office", Name: "Office", Driver: &speakers{name: "ignored"}},
		Device{ID: "nameless", Driver: &speakers{}},
		Device{ID: "garden", Name: "Garden", Driver: &speakers{err: target.ErrUnavailable}},
		Device{ID: "shed", Driver: &speakers{err: target.ErrUnavailable}},
	)

	rec := get(handler, "/api/cast/targets", "right")

	var body struct{ Targets []map[string]any }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); rec.Code != http.StatusOK || err != nil {
		t.Fatalf("got %d: %s", rec.Code, rec.Body)
	}
	var got [][]any
	for _, target := range body.Targets {
		got = append(got, []any{target["id"], target["name"], target["available"], len(target["rooms"].([]any))})
	}
	want := [][]any{
		{"home", "Home", true, 2},
		{"office", "Office", true, 2},
		{"nameless", "nameless", true, 2},
		{"garden", "Garden", false, 0},
		{"shed", "shed", false, 0},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
	room := body.Targets[0]["rooms"].([]any)[1]
	wantRoom := map[string]any{"id": "2", "name": "Bathroom", "type": "chromecast", "selected": false, "volume": 0.0, "offsetMs": 60.0, "inSync": false}
	if !reflect.DeepEqual(room, wantRoom) {
		t.Errorf("got  %v\nwant %v", room, wantRoom)
	}
	if kinds := body.Targets[0]["kinds"]; !reflect.DeepEqual(kinds, []any{"audio"}) {
		t.Errorf("kinds: got %v", kinds)
	}
}

func TestARoomCanBeChanged(t *testing.T) {
	device := &speakers{}
	handler := handlerFor(t, "speakers", openCloud(t), Device{ID: "home", Driver: device})

	rec := patch(handler, "/api/cast/targets/home/rooms/2", "right", `{"selected": true, "volume": 0.4, "offsetMs": -60}`)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("got %d: %s", rec.Code, rec.Body)
	}
	change := device.changes["2"]
	if change.Selected == nil || !*change.Selected || *change.Volume != 0.4 || *change.OffsetMs != -60 {
		t.Errorf("got %+v", change)
	}
}

func TestAChangeThatCannotBeMadeTouchesNoDevice(t *testing.T) {
	for name, test := range map[string]struct {
		path  string
		token string
		group string
		body  string
		want  int
	}{
		"unknown device":  {"/api/cast/targets/office/rooms/1", "right", "speakers", `{"selected": true}`, http.StatusNotFound},
		"unknown room":    {"/api/cast/targets/home/rooms/3", "right", "speakers", `{"selected": true}`, http.StatusNotFound},
		"no JSON":         {"/api/cast/targets/home/rooms/1", "right", "speakers", `selected`, http.StatusBadRequest},
		"nothing":         {"/api/cast/targets/home/rooms/1", "right", "speakers", `{}`, http.StatusBadRequest},
		"too loud":        {"/api/cast/targets/home/rooms/1", "right", "speakers", `{"volume": 2}`, http.StatusBadRequest},
		"offset too far":  {"/api/cast/targets/home/rooms/1", "right", "speakers", `{"offsetMs": 5000}`, http.StatusBadRequest},
		"an address":      {"/api/cast/targets/home/rooms/1", "right", "speakers", `{"selected": true, "url": "http://192.168.0.1/"}`, http.StatusBadRequest},
		"not a member":    {"/api/cast/targets/home/rooms/1", "right", "admins", `{"selected": true}`, http.StatusForbidden},
		"no access token": {"/api/cast/targets/home/rooms/1", "", "speakers", `{"selected": true}`, http.StatusUnauthorized},
	} {
		t.Run(name, func(t *testing.T) {
			device := &speakers{}
			handler := handlerFor(t, test.group, openCloud(t), Device{ID: "home", Driver: device})

			rec := patch(handler, test.path, test.token, test.body)

			var body struct{ Error string }
			if err := json.Unmarshal(rec.Body.Bytes(), &body); rec.Code != test.want || err != nil || body.Error == "" {
				t.Errorf("got %d: %s", rec.Code, rec.Body)
			}
			if len(device.changes) != 0 {
				t.Errorf("the device was changed: %+v", device.changes)
			}
		})
	}
}

func TestADeviceThatDoesNotAnswerIsABadGateway(t *testing.T) {
	handler := handlerFor(t, "speakers", openCloud(t), Device{ID: "home", Driver: &speakers{err: target.ErrUnavailable}})

	rec := patch(handler, "/api/cast/targets/home/rooms/1", "right", `{"selected": true}`)

	if rec.Code != http.StatusBadGateway {
		t.Errorf("got %d: %s", rec.Code, rec.Body)
	}
}
