package server

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
	"unicode"
)

// errInside is returned for an address that is not one of the internet.
var errInside = errors.New("the address leads into a local network")

// outside says whether an address is one of the internet. A stream comes from
// an address that a user picked, and the service sits in a network that users
// must not reach into.
func outside(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	// IPv6 hands out addresses of the internet from one block, everything else
	// is special: translated IPv4 addresses for example, which lead anywhere
	if ip.Is6() && !internet6.Contains(ip) {
		return false
	}
	for _, prefix := range special {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

var internet6 = netip.MustParsePrefix("2000::/3")

// special are the blocks that the IANA registries of special-purpose addresses
// keep out of the internet, as far as the checks of netip do not know them,
// and the address that Azure serves its machines from.
var special = func() []netip.Prefix {
	var prefixes []netip.Prefix
	for _, prefix := range []string{
		"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15",
		"198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "168.63.129.16/32",
		"2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20",
	} {
		prefixes = append(prefixes, netip.MustParsePrefix(prefix))
	}
	return prefixes
}()

// writeTimeout is how long a client may take to read what it was sent.
const writeTimeout = 30 * time.Second

// streamClient fetches streams. It checks every address it connects to, after
// the name was resolved, so neither a redirect nor a name that resolves to
// something else the second time gets it inside.
func streamClient() *http.Client {
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			addrPort, err := netip.ParseAddrPort(address)
			if err != nil || !outside(addrPort.Addr()) {
				return errInside
			}
			return nil
		},
	}
	return &http.Client{
		Transport: &http.Transport{
			DialContext:           dialer.DialContext,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 15 * time.Second,
			DisableCompression:    true,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			return streamURL(req.URL.String())
		},
	}
}

// streamURL checks what can be told about the address of a stream without
// connecting to it.
func streamURL(raw string) error {
	address, err := url.Parse(raw)
	switch {
	case err != nil || address.Host == "":
		return errors.New("the address is not valid")
	case address.Scheme != "http" && address.Scheme != "https":
		return errors.New("a stream comes over http or https")
	case address.User != nil:
		return errors.New("the address must not carry a password")
	case strings.ContainsFunc(address.Hostname(), func(r rune) bool { return r > unicode.MaxASCII }):
		// a name with other letters can look like a different one than it is
		return errors.New("the name of the host is not written in ASCII")
	}
	if ip, err := netip.ParseAddr(address.Hostname()); err == nil && !outside(ip) {
		return errInside
	}
	return nil
}

// forwarded are the headers of a stream that a device needs to play it.
var forwarded = []string{
	"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges",
	"Icy-Metaint", "Icy-Name", "Icy-Genre", "Icy-Br", "Icy-Description", "Icy-Url",
}

// relay hands a device the stream behind address. The device never learns the
// address, and never connects to it.
func (s *Server) relay(w http.ResponseWriter, r *http.Request, address string) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, address, nil)
	if err != nil {
		writeError(w, http.StatusBadGateway, "the stream cannot be fetched")
		return
	}
	for _, name := range []string{"Range", "Icy-Metadata"} {
		if value := r.Header.Get(name); value != "" {
			req.Header.Set(name, value)
		}
	}
	req.Header.Set("User-Agent", "opencloud-cast")
	resp, err := s.streams.Do(req)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			// the address of a stream can carry a token of its user
			var failed *url.Error
			if errors.As(err, &failed) {
				err = failed.Err
			}
			s.logger.Warn().Err(err).Str("host", req.URL.Host).Msg("could not fetch a stream")
		}
		writeError(w, http.StatusBadGateway, "the stream cannot be fetched")
		return
	}
	defer func() { _ = resp.Body.Close() }()
	for _, name := range forwarded {
		if value := resp.Header.Get(name); value != "" {
			w.Header().Set(name, value)
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(flushing{w, http.NewResponseController(w)}, resp.Body)
}

// flushing sends what it gets right away: a stream has no end to wait for.
type flushing struct {
	w      io.Writer
	stream *http.ResponseController
}

func (f flushing) Write(p []byte) (int, error) {
	_ = f.stream.SetWriteDeadline(time.Now().Add(writeTimeout))
	n, err := f.w.Write(p)
	if err == nil {
		err = f.stream.Flush()
	}
	return n, err
}
