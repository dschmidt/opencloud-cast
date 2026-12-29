package mpd

import (
	"bufio"
	"context"
	"errors"
	"net"
	"strings"
	"sync"
	"testing"

	"github.com/dschmidt/opencloud-cast/backend/internal/target"
)

// daemon is an MPD that answers what the test tells it to, and keeps what it was asked.
type daemon struct {
	addr string

	mu      sync.Mutex
	answers map[string]string
	asked   []string
}

func startDaemon(t *testing.T, answers map[string]string) *daemon {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	d := &daemon{addr: listener.Addr().String(), answers: answers}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go d.serve(conn)
		}
	}()
	return d
}

func (d *daemon) serve(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	_, _ = conn.Write([]byte("OK MPD 0.25.0\n"))
	lines := bufio.NewScanner(conn)
	for lines.Scan() {
		command := lines.Text()
		d.mu.Lock()
		d.asked = append(d.asked, command)
		answer, known := d.answers[command]
		d.mu.Unlock()
		switch {
		case strings.HasPrefix(answer, "ACK"):
			_, _ = conn.Write([]byte(answer + "\n"))
		case known:
			_, _ = conn.Write([]byte(answer + "OK\n"))
		default:
			_, _ = conn.Write([]byte("OK\n"))
		}
	}
}

func (d *daemon) commands() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return strings.Join(d.asked, " | ")
}

func TestRoomsAreTheOutputsWithTheOneVolumeOfMPD(t *testing.T) {
	d := startDaemon(t, map[string]string{
		"status":  "volume: 40\nstate: stop\n",
		"outputs": "outputid: 0\noutputname: Kitchen\nplugin: alsa\noutputenabled: 1\noutputid: 1\noutputname: Bath\nplugin: alsa\noutputenabled: 0\n",
	})

	rooms, err := New(d.addr, "").Rooms(context.Background())

	want := []target.Room{
		{ID: "0", Name: "Kitchen", Type: "local", Selected: true, Volume: 0.4, InSync: true},
		{ID: "1", Name: "Bath", Type: "local", Volume: 0.4, InSync: true},
	}
	if err != nil || len(rooms) != 2 || rooms[0] != want[0] || rooms[1] != want[1] {
		t.Errorf("got %+v, %v", rooms, err)
	}
}

func TestARoomIsSwitchedAndTakesNoOffset(t *testing.T) {
	d := startDaemon(t, nil)
	driver := New(d.addr, "")
	off, volume, offset := false, 0.25, 100

	if err := driver.SetRoom(context.Background(), "1", target.RoomChange{Selected: &off, Volume: &volume}); err != nil {
		t.Fatal(err)
	}
	if got := d.commands(); got != "disableoutput 1 | setvol 25" {
		t.Errorf("MPD got %s", got)
	}
	if err := driver.SetRoom(context.Background(), "1", target.RoomChange{OffsetMs: &offset}); !errors.Is(err, target.ErrInvalid) {
		t.Errorf("an offset answers %v", err)
	}
	if err := driver.SetRoom(context.Background(), "x; kill", target.RoomChange{Selected: &off}); !errors.Is(err, target.ErrNoSuchRoom) {
		t.Errorf("an ID that is no number answers %v", err)
	}
}

func TestLoadReplacesTheQueueAndWaitsUnlessToldToStart(t *testing.T) {
	d := startDaemon(t, nil)
	driver := New(d.addr, "")

	if err := driver.Load(context.Background(), []string{`https://cloud.test/a "b".mp3`, "https://cloud.test/c.mp3"}, false); err != nil {
		t.Fatal(err)
	}
	want := `consume 1 | random 0 | repeat 0 | single 0 | stop | clear | add "https://cloud.test/a \"b\".mp3" | add "https://cloud.test/c.mp3"`
	if got := d.commands(); got != want {
		t.Errorf("MPD got %s", got)
	}
	if err := driver.Load(context.Background(), []string{"https://cloud.test/a.mp3"}, true); err != nil {
		t.Fatal(err)
	}
	if got := d.commands(); !strings.HasSuffix(got, `add "https://cloud.test/a.mp3" | play 0`) {
		t.Errorf("MPD got %s", got)
	}
}

func TestAnAddressCannotSmuggleInACommand(t *testing.T) {
	d := startDaemon(t, nil)

	err := New(d.addr, "").Load(context.Background(), []string{"https://cloud.test/a.mp3\nkill"}, true)

	if !errors.Is(err, target.ErrInvalid) || d.commands() != "" {
		t.Errorf("got %v, MPD got %q", err, d.commands())
	}
}

func TestUpcomingReplacesWhatFollowsTheCurrentItem(t *testing.T) {
	d := startDaemon(t, map[string]string{"status": "state: play\nsong: 0\nplaylistlength: 3\n"})

	if err := New(d.addr, "").SetUpcoming(context.Background(), []string{"https://cloud.test/n.mp3"}); err != nil {
		t.Fatal(err)
	}
	if got := d.commands(); got != `status | delete 1: | add "https://cloud.test/n.mp3"` {
		t.Errorf("MPD got %s", got)
	}
}

func TestPlaybackTellsWhatMPDIsOn(t *testing.T) {
	item := "file: https://cloud.test/a.mp3\nPos: 0\nId: 7\n"
	for name, test := range map[string]struct {
		status string
		want   target.Playback
	}{
		"playing": {
			status: "volume: 30\nstate: play\nsong: 0\nplaylistlength: 2\nelapsed: 12.345\nduration: 200.5\n",
			want:   target.Playback{State: target.StatePlaying, URI: "https://cloud.test/a.mp3", PositionMs: 12345, DurationMs: 200500, Volume: 0.3},
		},
		"paused": {
			status: "volume: 30\nstate: pause\nsong: 0\nplaylistlength: 2\nelapsed: 5\nduration: 200\n",
			want:   target.Playback{State: target.StatePaused, URI: "https://cloud.test/a.mp3", PositionMs: 5000, DurationMs: 200000, Volume: 0.3},
		},
		"stopped with a queue waits at its first item": {
			status: "volume: 30\nstate: stop\nplaylistlength: 2\n",
			want:   target.Playback{State: target.StatePaused, URI: "https://cloud.test/a.mp3", Volume: 0.3},
		},
		"without a queue it is idle, and without a mixer at full volume": {
			status: "volume: -1\nstate: stop\nplaylistlength: 0\n",
			want:   target.Playback{State: target.StateIdle, Volume: 1},
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := startDaemon(t, map[string]string{"status": test.status, "playlistinfo 0": item})
			got, err := New(d.addr, "").Playback(context.Background())
			if err != nil || got != test.want {
				t.Errorf("got %+v, %v", got, err)
			}
		})
	}
}

func TestResumeStartsAStoppedMPDAndUnpausesAPausedOne(t *testing.T) {
	stopped := startDaemon(t, map[string]string{"status": "state: stop\n"})
	paused := startDaemon(t, map[string]string{"status": "state: pause\n"})

	_ = New(stopped.addr, "").Resume(context.Background())
	_ = New(paused.addr, "").Resume(context.Background())

	if stopped.commands() != "status | play" || paused.commands() != "status | pause 0" {
		t.Errorf("stopped: %s, paused: %s", stopped.commands(), paused.commands())
	}
}

func TestThePasswordComesFirstAndARefusalIsUnavailable(t *testing.T) {
	d := startDaemon(t, map[string]string{"pause 1": "ACK [4@0] {pause} you don't have permission for \"pause\""})

	err := New(d.addr, `pass"word`).Pause(context.Background())

	if !errors.Is(err, target.ErrUnavailable) || d.commands() != `password "pass\"word" | pause 1` {
		t.Errorf("got %v, MPD got %s", err, d.commands())
	}
}

func TestNoMPDAtTheAddressIsUnavailable(t *testing.T) {
	listener, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := listener.Addr().String()
	_ = listener.Close()

	if _, err := New(addr, "").Playback(context.Background()); !errors.Is(err, target.ErrUnavailable) {
		t.Errorf("got %v", err)
	}
}

func TestWatchTellsWheneverMPDDoesSomethingElse(t *testing.T) {
	d := startDaemon(t, map[string]string{"idle player playlist mixer output options": "changed: player\n"})
	ctx, cancel := context.WithCancel(context.Background())
	heard := make(chan struct{}, 8)

	done := make(chan error, 1)
	go func() {
		done <- New(d.addr, "").Watch(ctx, func() {
			select {
			case heard <- struct{}{}:
			default:
			}
		})
	}()
	<-heard
	<-heard
	cancel()

	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("watch ends with %v", err)
	}
}

func TestWhatAnswersLikeNoMPDIsUnavailable(t *testing.T) {
	for name, outputs := range map[string]string{
		"a room without an ID":  "outputname: x\noutputenabled: 1\n",
		"a line without an end": "outputid: 0\noutputname: " + strings.Repeat("x", 2*maxLine) + "\n",
	} {
		d := New(startDaemon(t, map[string]string{"outputs": outputs}).addr, "")
		rooms, err := d.Rooms(context.Background())
		if len(rooms) != 0 {
			t.Errorf("%s: rooms %v", name, rooms)
		}
		if name == "a line without an end" && !errors.Is(err, target.ErrUnavailable) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
