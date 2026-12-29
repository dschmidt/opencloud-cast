package server

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/dschmidt/opencloud-cast/backend/internal/target"
)

const (
	// maxEntries is the entry a device is on and the one it goes on with.
	maxEntries = 2
	// maxStream ends a stream of events, so that its client has to show again
	// that it may use the devices.
	maxStream = 10 * time.Minute
	// resync is how often a watched device is asked without a notification.
	resync = 15 * time.Second
	// maxMisses is how often in a row a watched device may not answer before
	// its listeners hear that it is gone.
	maxMisses = 2
)

// Entry is something to play, as a client hands it over.
type Entry struct {
	// ID is how the client names the entry, the state names it the same way.
	ID string `json:"id"`
	// URL is a signed address of a file in OpenCloud, or the address of a
	// stream in the internet, like the one of a radio station.
	URL string `json:"url"`
}

// PlaybackState is what a device does, as the API shows it.
type PlaybackState struct {
	// EntryID names the entry the device is on, or the one it ended with.
	EntryID string `json:"entryId,omitempty"`
	// Status is "idle", "loading", "playing", "paused", "ended" or "failed".
	Status     string  `json:"status"`
	PositionMs int     `json:"positionMs"`
	DurationMs int     `json:"durationMs"`
	Volume     float64 `json:"volume"`
	// Upcoming names the entries that follow by themselves.
	Upcoming []string `json:"upcoming"`
	// Seq counts the states of this run of the service, which Run names: a
	// client that gets states on two ways keeps the one with the higher number.
	Seq uint64 `json:"seq"`
	Run string `json:"run"`
}

type held struct {
	Entry
	ticket string
}

// player holds what one device plays for a client. The device never gets a
// signed address: it gets a ticket, which only leads there while the entry is held.
type player struct {
	device    *Device
	ticketURL string

	// commands holds one command or one look at the device at a time
	commands sync.Mutex
	mu       sync.Mutex
	entries  []held
	// seen says that the device was on the first entry
	seen bool
	// startAt is where a device that waits goes on from
	startAtMs int
	// starting says that the device was told to play and did not get there yet
	starting bool
	// roomless says that no room was on when the device was last asked: it
	// takes entries then, and plays nothing
	roomless bool
	// misses counts the looks in a row that the device did not answer
	misses      int
	state       PlaybackState
	rooms       []target.Room
	subscribers map[chan struct{}]struct{}
	stopWatch   context.CancelFunc
}

func newTicket() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (p *player) uri(h held) string { return p.ticketURL + h.ticket }

func (p *player) hold(entries []Entry) ([]held, []string, error) {
	holds, uris := []held{}, []string{}
	for _, e := range entries {
		ticket, err := newTicket()
		if err != nil {
			return nil, nil, err
		}
		h := held{Entry: e, ticket: ticket}
		holds, uris = append(holds, h), append(uris, p.uri(h))
	}
	return holds, uris, nil
}

// redeem returns the signed address behind a ticket.
func (p *player) redeem(ticket string) (string, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, h := range p.entries {
		if subtle.ConstantTimeCompare([]byte(h.ticket), []byte(ticket)) == 1 {
			return h.URL, true
		}
	}
	return "", false
}

// refresh asks the device and tells the subscribers when something changed.
// The caller holds commands.
func (p *player) refresh(ctx context.Context) (PlaybackState, error) {
	playback, err := p.device.Driver.Playback(ctx)
	if err != nil {
		return PlaybackState{}, err
	}
	rooms, roomsErr := p.device.Driver.Rooms(ctx)
	state, startAt := p.follow(playback, rooms, roomsErr == nil)
	if startAt < 0 {
		return state, nil
	}
	// a room got switched on while the device was to play: now it can
	if err := p.device.Driver.Resume(ctx); err != nil {
		return state, nil
	}
	if startAt > 0 {
		_ = p.device.Driver.Seek(ctx, startAt)
	}
	return state, nil
}

func anyRoomOn(rooms []target.Room) bool {
	for _, room := range rooms {
		if room.Selected {
			return true
		}
	}
	return false
}

// follow takes what the device tells and says what that means for the entries.
// It returns where to start playback at, in ms, when it is time to try that
// again, and -1 otherwise.
func (p *player) follow(playback target.Playback, rooms []target.Room, hasRooms bool) (PlaybackState, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	startAt := -1
	state := PlaybackState{Status: target.StateIdle, Volume: playback.Volume, Upcoming: []string{}, Run: p.state.Run}
	on := -1
	for i, h := range p.entries {
		if playback.URI != "" && p.uri(h) == playback.URI {
			on = i
		}
	}
	switch {
	case on >= 0:
		if on > 0 {
			p.startAtMs = 0
		}
		p.entries, p.seen = p.entries[on:], true
		state.EntryID, state.Status = p.entries[0].ID, playback.State
		state.PositionMs, state.DurationMs = playback.PositionMs, playback.DurationMs
		if playback.State == target.StatePaused && p.startAtMs > 0 {
			state.PositionMs = p.startAtMs
		}
		switch {
		case playback.State == target.StatePlaying:
			p.starting = false
		case p.starting:
			state.Status = "loading"
			if hasRooms && p.roomless && anyRoomOn(rooms) {
				startAt, p.startAtMs = p.startAtMs, 0
			}
		}
		for _, h := range p.entries[1:] {
			state.Upcoming = append(state.Upcoming, h.ID)
		}
	case len(p.entries) > 0 && playback.State == target.StateIdle:
		// the device holds nothing any more: it is through, or it could not fetch the entry
		state.EntryID, state.Status = p.entries[len(p.entries)-1].ID, "ended"
		if !p.seen {
			state.EntryID, state.Status = p.entries[0].ID, "failed"
		}
		p.entries = nil
	case len(p.entries) > 0:
		// someone else put something on the device
		p.entries = nil
	}
	changed := false
	state.Seq = p.state.Seq
	if !reflect.DeepEqual(state, p.state) {
		state.Seq++
		p.state, changed = state, true
	}
	if hasRooms {
		p.roomless = !anyRoomOn(rooms)
	}
	if hasRooms && !reflect.DeepEqual(rooms, p.rooms) {
		p.rooms, changed = rooms, true
	}
	if changed {
		p.tell()
	}
	return state, startAt
}

// tell wakes the subscribers. The caller holds mu.
func (p *player) tell() {
	for subscriber := range p.subscribers {
		select {
		case subscriber <- struct{}{}:
		default:
		}
	}
}

// looked notes whether the device answered a look, and tells the subscribers
// when it is gone or back.
func (p *player) looked(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	was := p.misses >= maxMisses
	if p.misses = p.misses + 1; err == nil {
		p.misses = 0
	}
	if was != (p.misses >= maxMisses) {
		p.tell()
	}
}

// subscribe tells whenever the device does something else than before. While
// someone listens, the player follows the device.
func (p *player) subscribe() (<-chan struct{}, func()) {
	events := make(chan struct{}, 1)
	p.mu.Lock()
	p.subscribers[events] = struct{}{}
	if p.stopWatch == nil {
		ctx, cancel := context.WithCancel(context.Background())
		p.stopWatch = cancel
		go p.watch(ctx)
	}
	p.mu.Unlock()
	return events, func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		delete(p.subscribers, events)
		if len(p.subscribers) == 0 && p.stopWatch != nil {
			p.stopWatch()
			p.stopWatch = nil
		}
	}
}

func (p *player) snapshot() (PlaybackState, []target.Room, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state, p.rooms, p.misses < maxMisses
}

func (p *player) watch(ctx context.Context) {
	look := func() {
		p.commands.Lock()
		defer p.commands.Unlock()
		_, err := p.refresh(ctx)
		if ctx.Err() == nil {
			p.looked(err)
		}
	}
	go func() {
		ticker := time.NewTicker(resync)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				look()
			}
		}
	}()
	for ctx.Err() == nil {
		look()
		_ = p.device.Driver.Watch(ctx, look)
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
}

// mediaURL checks that an address leads to a file of the OpenCloud of this
// service and carries a signature. The service never fetches it, but the
// device does, and a device sits in a network that clients must not reach into.
func (s *Server) mediaURL(raw string) error {
	address, err := url.Parse(raw)
	base, baseErr := url.Parse(s.options.OpenCloudURL)
	switch {
	case err != nil || baseErr != nil || base.Host == "":
		return errors.New("the address is not valid")
	case address.Scheme != base.Scheme || address.Host != base.Host || address.User != nil:
		return errors.New("the address does not belong to this OpenCloud")
	case !strings.HasPrefix(address.Path, "/dav/spaces/") && !strings.HasPrefix(address.Path, "/remote.php/dav/spaces/"):
		return errors.New("the address is not the one of a file")
	case strings.Contains(address.Path, "/../") || strings.HasSuffix(address.Path, "/.."):
		return errors.New("the address is not the one of a file")
	case address.Query().Get("OC-Signature") == "":
		return errors.New("the address is not signed")
	}
	return nil
}

// ownURL says whether an address leads to the host of the OpenCloud of this
// service, whatever port and scheme it names: nothing but a signed address of
// a file is taken for that host. A name is the same in capitals and with a
// dot at its end.
func (s *Server) ownURL(raw string) bool {
	address, err := url.Parse(raw)
	base, baseErr := url.Parse(s.options.OpenCloudURL)
	return err == nil && baseErr == nil && hostname(address) == hostname(base)
}

func hostname(address *url.URL) string {
	return strings.TrimSuffix(strings.ToLower(address.Hostname()), ".")
}

func (s *Server) checkEntries(entries []Entry, most int) error {
	if len(entries) > most {
		return fmt.Errorf("at most %d entries", most)
	}
	ids := map[string]bool{}
	for _, e := range entries {
		if e.ID == "" || len(e.ID) > 128 || ids[e.ID] {
			return errors.New("every entry needs an id of its own")
		}
		ids[e.ID] = true
		if s.ownURL(e.URL) {
			if err := s.mediaURL(e.URL); err != nil {
				return fmt.Errorf("entry %s: %w", e.ID, err)
			}
		} else if err := streamURL(e.URL); err != nil {
			return fmt.Errorf("entry %s: %w", e.ID, err)
		}
	}
	return nil
}

func (s *Server) playerOf(w http.ResponseWriter, r *http.Request) *player {
	p := s.players[chi.URLParam(r, "target")]
	if p == nil {
		writeError(w, http.StatusNotFound, "no such device")
	}
	return p
}

func decode(w http.ResponseWriter, r *http.Request, into any) bool {
	decoder := json.NewDecoder(io.LimitReader(r.Body, 16*maxBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		writeError(w, http.StatusBadRequest, "the body is not the JSON this endpoint takes")
		return false
	}
	return true
}

// command runs do on the device and answers with what the device does then.
func (s *Server) command(w http.ResponseWriter, r *http.Request, p *player, do func(ctx context.Context) error) {
	p.commands.Lock()
	defer p.commands.Unlock()
	err := do(r.Context())
	var state PlaybackState
	if err == nil {
		state, err = p.refresh(r.Context())
	}
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, state)
	case errors.Is(err, target.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		s.logger.Warn().Err(err).Str("device", p.device.ID).Msg("the device did not answer")
		writeError(w, http.StatusBadGateway, "the device did not answer as expected")
	}
}

// loadPlayback replaces what the device plays.
func (s *Server) loadPlayback(w http.ResponseWriter, r *http.Request) {
	p := s.playerOf(w, r)
	if p == nil {
		return
	}
	var body struct {
		Entries    []Entry `json:"entries"`
		PositionMs int     `json:"positionMs"`
		Autoplay   bool    `json:"autoplay"`
	}
	if !decode(w, r, &body) {
		return
	}
	if err := s.checkEntries(body.Entries, maxEntries); err != nil || len(body.Entries) == 0 || body.PositionMs < 0 {
		writeError(w, http.StatusBadRequest, "entries: one or two, each with an id and a signed address of a file in this OpenCloud or the address of a stream")
		return
	}
	s.command(w, r, p, func(ctx context.Context) error {
		holds, uris, err := p.hold(body.Entries)
		if err != nil {
			return err
		}
		// the device fetches the entries while it loads them, so the tickets have to be good before
		p.mu.Lock()
		p.entries, p.seen, p.startAtMs, p.starting = holds, false, 0, body.Autoplay
		p.mu.Unlock()
		if err := p.device.Driver.Load(ctx, uris, body.Autoplay); err != nil {
			return err
		}
		if body.PositionMs == 0 {
			return nil
		}
		// a device that did not start cannot seek, without a room for example: it starts there later
		if body.Autoplay && p.device.Driver.Seek(ctx, body.PositionMs) == nil {
			return nil
		}
		p.mu.Lock()
		p.startAtMs = body.PositionMs
		p.mu.Unlock()
		return nil
	})
}

// setUpcoming replaces what follows the entry the device is on.
func (s *Server) setUpcoming(w http.ResponseWriter, r *http.Request) {
	p := s.playerOf(w, r)
	if p == nil {
		return
	}
	var body struct {
		Entries []Entry `json:"entries"`
	}
	if !decode(w, r, &body) {
		return
	}
	if err := s.checkEntries(body.Entries, maxEntries-1); err != nil {
		writeError(w, http.StatusBadRequest, "entries: at most one, with an id and a signed address of a file in this OpenCloud or the address of a stream")
		return
	}
	s.command(w, r, p, func(ctx context.Context) error {
		holds, uris, err := p.hold(body.Entries)
		if err != nil {
			return err
		}
		p.mu.Lock()
		if len(p.entries) == 0 {
			p.mu.Unlock()
			return errors.Join(target.ErrInvalid, errors.New("the device is on nothing that something could follow"))
		}
		p.entries = append(p.entries[:1:1], holds...)
		p.mu.Unlock()
		return p.device.Driver.SetUpcoming(ctx, uris)
	})
}

func (s *Server) playbackCommand(do func(ctx context.Context, p *player) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if p := s.playerOf(w, r); p != nil {
			s.command(w, r, p, func(ctx context.Context) error { return do(ctx, p) })
		}
	}
}

func (s *Server) getPlayback() http.HandlerFunc {
	return s.playbackCommand(func(context.Context, *player) error { return nil })
}

func (s *Server) play() http.HandlerFunc {
	return s.playbackCommand(func(ctx context.Context, p *player) error {
		if err := p.device.Driver.Resume(ctx); err != nil {
			return err
		}
		p.mu.Lock()
		startAt := p.startAtMs
		p.startAtMs, p.starting = 0, true
		p.mu.Unlock()
		if startAt > 0 {
			return p.device.Driver.Seek(ctx, startAt)
		}
		return nil
	})
}

func (s *Server) pause() http.HandlerFunc {
	return s.playbackCommand(func(ctx context.Context, p *player) error {
		p.mu.Lock()
		p.starting = false
		p.mu.Unlock()
		return p.device.Driver.Pause(ctx)
	})
}

func (s *Server) stop() http.HandlerFunc {
	return s.playbackCommand(func(ctx context.Context, p *player) error {
		p.mu.Lock()
		p.entries, p.startAtMs, p.starting = nil, 0, false
		p.mu.Unlock()
		return p.device.Driver.Stop(ctx)
	})
}

func (s *Server) seek(w http.ResponseWriter, r *http.Request) {
	p := s.playerOf(w, r)
	if p == nil {
		return
	}
	var body struct {
		PositionMs *int `json:"positionMs"`
	}
	if !decode(w, r, &body) {
		return
	}
	if body.PositionMs == nil || *body.PositionMs < 0 {
		writeError(w, http.StatusBadRequest, "positionMs: a position from 0")
		return
	}
	s.command(w, r, p, func(ctx context.Context) error {
		p.mu.Lock()
		p.startAtMs = 0
		p.mu.Unlock()
		return p.device.Driver.Seek(ctx, *body.PositionMs)
	})
}

func (s *Server) setVolume(w http.ResponseWriter, r *http.Request) {
	p := s.playerOf(w, r)
	if p == nil {
		return
	}
	var body struct {
		Volume *float64 `json:"volume"`
	}
	if !decode(w, r, &body) {
		return
	}
	if body.Volume == nil {
		writeError(w, http.StatusBadRequest, "volume: from 0 to 1")
		return
	}
	s.command(w, r, p, func(ctx context.Context) error { return p.device.Driver.SetVolume(ctx, *body.Volume) })
}

// playbackEvents streams the state of the device whenever it changes.
func (s *Server) playbackEvents(w http.ResponseWriter, r *http.Request) {
	p := s.playerOf(w, r)
	if p == nil {
		return
	}
	events, unsubscribe := p.subscribe()
	defer unsubscribe()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	stream := http.NewResponseController(w)
	end := time.NewTimer(maxStream)
	defer end.Stop()
	var sentSeq uint64
	var sentRooms []target.Room
	sentAvailable := true
	send := func(name string, data any) bool {
		body, err := json.Marshal(data)
		if err != nil {
			return false
		}
		_ = stream.SetWriteDeadline(time.Now().Add(writeTimeout))
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, body); err != nil {
			return false
		}
		return stream.Flush() == nil
	}
	for first := true; ; first = false {
		state, rooms, available := p.snapshot()
		if available != sentAvailable {
			if sentAvailable = available; !send("available", available) {
				return
			}
		}
		if first || state.Seq != sentSeq {
			if sentSeq = state.Seq; !send("playback", state) {
				return
			}
		}
		if rooms != nil && !reflect.DeepEqual(rooms, sentRooms) {
			if sentRooms = rooms; !send("rooms", rooms) {
				return
			}
		}
		select {
		case <-r.Context().Done():
			return
		case <-end.C:
			return
		case <-events:
		}
	}
}

// redeemTicket sends a device on to the signed address of an entry, or hands
// it the stream of one. It takes no access token: the device has none, the
// ticket is what it got.
func (s *Server) redeemTicket(w http.ResponseWriter, r *http.Request) {
	for _, p := range s.players {
		if address, ok := p.redeem(chi.URLParam(r, "ticket")); ok {
			if !s.ownURL(address) {
				s.relay(w, r, address)
				return
			}
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Referrer-Policy", "no-referrer")
			http.Redirect(w, r, address, http.StatusFound)
			return
		}
	}
	writeError(w, http.StatusNotFound, "no such ticket")
}
