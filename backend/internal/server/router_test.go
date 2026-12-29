package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/opencloud-eu/opencloud/pkg/log"

	"github.com/dschmidt/opencloud-cast/backend/internal/opencloud"
)

// handlerFor serves the API on top of an OpenCloud that answers like handle.
func handlerFor(t *testing.T, groupID string, handle http.HandlerFunc, devices ...Device) http.Handler {
	t.Helper()
	server := httptest.NewServer(handle)
	t.Cleanup(server.Close)
	return NewHandler(opencloud.New(server.URL, false), log.NopLogger(), Options{
		GroupID: groupID, OpenCloudURL: "https://cloud.example", DeviceURL: "https://cloud.example", Devices: devices,
	})
}

// openCloud knows one access token, the one of a member of the group "speakers".
func openCloud(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/graph/v1.0/me" || r.URL.Query().Get("$expand") != "memberOf" {
			t.Errorf("asked OpenCloud for %s", r.URL)
		}
		if r.Header.Get("Authorization") != "Bearer right" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"id":"1","onPremisesSamAccountName":"alan","memberOf":[{"id":"speakers"},{"id":"other"}],"new":{}}`))
	}
}

func get(handler http.Handler, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestTargetsAreForMembersOfTheGroup(t *testing.T) {
	for name, test := range map[string]struct {
		groupID string
		token   string
		want    int
	}{
		"member":              {groupID: "speakers", token: "right", want: http.StatusOK},
		"not a member":        {groupID: "admins", token: "right", want: http.StatusForbidden},
		"no group configured": {token: "right", want: http.StatusForbidden},
		"wrong token":         {groupID: "speakers", token: "wrong", want: http.StatusUnauthorized},
		"no token":            {groupID: "speakers", want: http.StatusUnauthorized},
	} {
		t.Run(name, func(t *testing.T) {
			rec := get(handlerFor(t, test.groupID, openCloud(t)), "/api/cast/targets", test.token)
			if rec.Code != test.want {
				t.Fatalf("got %d: %s", rec.Code, rec.Body)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type: got %q", got)
			}
			var body struct {
				Targets []Target
				Error   string
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if ok := test.want == http.StatusOK; ok != (body.Targets != nil) || ok == (body.Error != "") {
				t.Errorf("got %s", rec.Body)
			}
		})
	}
}

func TestNobodyGetsThroughWhenOpenCloudFails(t *testing.T) {
	for name, handle := range map[string]http.HandlerFunc{
		"error":   func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) },
		"no JSON": func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>")) },
		"no user ID": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"memberOf":[{"id":"speakers"}]}`))
		},
	} {
		t.Run(name, func(t *testing.T) {
			rec := get(handlerFor(t, "speakers", handle), "/api/cast/targets", "right")
			if rec.Code != http.StatusBadGateway {
				t.Errorf("got %d: %s", rec.Code, rec.Body)
			}
		})
	}
}

func TestAnswersAreNoPagesOfOpenCloudWeb(t *testing.T) {
	handler := handlerFor(t, "speakers", openCloud(t))
	for name, path := range map[string]string{
		"answer":           "/api/cast/targets",
		"unknown endpoint": "/api/cast/nonsense",
		"outside the API":  "/",
	} {
		t.Run(name, func(t *testing.T) {
			rec := get(handler, path, "right")
			for header, want := range map[string]string{
				"Content-Security-Policy": "sandbox; default-src 'none'; frame-ancestors 'none'",
				"X-Content-Type-Options":  "nosniff",
			} {
				if got := rec.Header().Get(header); got != want {
					t.Errorf("%s: got %q, want %q", header, got, want)
				}
			}
		})
	}
}

func TestUnknownEndpointsAnswerWithJSON(t *testing.T) {
	rec := get(handlerFor(t, "speakers", openCloud(t)), "/nonsense", "right")
	var body struct{ Error string }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); rec.Code != http.StatusNotFound || err != nil || body.Error == "" {
		t.Errorf("got %d: %s", rec.Code, rec.Body)
	}
}
