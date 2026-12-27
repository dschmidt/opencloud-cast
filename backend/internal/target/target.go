// Package target describes what the service can play on, whatever kind of
// device is behind it.
package target

import (
	"context"
	"errors"
)

var (
	// ErrUnavailable is returned when the device does not answer, or not as expected.
	ErrUnavailable = errors.New("target: the device is not available")
	// ErrNoSuchRoom is returned for a room that the device does not know.
	ErrNoSuchRoom = errors.New("target: no such room")
	// ErrInvalid is returned for a change that no device accepts.
	ErrInvalid = errors.New("target: invalid change")
)

// MaxOffsetMs is how far a room can be moved against the others, in both directions.
const MaxOffsetMs = 2000

// Room is one place that a target plays in: a speaker, or a group that the
// device treats as one.
type Room struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Type is "airplay", "chromecast" or "local".
	Type string `json:"type"`
	// Selected says whether the room plays along.
	Selected bool `json:"selected"`
	// Volume goes from 0 to 1.
	Volume float64 `json:"volume"`
	// OffsetMs moves the room against the others, a positive value plays later.
	OffsetMs int `json:"offsetMs"`
	// InSync says whether the device keeps the room in time with the others
	// while it plays. Without it the room drifts, and the offset is a guess.
	InSync bool `json:"inSync"`
}

// RoomChange holds what to change about a room, nil leaves a value alone.
type RoomChange struct {
	Selected *bool    `json:"selected"`
	Volume   *float64 `json:"volume"`
	OffsetMs *int     `json:"offsetMs"`
}

// Validate checks the values that hold for every device.
func (c RoomChange) Validate() error {
	switch {
	case c.Selected == nil && c.Volume == nil && c.OffsetMs == nil:
		return errors.Join(ErrInvalid, errors.New("nothing to change"))
	case c.Volume != nil && !(*c.Volume >= 0 && *c.Volume <= 1):
		return errors.Join(ErrInvalid, errors.New("volume goes from 0 to 1"))
	case c.OffsetMs != nil && (*c.OffsetMs < -MaxOffsetMs || *c.OffsetMs > MaxOffsetMs):
		return errors.Join(ErrInvalid, errors.New("offsetMs goes from -2000 to 2000"))
	}
	return nil
}

// Driver talks to one device.
type Driver interface {
	// Name is what the device calls itself, empty when it has no name.
	Name(ctx context.Context) (string, error)
	Rooms(ctx context.Context) ([]Room, error)
	SetRoom(ctx context.Context, id string, change RoomChange) error
}
