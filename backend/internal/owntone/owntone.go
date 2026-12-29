// Package owntone drives an OwnTone server over its JSON API. OwnTone plays on
// AirPlay speakers, Chromecasts and the sound card of its host, on several at
// once. It has no users and no passwords: whoever reaches the API controls it.
package owntone

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/dschmidt/opencloud-cast/backend/internal/target"
)

// maxAnswer is more than any answer the driver reads, a setup with a hundred
// speakers stays far below it.
const maxAnswer = 1 << 20

// Driver talks to the OwnTone at one address, which the admin configured.
type Driver struct {
	http    *http.Client
	baseURL string
}

var _ target.Driver = (*Driver)(nil)

// New returns the driver for the OwnTone at baseURL, like http://owntone:3689.
func New(baseURL string) *Driver {
	return &Driver{
		// OwnTone is in the local network. It must never send the driver elsewhere.
		http: &http.Client{
			Timeout:       5 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

// Name returns the name of the library, which is what OwnTone shows to its
// own clients.
func (d *Driver) Name(ctx context.Context) (string, error) {
	var config struct {
		LibraryName string `json:"library_name"`
	}
	err := d.call(ctx, http.MethodGet, "/api/config", nil, &config)
	return config.LibraryName, err
}

type output struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	Selected     bool   `json:"selected"`
	NeedsAuthKey bool   `json:"needs_auth_key"`
	Volume       int    `json:"volume"`
	OffsetMs     int    `json:"offset_ms"`
}

// roomTypes maps the output types of OwnTone that a room can be. The others
// are no speakers: a fifo is a pipe for another program.
var roomTypes = map[string]string{
	"airplay":    "airplay",
	"airplay 2":  "airplay",
	"chromecast": "chromecast",
	"alsa":       "local",
	"pulseaudio": "local",
}

// Rooms returns the speakers that OwnTone can play on right now. A speaker
// that still waits for its PIN is left out, it cannot play.
func (d *Driver) Rooms(ctx context.Context) ([]target.Room, error) {
	outputs, err := d.outputs(ctx)
	if err != nil {
		return nil, err
	}
	rooms := []target.Room{}
	for _, o := range outputs {
		kind, ok := roomTypes[strings.ToLower(o.Type)]
		if !ok || o.NeedsAuthKey || !validID(o.ID) {
			continue
		}
		rooms = append(rooms, target.Room{
			ID:       o.ID,
			Name:     o.Name,
			Type:     kind,
			Selected: o.Selected,
			Volume:   float64(min(max(o.Volume, 0), 100)) / 100,
			OffsetMs: o.OffsetMs,
			// OwnTone only keeps AirPlay speakers and its own sound card in time
			InSync: kind != "chromecast",
		})
	}
	return rooms, nil
}

// SetRoom changes a speaker. The speaker has to be one of Rooms: the ID ends up
// in the address of a request.
func (d *Driver) SetRoom(ctx context.Context, id string, change target.RoomChange) error {
	if err := change.Validate(); err != nil {
		return err
	}
	rooms, err := d.Rooms(ctx)
	if err != nil {
		return err
	}
	known := false
	for _, room := range rooms {
		known = known || room.ID == id
	}
	if !known {
		return target.ErrNoSuchRoom
	}
	body := map[string]any{}
	if change.Selected != nil {
		body["selected"] = *change.Selected
	}
	if change.Volume != nil {
		body["volume"] = int(math.Round(*change.Volume * 100))
	}
	if change.OffsetMs != nil {
		body["offset_ms"] = *change.OffsetMs
	}
	return d.call(ctx, http.MethodPut, "/api/outputs/"+url.PathEscape(id), body, nil)
}

func (d *Driver) outputs(ctx context.Context) ([]output, error) {
	var list struct {
		Outputs []output `json:"outputs"`
	}
	err := d.call(ctx, http.MethodGet, "/api/outputs", nil, &list)
	return list.Outputs, err
}

// validID says whether the ID of an output is the number that OwnTone gives it.
func validID(id string) bool {
	if id == "" || len(id) > 32 {
		return false
	}
	for _, c := range id {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// call sends in as JSON, if there is one, and decodes the answer into out, if
// there is one. Every failure is target.ErrUnavailable.
func (d *Driver) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, d.baseURL+path, body)
	if err != nil {
		return errors.Join(target.ErrUnavailable, err)
	}
	resp, err := d.http.Do(req)
	if err != nil {
		return errors.Join(target.ErrUnavailable, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return errors.Join(target.ErrUnavailable, fmt.Errorf("owntone: %s %s: %s", method, path, resp.Status))
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxAnswer)).Decode(out); err != nil {
		return errors.Join(target.ErrUnavailable, fmt.Errorf("owntone: %s %s: %w", method, path, err))
	}
	return nil
}
