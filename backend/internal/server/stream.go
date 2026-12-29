package server

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"syscall"
	"time"
)

// errInside is returned for an address that is not one of the internet.
var errInside = errors.New("the address leads into a local network")

// outside says whether an address is one of the internet. A stream comes from
// an address that a user picked, and the service sits in a network that users
// must not reach into.
func outside(ip netip.Addr) bool {
	ip = ip.Unmap()
	shared := netip.MustParsePrefix("100.64.0.0/10")
	return ip.IsValid() && ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() &&
		!ip.IsLinkLocalUnicast() && !shared.Contains(ip)
}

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
			s.logger.Warn().Err(err).Msg("could not fetch a stream")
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
	n, err := f.w.Write(p)
	if err == nil {
		err = f.stream.Flush()
	}
	return n, err
}
