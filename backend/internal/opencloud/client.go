// Package opencloud talks to the Graph API of OpenCloud with the access token
// of the incoming request.
package opencloud

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/dschmidt/opencloud-cast/backend/internal/auth"
)

// ErrUnauthorized is returned when OpenCloud rejects the access token.
var ErrUnauthorized = errors.New("opencloud: unauthorized")

// Client sends requests to one OpenCloud.
type Client struct {
	http    *http.Client
	baseURL string
}

// New returns a client for the OpenCloud at baseURL. insecure accepts
// self-signed certificates.
func New(baseURL string, insecure bool) *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if insecure {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // opt-in for dev
	}
	return &Client{
		http:    &http.Client{Transport: transport, Timeout: 30 * time.Second},
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

// User is who a request comes from.
type User struct {
	ID       string
	Username string
	// GroupIDs are the groups the user is a member of.
	GroupIDs []string
}

// Me returns the user of the request with their groups. OpenCloud checks the
// access token for it. It doesn't use libregraph.User, which fails for
// properties that a newer OpenCloud adds.
func (c *Client) Me(ctx context.Context) (User, error) {
	var me struct {
		ID                       string
		OnPremisesSamAccountName string
		MemberOf                 []struct{ ID string }
	}
	if err := c.graph(ctx, "/v1.0/me?$expand=memberOf", &me); err != nil {
		return User{}, err
	}
	if me.ID == "" {
		return User{}, errors.New("opencloud: the user has no ID")
	}
	user := User{ID: me.ID, Username: me.OnPremisesSamAccountName}
	for _, group := range me.MemberOf {
		user.GroupIDs = append(user.GroupIDs, group.ID)
	}
	return user, nil
}

// graph calls the Graph API and decodes the answer into out.
func (c *Client) graph(ctx context.Context, path string, out any) error {
	authorization, ok := auth.FromContext(ctx)
	if !ok {
		return ErrUnauthorized
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/graph"+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", authorization)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("opencloud: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return ErrUnauthorized
	default:
		return fmt.Errorf("opencloud: GET %s: %s", path, resp.Status)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out); err != nil {
		return fmt.Errorf("opencloud: GET %s: %w", path, err)
	}
	return nil
}
