package owntone

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/dschmidt/opencloud-cast/backend/internal/target"
)

// outputs is an answer of OwnTone, with the fields of its documentation.
const outputs = `{"outputs": [
  {"id": "123456789012345", "name": "Kitchen", "type": "AirPlay", "selected": true, "has_password": false,
   "requires_auth": false, "needs_auth_key": false, "volume": 35, "offset_ms": 0, "format": "alac", "supported_formats": ["alac"]},
  {"id": "9", "name": "Bedroom", "type": "AirPlay 2", "selected": false, "needs_auth_key": false, "volume": 50, "offset_ms": 0},
  {"id": "0", "name": "Computer", "type": "ALSA", "selected": false, "has_password": false,
   "requires_auth": false, "needs_auth_key": false, "volume": 19, "offset_ms": -100, "format": "pcm", "supported_formats": ["pcm"]},
  {"id": "77", "name": "Bathroom", "type": "Chromecast", "selected": false, "needs_auth_key": false, "volume": 100, "offset_ms": 60},
  {"id": "100", "name": "daapd-fifo", "type": "fifo", "selected": false, "needs_auth_key": false, "volume": 0, "offset_ms": 0},
  {"id": "5", "name": "Apple TV", "type": "AirPlay", "selected": false, "needs_auth_key": true, "volume": 0, "offset_ms": 0},
  {"id": "../config", "name": "Odd", "type": "AirPlay", "selected": false, "needs_auth_key": false, "volume": 0, "offset_ms": 0}
]}`

type request struct{ Method, Path, Body string }

// fake answers like an OwnTone, and remembers what it was asked to change.
func fake(t *testing.T) (*Driver, *[]request) {
	t.Helper()
	var changes []request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/outputs":
			_, _ = w.Write([]byte(outputs))
		case r.Method == http.MethodGet && r.URL.Path == "/api/config":
			_, _ = w.Write([]byte(`{"websocket_port": 3688, "version": "29.0", "library_name": "Home"}`))
		case r.Method == http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			changes = append(changes, request{r.Method, r.URL.Path, string(body)})
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("asked OwnTone for %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	return New(server.URL + "/"), &changes
}

func ptr[T any](v T) *T { return &v }

func TestRoomsAreTheSpeakersThatCanPlay(t *testing.T) {
	driver, _ := fake(t)

	rooms, err := driver.Rooms(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []target.Room{
		{ID: "123456789012345", Name: "Kitchen", Type: "airplay", Selected: true, Volume: 0.35, InSync: true},
		{ID: "9", Name: "Bedroom", Type: "airplay", Volume: 0.5, InSync: true},
		{ID: "0", Name: "Computer", Type: "local", Volume: 0.19, OffsetMs: -100, InSync: true},
		{ID: "77", Name: "Bathroom", Type: "chromecast", Volume: 1, OffsetMs: 60},
	}
	if !reflect.DeepEqual(rooms, want) {
		t.Errorf("got  %+v\nwant %+v", rooms, want)
	}
}

func TestNameIsTheNameOfTheLibrary(t *testing.T) {
	driver, _ := fake(t)

	if name, err := driver.Name(context.Background()); err != nil || name != "Home" {
		t.Errorf("got %q, %v", name, err)
	}
}

func TestSetRoomSendsOnlyWhatChanges(t *testing.T) {
	for name, test := range map[string]struct {
		change target.RoomChange
		want   map[string]any
	}{
		"switch on":  {target.RoomChange{Selected: ptr(true)}, map[string]any{"selected": true}},
		"switch off": {target.RoomChange{Selected: ptr(false)}, map[string]any{"selected": false}},
		"volume":     {target.RoomChange{Volume: ptr(0.355)}, map[string]any{"volume": 36.0}},
		"silent":     {target.RoomChange{Volume: ptr(0.0)}, map[string]any{"volume": 0.0}},
		"offset":     {target.RoomChange{OffsetMs: ptr(-60)}, map[string]any{"offset_ms": -60.0}},
		"everything": {target.RoomChange{Selected: ptr(true), Volume: ptr(1.0), OffsetMs: ptr(2000)},
			map[string]any{"selected": true, "volume": 100.0, "offset_ms": 2000.0}},
	} {
		t.Run(name, func(t *testing.T) {
			driver, changes := fake(t)

			if err := driver.SetRoom(context.Background(), "77", test.change); err != nil {
				t.Fatal(err)
			}
			if len(*changes) != 1 || (*changes)[0].Path != "/api/outputs/77" {
				t.Fatalf("got %+v", *changes)
			}
			var got map[string]any
			if err := json.Unmarshal([]byte((*changes)[0].Body), &got); err != nil || !reflect.DeepEqual(got, test.want) {
				t.Errorf("got %s, want %v", (*changes)[0].Body, test.want)
			}
		})
	}
}

func TestSetRoomRefusesWhatOwnToneShouldNotGet(t *testing.T) {
	for name, test := range map[string]struct {
		id     string
		change target.RoomChange
		want   error
	}{
		"unknown room":        {"1", target.RoomChange{Selected: ptr(true)}, target.ErrNoSuchRoom},
		"no speaker":          {"100", target.RoomChange{Selected: ptr(true)}, target.ErrNoSuchRoom},
		"waits for its PIN":   {"5", target.RoomChange{Selected: ptr(true)}, target.ErrNoSuchRoom},
		"another endpoint":    {"set", target.RoomChange{Selected: ptr(true)}, target.ErrNoSuchRoom},
		"path in the ID":      {"../config", target.RoomChange{Selected: ptr(true)}, target.ErrNoSuchRoom},
		"nothing to change":   {"77", target.RoomChange{}, target.ErrInvalid},
		"too loud":            {"77", target.RoomChange{Volume: ptr(1.01)}, target.ErrInvalid},
		"negative volume":     {"77", target.RoomChange{Volume: ptr(-0.1)}, target.ErrInvalid},
		"offset too large":    {"77", target.RoomChange{OffsetMs: ptr(2001)}, target.ErrInvalid},
		"offset too negative": {"77", target.RoomChange{OffsetMs: ptr(-2001)}, target.ErrInvalid},
	} {
		t.Run(name, func(t *testing.T) {
			driver, changes := fake(t)

			if err := driver.SetRoom(context.Background(), test.id, test.change); !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
			if len(*changes) != 0 {
				t.Errorf("OwnTone was asked to change %+v", *changes)
			}
		})
	}
}

func TestEveryFailureOfOwnToneIsUnavailable(t *testing.T) {
	elsewhere := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("followed a redirect of OwnTone")
	}))
	defer elsewhere.Close()
	for name, handle := range map[string]http.HandlerFunc{
		"error":    func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) },
		"no JSON":  func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>")) },
		"redirect": func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, elsewhere.URL, http.StatusFound) },
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(handle)
			defer server.Close()
			driver := New(server.URL)

			if _, err := driver.Rooms(context.Background()); !errors.Is(err, target.ErrUnavailable) {
				t.Errorf("rooms: got %v", err)
			}
			if _, err := driver.Name(context.Background()); !errors.Is(err, target.ErrUnavailable) {
				t.Errorf("name: got %v", err)
			}
			if err := driver.SetRoom(context.Background(), "77", target.RoomChange{Selected: ptr(true)}); !errors.Is(err, target.ErrUnavailable) {
				t.Errorf("set room: got %v", err)
			}
		})
	}
	t.Run("gone", func(t *testing.T) {
		server := httptest.NewServer(http.NotFoundHandler())
		server.Close()

		if _, err := New(server.URL).Rooms(context.Background()); !errors.Is(err, target.ErrUnavailable) {
			t.Errorf("got %v", err)
		}
	})
}
