package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestMPDs(t *testing.T) {
	got, err := MPD{Addrs: []string{"mpd:6600", " Home = secret@home:6600 ", "", "Living room=p@ss=w@rd@10.0.0.2:6600"}}.MPDs()
	if err != nil {
		t.Fatal(err)
	}
	want := []Device{
		{ID: "mpd", Addr: "mpd:6600"},
		{ID: "mpd-home", Name: "Home", Addr: "home:6600", Password: "secret"},
		{ID: "mpd-living-room", Name: "Living room", Addr: "10.0.0.2:6600", Password: "p@ss=w@rd"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestOwnTones(t *testing.T) {
	got, err := OwnTone{URLs: []string{"http://owntone:3689/", "Büro=https://office.example"}}.OwnTones()
	if err != nil {
		t.Fatal(err)
	}
	want := []Device{
		{ID: "owntone", Addr: "http://owntone:3689"},
		{ID: "owntone-b-ro", Name: "Büro", Addr: "https://office.example"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDevicesThatCannotBe(t *testing.T) {
	for name, read := range map[string]func() ([]Device, error){
		"two MPDs without a name":   MPD{Addrs: []string{"a:6600", "b:6600"}}.MPDs,
		"two MPDs of one name":      MPD{Addrs: []string{"Home=a:6600", "home=b:6600"}}.MPDs,
		"an MPD without an address": MPD{Addrs: []string{"Home=topsecret@"}}.MPDs,
		"an OwnTone with a query":   OwnTone{URLs: []string{"http://owntone:3689?topsecret"}}.OwnTones,
		"an OwnTone with a user":    OwnTone{URLs: []string{"http://user:topsecret@owntone:3689"}}.OwnTones,
		"an OwnTone that is no URL": OwnTone{URLs: []string{"Home=owntone:3689"}}.OwnTones,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := read()
			if err == nil {
				t.Fatal("got no error")
			}
			if strings.Contains(err.Error(), "topsecret") {
				t.Errorf("the error holds what the entry held: %v", err)
			}
		})
	}
}
