package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Device is one entry of CAST_OWNTONE_URLS or CAST_MPD_ADDRS.
type Device struct {
	// ID names the device in the API: its kind, and its name when it has one.
	ID string
	// Name is what users see, empty when the entry gives none.
	Name string
	// Addr is the URL of an OwnTone, or host and port of an MPD.
	Addr string
	// Password is the one of an MPD, empty when it asks for none.
	Password string
}

// OwnTones reads the entries of CAST_OWNTONE_URLS: "http://owntone:3689", or "Home=http://owntone:3689".
func (c OwnTone) OwnTones() ([]Device, error) {
	return devices("owntone", "CAST_OWNTONE_URLS", c.URLs, func(d *Device) error {
		u, err := url.Parse(d.Addr)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return errors.New("the address must be a http(s) URL without credentials, query or fragment")
		}
		d.Addr = strings.TrimRight(d.Addr, "/")
		return nil
	})
}

// MPDs reads the entries of CAST_MPD_ADDRS: "mpd:6600", "Home=mpd:6600", or with
// a password as MPD itself writes it, "Home=secret@mpd:6600".
func (c MPD) MPDs() ([]Device, error) {
	return devices("mpd", "CAST_MPD_ADDRS", c.Addrs, func(d *Device) error {
		if at := strings.LastIndex(d.Addr, "@"); at >= 0 {
			d.Password, d.Addr = d.Addr[:at], d.Addr[at+1:]
		}
		if d.Addr == "" {
			return errors.New("the address is missing")
		}
		return nil
	})
}

// devices never puts an entry into an error: it can hold a password.
func devices(kind, variable string, entries []string, address func(*Device) error) ([]Device, error) {
	found := []Device{}
	ids := map[string]bool{}
	for i, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		d := Device{Addr: entry}
		if name, addr, named := strings.Cut(entry, "="); named && !strings.Contains(name, "://") {
			d.Name, d.Addr = strings.TrimSpace(name), strings.TrimSpace(addr)
		}
		if err := address(&d); err != nil {
			return nil, fmt.Errorf("opencloud-cast: %s, entry %d: %w", variable, i+1, err)
		}
		d.ID = kind
		if slug := slug(d.Name); slug != "" {
			d.ID += "-" + slug
		}
		if ids[d.ID] {
			return nil, fmt.Errorf("opencloud-cast: %s, entry %d: give every device a name of its own, like 'Home=…'", variable, i+1)
		}
		ids[d.ID] = true
		found = append(found, d)
	}
	return found, nil
}

// slug keeps the letters and digits of ASCII, so that an ID fits into a path as it is.
func slug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
		} else {
			dash = true
		}
	}
	return b.String()
}
