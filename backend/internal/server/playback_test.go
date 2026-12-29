package server

import (
	"bufio"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

const song = "https://cloud.example/dav/spaces/s1%21f1?OC-Credential=jane&OC-Signature=abc"

func send(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer right")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func stateOf(t *testing.T, rec *httptest.ResponseRecorder) PlaybackState {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var state PlaybackState
	if err := json.Unmarshal(rec.Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	return state
}

func load(entries string) string {
	return `{"entries":[` + entries + `],"autoplay":true}`
}

func entry(id string) string { return `{"id":"` + id + `","url":"` + song + `"}` }

func TestPlaybackTakesNoAddressThatLeadsInside(t *testing.T) {
	handler := handlerFor(t, "speakers", openCloud(t), Device{ID: "home", Driver: &speakers{}})
	for name, address := range map[string]string{
		"another scheme": "http://cloud.example/dav/spaces/s1?OC-Signature=abc",
		"user info":      "https://cloud.example@evil.example/dav/spaces/s1?OC-Signature=abc",
		"no http":        "file:///etc/passwd",
		"loopback":       "http://127.0.0.1:3689/api/outputs",
		"loopback v6":    "http://[::1]/",
		"link local":     "http://169.254.169.254/latest/meta-data",
		"mapped":         "http://[::ffff:10.0.0.1]/",
		"no file":        "https://cloud.example/graph/v1.0/me?OC-Signature=abc",
		"leaves the dav": "https://cloud.example/dav/spaces/../../graph?OC-Signature=abc",
		"not signed":     "https://cloud.example/dav/spaces/s1",
		"local network":  "http://192.168.0.1/",
	} {
		rec := send(handler, http.MethodPut, "/api/cast/targets/home/playback/", load(`{"id":"a","url":"`+address+`"}`))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d", name, rec.Code)
		}
	}
	if rec := send(handler, http.MethodPut, "/api/cast/targets/home/playback/", load(entry("a")+","+entry("b")+","+entry("c"))); rec.Code != http.StatusBadRequest {
		t.Errorf("three entries: status %d", rec.Code)
	}
}

func TestTheDeviceGetsTicketsInsteadOfSignedAddresses(t *testing.T) {
	device := &speakers{}
	handler := handlerFor(t, "speakers", openCloud(t), Device{ID: "home", Driver: device})
	state := stateOf(t, send(handler, http.MethodPut, "/api/cast/targets/home/playback/", load(entry("a")+","+entry("b"))))
	if state.EntryID != "a" || state.Status != "playing" || len(state.Upcoming) != 1 || state.Upcoming[0] != "b" {
		t.Fatalf("state %+v", state)
	}
	if len(device.uris) != 2 || strings.Contains(device.uris[0], "OC-Signature") ||
		!strings.HasPrefix(device.uris[0], "https://cloud.example/api/cast/tickets/") {
		t.Fatalf("the device got %v", device.uris)
	}
	ticket := strings.TrimPrefix(device.uris[0], "https://cloud.example")
	rec := get(handler, ticket, "")
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != song {
		t.Fatalf("ticket: status %d to %q", rec.Code, rec.Header().Get("Location"))
	}

	stateOf(t, send(handler, http.MethodPost, "/api/cast/targets/home/playback/stop", ""))
	if rec := get(handler, ticket, ""); rec.Code != http.StatusNotFound {
		t.Errorf("ticket after stop: status %d", rec.Code)
	}
}

func TestPlaybackFollowsTheDevice(t *testing.T) {
	device := &speakers{}
	handler := handlerFor(t, "speakers", openCloud(t), Device{ID: "home", Driver: device})
	stateOf(t, send(handler, http.MethodPut, "/api/cast/targets/home/playback/", load(entry("a")+","+entry("b"))))
	first := strings.TrimPrefix(device.uris[0], "https://cloud.example")

	device.uris = device.uris[1:]
	state := stateOf(t, get(handler, "/api/cast/targets/home/playback/", "right"))
	if state.EntryID != "b" || len(state.Upcoming) != 0 {
		t.Fatalf("after the first entry: %+v", state)
	}
	if rec := get(handler, first, ""); rec.Code != http.StatusNotFound {
		t.Errorf("ticket of a played entry: status %d", rec.Code)
	}

	state = stateOf(t, send(handler, http.MethodPut, "/api/cast/targets/home/playback/upcoming", `{"entries":[`+entry("c")+`]}`))
	if len(state.Upcoming) != 1 || state.Upcoming[0] != "c" || len(device.uris) != 2 {
		t.Fatalf("with a new upcoming entry: %+v, device %v", state, device.uris)
	}

	device.uris = nil
	state = stateOf(t, get(handler, "/api/cast/targets/home/playback/", "right"))
	if state.Status != "ended" || state.EntryID != "c" {
		t.Fatalf("after the last entry: %+v", state)
	}
	if state = stateOf(t, get(handler, "/api/cast/targets/home/playback/", "right")); state.Status != "idle" {
		t.Fatalf("later: %+v", state)
	}
}

func TestAnEntryTheDeviceNeverGotOnHasFailed(t *testing.T) {
	device := &speakers{refuses: true}
	handler := handlerFor(t, "speakers", openCloud(t), Device{ID: "home", Driver: device})
	state := stateOf(t, send(handler, http.MethodPut, "/api/cast/targets/home/playback", load(entry("a"))))
	if state.Status != "failed" || state.EntryID != "a" {
		t.Fatalf("state %+v", state)
	}
}

func TestSomeoneElseOnTheDeviceEndsThePlayback(t *testing.T) {
	device := &speakers{}
	handler := handlerFor(t, "speakers", openCloud(t), Device{ID: "home", Driver: device})
	stateOf(t, send(handler, http.MethodPut, "/api/cast/targets/home/playback", load(entry("a"))))
	ticket := strings.TrimPrefix(device.uris[0], "https://cloud.example")
	device.uris = []string{"https://cloud.example/something-else"}
	if state := stateOf(t, get(handler, "/api/cast/targets/home/playback", "right")); state.Status != "idle" || state.EntryID != "" {
		t.Fatalf("state %+v", state)
	}
	if rec := get(handler, ticket, ""); rec.Code != http.StatusNotFound {
		t.Errorf("ticket: status %d", rec.Code)
	}
}

func TestAWaitingDeviceStartsWhereItWasToldTo(t *testing.T) {
	device := &speakers{}
	handler := handlerFor(t, "speakers", openCloud(t), Device{ID: "home", Driver: device})
	state := stateOf(t, send(handler, http.MethodPut, "/api/cast/targets/home/playback/", `{"entries":[`+entry("a")+`],"positionMs":42000}`))
	if state.Status != "paused" || state.PositionMs != 42000 || device.position != 0 {
		t.Fatalf("loaded: %+v, device at %d", state, device.position)
	}
	state = stateOf(t, send(handler, http.MethodPost, "/api/cast/targets/home/playback/play", ""))
	if state.Status != "playing" || device.position != 42000 {
		t.Fatalf("playing: %+v, device at %d", state, device.position)
	}
}

func TestPlaybackIsForMembersOfTheGroup(t *testing.T) {
	handler := handlerFor(t, "speakers", openCloud(t), Device{ID: "home", Driver: &speakers{}})
	if rec := get(handler, "/api/cast/targets/home/playback/", "wrong"); rec.Code != http.StatusUnauthorized {
		t.Errorf("status %d", rec.Code)
	}
	if rec := get(handler, "/api/cast/targets/home/playback/events", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("events: status %d", rec.Code)
	}
}

func TestEventsTellWhatTheDeviceDoes(t *testing.T) {
	device := &speakers{changed: make(chan func(), 1)}
	server := httptest.NewServer(handlerFor(t, "speakers", openCloud(t), Device{ID: "home", Driver: device}))
	defer server.Close()
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/cast/targets/home/playback/events", nil)
	req.Header.Set("Authorization", "Bearer right")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	events := bufio.NewScanner(resp.Body)
	next := func() PlaybackState {
		t.Helper()
		for events.Scan() {
			if events.Text() == "event: rooms" {
				events.Scan()
				continue
			}
			if data, ok := strings.CutPrefix(events.Text(), "data: "); ok {
				var state PlaybackState
				if err := json.Unmarshal([]byte(data), &state); err != nil {
					t.Fatal(err)
				}
				return state
			}
		}
		t.Fatal("the stream ended")
		return PlaybackState{}
	}
	if state := next(); state.Status != "idle" {
		t.Fatalf("at first: %+v", state)
	}
	changed := <-device.changed
	stateOf(t, send(server.Config.Handler, http.MethodPut, "/api/cast/targets/home/playback", `{"entries":[`+entry("a")+`]}`))
	if state := next(); state.Status != "paused" || state.EntryID != "a" {
		t.Fatalf("loaded: %+v", state)
	}
	device.playing = true
	changed()
	if state := next(); state.Status != "playing" || state.Seq < 2 || state.Run == "" {
		t.Fatalf("after the device started: %+v", state)
	}
}

func TestEventsTellWhenTheDeviceIsGone(t *testing.T) {
	device := &speakers{changed: make(chan func(), 1)}
	server := httptest.NewServer(handlerFor(t, "speakers", openCloud(t), Device{ID: "home", Driver: device}))
	defer server.Close()
	req, _ := http.NewRequest(http.MethodGet, server.URL+"/api/cast/targets/home/playback/events", nil)
	req.Header.Set("Authorization", "Bearer right")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	events := bufio.NewScanner(resp.Body)
	next := func() string {
		t.Helper()
		for events.Scan() {
			if events.Text() == "event: available" {
				events.Scan()
				return events.Text()
			}
		}
		t.Fatal("the stream ended")
		return ""
	}
	look := <-device.changed
	device.err = errors.New("no route to host")
	look()
	look()
	if got := next(); got != "data: false" {
		t.Fatalf("gone: %s", got)
	}
	device.err = nil
	look()
	if got := next(); got != "data: true" {
		t.Fatalf("back: %s", got)
	}
}

func TestAStreamIsFetchedByTheServiceAndNeverFromInside(t *testing.T) {
	device := &speakers{}
	handler := handlerFor(t, "speakers", openCloud(t), Device{ID: "home", Driver: device})
	station := `{"id":"a","url":"https://radio.example/rock.mp3"}`
	stateOf(t, send(handler, http.MethodPut, "/api/cast/targets/home/playback", load(station)))
	if strings.Contains(device.uris[0], "radio.example") {
		t.Fatalf("the device got %v", device.uris)
	}

	// a name can resolve to an address inside: only the connection tells
	inside := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("the service connected to a local address")
	}))
	defer inside.Close()
	client := streamClient()
	if _, err := client.Get(inside.URL); !errors.Is(err, errInside) {
		t.Errorf("a local address: %v", err)
	}
	if _, err := client.Get("http://localhost:" + inside.URL[strings.LastIndex(inside.URL, ":")+1:]); !errors.Is(err, errInside) {
		t.Errorf("a name for a local address: %v", err)
	}
}

func TestADeviceWithoutARoomPlaysOnceOneIsOn(t *testing.T) {
	device := &speakers{silent: true}
	handler := handlerFor(t, "speakers", openCloud(t), Device{ID: "home", Driver: device})
	state := stateOf(t, send(handler, http.MethodPut, "/api/cast/targets/home/playback", load(entry("a"))))
	if state.Status != "loading" || device.playing || len(device.changes) != 0 {
		t.Fatalf("without a room: %+v, playing %v, changes %v", state, device.playing, device.changes)
	}

	device.silent = false
	stateOf(t, get(handler, "/api/cast/targets/home/playback/", "right"))
	if !device.playing {
		t.Fatal("the device does not play with a room on")
	}
	if state = stateOf(t, get(handler, "/api/cast/targets/home/playback/", "right")); state.Status != "playing" {
		t.Fatalf("later: %+v", state)
	}
}

func TestOnlyAddressesOfTheInternetAreOutside(t *testing.T) {
	for address, want := range map[string]bool{
		"93.184.216.34":        true,
		"2606:2800:220:1::1":   true,
		"::ffff:93.184.216.34": true,
		"127.0.0.1":            false,
		"10.0.0.1":             false,
		"169.254.169.254":      false,
		"100.64.0.1":           false,
		"0.1.2.3":              false,
		"192.0.0.8":            false,
		"198.18.0.1":           false,
		"240.0.0.1":            false,
		"168.63.129.16":        false,
		"::1":                  false,
		"::10.0.0.1":           false,
		"::ffff:10.0.0.1":      false,
		"64:ff9b::a00:1":       false,
		"64:ff9b:1::a9fe:a9fe": false,
		"2002:a00:1::":         false,
		"2001:0:a00:1::":       false,
		"2001:db8::1":          false,
		"fec0::1":              false,
		"fd00::1":              false,
		"fe80::1":              false,
	} {
		if got := outside(netip.MustParseAddr(address)); got != want {
			t.Errorf("%s: outside is %v", address, got)
		}
	}
}

func TestAnAddressOfOpenCloudIsNoStreamHoweverItIsWritten(t *testing.T) {
	handler := handlerFor(t, "speakers", openCloud(t), Device{ID: "home", Driver: &speakers{}})
	for _, address := range []string{
		"https://cloud.example:443/graph/v1.0/me",
		"https://cloud.example:8443/graph/v1.0/me",
		"http://cloud.example/graph/v1.0/me",
		"https://CLOUD.example/graph/v1.0/me",
		"https://cloud.example./graph/v1.0/me",
		"https://cloud.exampl\u0435/graph/v1.0/me",
	} {
		rec := send(handler, http.MethodPut, "/api/cast/targets/home/playback", load(`{"id":"a","url":"`+address+`"}`))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d", address, rec.Code)
		}
	}
}
