// Package mpd drives a Music Player Daemon over its protocol. MPD plays on the
// outputs of its host, which the driver shows as rooms. They share one volume.
package mpd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/dschmidt/opencloud-cast/backend/internal/target"
)

const timeout = 5 * time.Second

// Driver talks to the MPD at one address, which the admin configured.
type Driver struct {
	addr     string
	password string
}

var _ target.Driver = (*Driver)(nil)

// New returns the driver for the MPD at addr, like mpd:6600.
func New(addr, password string) *Driver {
	return &Driver{addr: addr, password: password}
}

type conn struct {
	net.Conn
	lines *bufio.Reader
}

func (d *Driver) dial(ctx context.Context) (*conn, error) {
	dialer := net.Dialer{Timeout: timeout}
	raw, err := dialer.DialContext(ctx, "tcp", d.addr)
	if err != nil {
		return nil, errors.Join(target.ErrUnavailable, err)
	}
	c := &conn{Conn: raw, lines: bufio.NewReaderSize(raw, maxLine)}
	_ = raw.SetDeadline(time.Now().Add(timeout))
	greeting, err := c.line()
	if err != nil || !strings.HasPrefix(greeting, "OK MPD") {
		_ = raw.Close()
		return nil, errors.Join(target.ErrUnavailable, errors.New("mpd: no MPD answers at the address"))
	}
	if d.password != "" {
		if _, err := c.ask("password " + quote(d.password)); err != nil {
			_ = raw.Close()
			return nil, err
		}
	}
	return c, nil
}

// quote writes an argument as MPD reads it.
// maxLine is the longest line an MPD may answer with.
const maxLine = 64 << 10

// line reads one line. A longer one than maxLine is an error: what answers
// then is no MPD.
func (c *conn) line() (string, error) {
	line, err := c.lines.ReadSlice('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(line), "\n"), nil
}

func quote(argument string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(argument) + `"`
}

// ask sends one command and returns the pairs of its answer, in their order.
func (c *conn) ask(command string) ([][2]string, error) {
	if strings.ContainsAny(command, "\r\n") {
		return nil, errors.Join(target.ErrInvalid, errors.New("mpd: a command is one line"))
	}
	if _, err := c.Write([]byte(command + "\n")); err != nil {
		return nil, errors.Join(target.ErrUnavailable, err)
	}
	var pairs [][2]string
	for {
		line, err := c.line()
		if err != nil {
			return nil, errors.Join(target.ErrUnavailable, err)
		}
		switch {
		case line == "OK":
			return pairs, nil
		case strings.HasPrefix(line, "ACK "):
			return nil, errors.Join(target.ErrUnavailable, fmt.Errorf("mpd: %s", line))
		}
		if key, value, ok := strings.Cut(line, ": "); ok {
			pairs = append(pairs, [2]string{key, value})
		}
	}
}

// run sends the commands over one connection and returns the answer of the last one.
func (d *Driver) run(ctx context.Context, commands ...string) ([][2]string, error) {
	c, err := d.dial(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = c.Close() }()
	var answer [][2]string
	for _, command := range commands {
		_ = c.SetDeadline(time.Now().Add(timeout))
		if answer, err = c.ask(command); err != nil {
			return nil, err
		}
	}
	return answer, nil
}

func get(pairs [][2]string, key string) string {
	for _, pair := range pairs {
		if pair[0] == key {
			return pair[1]
		}
	}
	return ""
}

// Name is empty: MPD has no name of its own.
func (d *Driver) Name(ctx context.Context) (string, error) {
	_, err := d.run(ctx, "ping")
	return "", err
}

func volumeOf(status [][2]string) float64 {
	percent, err := strconv.Atoi(get(status, "volume"))
	if err != nil || percent < 0 {
		// an MPD without a mixer plays at full volume
		return 1
	}
	return float64(min(percent, 100)) / 100
}

// Rooms are the outputs of MPD. It has one volume for all of them.
func (d *Driver) Rooms(ctx context.Context) ([]target.Room, error) {
	c, err := d.dial(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = c.Close() }()
	status, err := c.ask("status")
	if err != nil {
		return nil, err
	}
	outputs, err := c.ask("outputs")
	if err != nil {
		return nil, err
	}
	rooms := []target.Room{}
	for _, pair := range outputs {
		switch pair[0] {
		case "outputid":
			rooms = append(rooms, target.Room{ID: pair[1], Type: "local", Volume: volumeOf(status), InSync: true})
		case "outputname":
			if len(rooms) > 0 {
				rooms[len(rooms)-1].Name = pair[1]
			}
		case "outputenabled":
			if len(rooms) > 0 {
				rooms[len(rooms)-1].Selected = pair[1] == "1"
			}
		}
	}
	return rooms, nil
}

func (d *Driver) SetRoom(ctx context.Context, id string, change target.RoomChange) error {
	if err := change.Validate(); err != nil {
		return err
	}
	if _, err := strconv.Atoi(id); err != nil {
		return target.ErrNoSuchRoom
	}
	if change.OffsetMs != nil && *change.OffsetMs != 0 {
		return errors.Join(target.ErrInvalid, errors.New("MPD plays all its outputs at the same time"))
	}
	var commands []string
	if change.Selected != nil {
		commands = append(commands, map[bool]string{true: "enableoutput ", false: "disableoutput "}[*change.Selected]+id)
	}
	if change.Volume != nil {
		commands = append(commands, setVolume(*change.Volume))
	}
	if len(commands) == 0 {
		return nil
	}
	_, err := d.run(ctx, commands...)
	if err != nil && strings.Contains(err.Error(), "No such audio output") {
		return target.ErrNoSuchRoom
	}
	return err
}

func setVolume(volume float64) string {
	return "setvol " + strconv.Itoa(int(math.Round(volume*100)))
}

func add(uris []string) ([]string, error) {
	commands := make([]string, 0, len(uris))
	for _, uri := range uris {
		if uri == "" || strings.ContainsAny(uri, "\r\n") {
			return nil, errors.Join(target.ErrInvalid, errors.New("MPD takes no such address"))
		}
		commands = append(commands, "add "+quote(uri))
	}
	return commands, nil
}

// Load replaces the queue. MPD drops what it played, so its queue only ever
// holds what is still to come, and an empty one means it is through.
func (d *Driver) Load(ctx context.Context, uris []string, start bool) error {
	added, err := add(uris)
	if err != nil {
		return err
	}
	commands := append([]string{"consume 1", "random 0", "repeat 0", "single 0", "stop", "clear"}, added...)
	if start && len(uris) > 0 {
		commands = append(commands, "play 0")
	}
	_, err = d.run(ctx, commands...)
	return err
}

// SetUpcoming removes what follows the current item and adds the addresses.
func (d *Driver) SetUpcoming(ctx context.Context, uris []string) error {
	added, err := add(uris)
	if err != nil {
		return err
	}
	status, err := d.run(ctx, "status")
	if err != nil {
		return err
	}
	var commands []string
	length, _ := strconv.Atoi(get(status, "playlistlength"))
	// a stopped MPD starts with the first item of its queue
	on, _ := strconv.Atoi(get(status, "song"))
	if length > on+1 {
		commands = append(commands, fmt.Sprintf("delete %d:", on+1))
	}
	if commands = append(commands, added...); len(commands) == 0 {
		return nil
	}
	_, err = d.run(ctx, commands...)
	return err
}

func (d *Driver) Resume(ctx context.Context) error {
	status, err := d.run(ctx, "status")
	if err != nil {
		return err
	}
	command := "play"
	if get(status, "state") == "pause" {
		command = "pause 0"
	}
	_, err = d.run(ctx, command)
	return err
}

func (d *Driver) Pause(ctx context.Context) error {
	_, err := d.run(ctx, "pause 1")
	return err
}

func (d *Driver) Seek(ctx context.Context, positionMs int) error {
	_, err := d.run(ctx, "seekcur "+strconv.FormatFloat(float64(max(positionMs, 0))/1000, 'f', 3, 64))
	return err
}

func (d *Driver) Stop(ctx context.Context) error {
	_, err := d.run(ctx, "stop", "clear")
	return err
}

func (d *Driver) SetVolume(ctx context.Context, volume float64) error {
	if !(volume >= 0 && volume <= 1) {
		return errors.Join(target.ErrInvalid, errors.New("volume goes from 0 to 1"))
	}
	_, err := d.run(ctx, setVolume(volume))
	return err
}

func millis(seconds string) int {
	value, _ := strconv.ParseFloat(seconds, 64)
	return int(math.Round(value * 1000))
}

// Playback tells what MPD is on. A stopped MPD with a queue waits at the start
// of its first item.
func (d *Driver) Playback(ctx context.Context) (target.Playback, error) {
	c, err := d.dial(ctx)
	if err != nil {
		return target.Playback{}, err
	}
	defer func() { _ = c.Close() }()
	status, err := c.ask("status")
	if err != nil {
		return target.Playback{}, err
	}
	playback := target.Playback{State: target.StateIdle, Volume: volumeOf(status)}
	if get(status, "playlistlength") == "" || get(status, "playlistlength") == "0" {
		return playback, nil
	}
	on := get(status, "song")
	if on == "" {
		on = "0"
	}
	item, err := c.ask("playlistinfo " + on)
	if err != nil || get(item, "file") == "" {
		return playback, err
	}
	playback.URI = get(item, "file")
	playback.State = target.StatePaused
	if get(status, "state") == "play" {
		playback.State = target.StatePlaying
	}
	if get(status, "state") != "stop" {
		playback.PositionMs = millis(get(status, "elapsed"))
		playback.DurationMs = millis(get(status, "duration"))
	}
	return playback, nil
}

// Watch waits on a connection of its own for what MPD tells about.
func (d *Driver) Watch(ctx context.Context, changed func()) error {
	c, err := d.dial(ctx)
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = c.Close() })
	defer stop()
	defer func() { _ = c.Close() }()
	for {
		_ = c.SetDeadline(time.Time{})
		if _, err := c.ask("idle player playlist mixer output options"); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		changed()
	}
}
