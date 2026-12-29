package owntone

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/coder/websocket"

	"github.com/dschmidt/opencloud-cast/backend/internal/target"
)

type player struct {
	State      string `json:"state"`
	Volume     int    `json:"volume"`
	ItemID     int    `json:"item_id"`
	LengthMs   int    `json:"item_length_ms"`
	ProgressMs int    `json:"item_progress_ms"`
}

type queueItem struct {
	ID       int    `json:"id"`
	Position int    `json:"position"`
	URI      string `json:"uri"`
	LengthMs int    `json:"length_ms"`
}

func (d *Driver) queue(ctx context.Context) ([]queueItem, error) {
	var queue struct {
		Items []queueItem `json:"items"`
	}
	err := d.call(ctx, http.MethodGet, "/api/queue", nil, &queue)
	return queue.Items, err
}

// current returns the item that OwnTone is on. A stopped OwnTone names none,
// it starts with the first one of its queue.
func current(p player, queue []queueItem) (queueItem, bool) {
	for _, item := range queue {
		if item.ID == p.ItemID {
			return item, true
		}
	}
	if p.State == "stop" && len(queue) > 0 {
		return queue[0], true
	}
	return queueItem{}, false
}

// add puts the addresses at the end of the queue. OwnTone takes them as one
// list with commas, so an address with a comma would be two.
func (d *Driver) add(ctx context.Context, uris []string, options url.Values) error {
	for _, uri := range uris {
		if uri == "" || strings.Contains(uri, ",") {
			return errors.Join(target.ErrInvalid, errors.New("OwnTone takes no address with a comma"))
		}
	}
	options.Set("uris", strings.Join(uris, ","))
	return d.call(ctx, http.MethodPost, "/api/queue/items/add?"+options.Encode(), nil, nil)
}

// Load replaces the queue. OwnTone drops what it played, so its queue only
// ever holds what is still to come, and an empty one means it is through.
func (d *Driver) Load(ctx context.Context, uris []string, start bool) error {
	for _, setting := range []string{"consume?state=true", "shuffle?state=false", "repeat?state=off"} {
		if err := d.call(ctx, http.MethodPut, "/api/player/"+setting, nil, nil); err != nil {
			return err
		}
	}
	if len(uris) == 0 {
		return d.Stop(ctx)
	}
	options := url.Values{"clear": {"true"}}
	if start {
		options.Set("playback", "start")
	}
	return d.add(ctx, uris, options)
}

// SetUpcoming removes what follows the current item and adds the addresses.
func (d *Driver) SetUpcoming(ctx context.Context, uris []string) error {
	var p player
	if err := d.call(ctx, http.MethodGet, "/api/player", nil, &p); err != nil {
		return err
	}
	queue, err := d.queue(ctx)
	if err != nil {
		return err
	}
	if on, ok := current(p, queue); ok {
		for _, item := range queue {
			if item.Position <= on.Position {
				continue
			}
			if err := d.call(ctx, http.MethodDelete, "/api/queue/items/"+strconv.Itoa(item.ID), nil, nil); err != nil {
				return err
			}
		}
	}
	if len(uris) == 0 {
		return nil
	}
	return d.add(ctx, uris, url.Values{})
}

func (d *Driver) Resume(ctx context.Context) error {
	return d.call(ctx, http.MethodPut, "/api/player/play", nil, nil)
}

func (d *Driver) Pause(ctx context.Context) error {
	return d.call(ctx, http.MethodPut, "/api/player/pause", nil, nil)
}

func (d *Driver) Seek(ctx context.Context, positionMs int) error {
	return d.call(ctx, http.MethodPut, "/api/player/seek?position_ms="+strconv.Itoa(max(positionMs, 0)), nil, nil)
}

func (d *Driver) Stop(ctx context.Context) error {
	if err := d.call(ctx, http.MethodPut, "/api/player/stop", nil, nil); err != nil {
		return err
	}
	return d.call(ctx, http.MethodPut, "/api/queue/clear", nil, nil)
}

func (d *Driver) SetVolume(ctx context.Context, volume float64) error {
	if !(volume >= 0 && volume <= 1) {
		return errors.Join(target.ErrInvalid, errors.New("volume goes from 0 to 1"))
	}
	return d.call(ctx, http.MethodPut, "/api/player/volume?volume="+strconv.Itoa(int(math.Round(volume*100))), nil, nil)
}

// Playback tells what OwnTone is on. A stopped OwnTone with a queue waits at
// the start of its first item.
func (d *Driver) Playback(ctx context.Context) (target.Playback, error) {
	var p player
	if err := d.call(ctx, http.MethodGet, "/api/player", nil, &p); err != nil {
		return target.Playback{}, err
	}
	queue, err := d.queue(ctx)
	if err != nil {
		return target.Playback{}, err
	}
	playback := target.Playback{State: target.StateIdle, Volume: float64(min(max(p.Volume, 0), 100)) / 100}
	on, ok := current(p, queue)
	if !ok {
		return playback, nil
	}
	playback.URI, playback.DurationMs = on.URI, on.LengthMs
	playback.State = target.StatePaused
	if p.State == "play" {
		playback.State = target.StatePlaying
	}
	if p.State != "stop" {
		playback.PositionMs = p.ProgressMs
	}
	return playback, nil
}

// Watch follows the notifications of OwnTone, which come over a WebSocket on
// a port of its own.
func (d *Driver) Watch(ctx context.Context, changed func()) error {
	var config struct {
		WebsocketPort int `json:"websocket_port"`
	}
	if err := d.call(ctx, http.MethodGet, "/api/config", nil, &config); err != nil {
		return err
	}
	address, err := url.Parse(d.baseURL)
	if err != nil {
		return errors.Join(target.ErrUnavailable, err)
	}
	address.Scheme = map[string]string{"https": "wss"}[address.Scheme]
	if address.Scheme == "" {
		address.Scheme = "ws"
	}
	if config.WebsocketPort > 0 {
		address.Host = net.JoinHostPort(address.Hostname(), strconv.Itoa(config.WebsocketPort))
	} else {
		address.Path = "/ws"
	}
	conn, _, err := websocket.Dial(ctx, address.String(), &websocket.DialOptions{
		Subprotocols: []string{"notify"},
		HTTPClient:   &http.Client{CheckRedirect: d.http.CheckRedirect},
	})
	if err != nil {
		return errors.Join(target.ErrUnavailable, fmt.Errorf("owntone: notifications: %w", err))
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(maxAnswer)
	subscribe := []byte(`{"notify":["player","queue","volume","outputs"]}`)
	if err := conn.Write(ctx, websocket.MessageText, subscribe); err != nil {
		return errors.Join(target.ErrUnavailable, err)
	}
	for {
		if _, _, err := conn.Read(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return errors.Join(target.ErrUnavailable, err)
		}
		changed()
	}
}
