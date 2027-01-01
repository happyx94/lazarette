// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

// Package lazarette is a client for the admin and management API of the
// LiteLLM proxy: virtual keys, teams, users, budgets, models, spend and
// health.
//
// It is unofficial and not affiliated with or endorsed by BerriAI or LiteLLM.
//
// Most management endpoints need a proxy that is backed by a database
// (DATABASE_URL set) and are called with the proxy master key.
//
//	c, err := lazarette.NewClient("http://proxy:4000", os.Getenv("LITELLM_MASTER_KEY"))
//	if err != nil { ... }
//	key, err := c.GenerateKey(ctx, &lazarette.GenerateKeyRequest{
//		KeyParams: lazarette.KeyParams{
//			KeyAlias:  lazarette.Ptr("ci-runner"),
//			MaxBudget: lazarette.Ptr(10.0),
//		},
//	})
//
// Optional request fields are pointers and are left out when nil. To send an
// explicit null or an empty list (for example to clear a limit on update),
// or a field this package does not model, use the request's Extra map.
package lazarette

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Version is the library version sent in the default User-Agent.
const Version = "0.2.0"

// DefaultMaxResponseBytes caps how much of a response body the client reads.
const DefaultMaxResponseBytes = 32 << 20

// maxErrorBodyBytes caps how much of a non-2xx response body is read.
const maxErrorBodyBytes = 64 << 10

// Client talks to one LiteLLM proxy. It is safe for concurrent use.
type Client struct {
	base      *url.URL
	key       string
	hc        *http.Client
	userAgent string
	maxBody   int64
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient sets the HTTP client used for requests. The default is
// http.DefaultClient. Set timeouts on the client or use contexts.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.hc = hc
		}
	}
}

// WithUserAgent sets the User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *Client) { c.userAgent = ua }
}

// WithMaxResponseBytes sets the largest response body the client will read.
// Larger responses fail with an error. Values <= 0 restore the default.
func WithMaxResponseBytes(n int64) Option {
	return func(c *Client) {
		if n <= 0 {
			n = DefaultMaxResponseBytes
		}
		c.maxBody = n
	}
}

// NewClient returns a client for the proxy at baseURL (for example
// "http://localhost:4000") that authenticates with key, usually the proxy
// master key. Any path in baseURL is kept as a prefix.
func NewClient(baseURL, key string, opts ...Option) (*Client, error) {
	u, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil {
		return nil, fmt.Errorf("lazarette: bad base URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, errors.New("lazarette: base URL must be http or https")
	}
	if u.Host == "" {
		return nil, errors.New("lazarette: base URL has no host")
	}
	u.RawQuery, u.Fragment, u.User = "", "", nil
	c := &Client{
		base:      u,
		key:       key,
		hc:        http.DefaultClient,
		userAgent: "lazarette/" + Version,
		maxBody:   DefaultMaxResponseBytes,
	}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

// Ptr returns a pointer to v. Handy for optional request fields.
func Ptr[T any](v T) *T { return &v }

func (c *Client) endpoint(path string, q url.Values) string {
	u := *c.base
	u.Path = c.base.Path + path
	if len(q) > 0 {
		u.RawQuery = q.Encode()
	}
	return u.String()
}

// do sends a request. body is JSON-encoded when non-nil; out is decoded from
// a 2xx response when non-nil.
func (c *Client) do(ctx context.Context, method, path string, q url.Values, body, out any) error {
	if ctx == nil {
		return errors.New("lazarette: nil context")
	}
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("lazarette: encode request: %w", err)
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.endpoint(path, q), rd)
	if err != nil {
		return fmt.Errorf("lazarette: %s %s: %w", method, path, scrubErr(err))
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return fmt.Errorf("lazarette: %s %s: %w", method, path, scrubErr(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
		return newAPIError(method, path, resp.StatusCode, data, c.key)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, c.maxBody+1))
	if err != nil {
		return fmt.Errorf("lazarette: %s %s: read body: %w", method, path, err)
	}
	if int64(len(data)) > c.maxBody {
		return fmt.Errorf("lazarette: %s %s: response larger than %d bytes", method, path, c.maxBody)
	}
	if out == nil || len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("lazarette: %s %s: decode response: %w", method, path, err)
	}
	return nil
}

// errNull is returned when the proxy answers 2xx with a JSON null where an
// object was expected.
var errNull = errors.New("lazarette: proxy returned null")

// mergeExtra adds extra's entries to the JSON object b. Entries in extra
// win, so a nil value sends null and an empty slice sends [].
func mergeExtra(b []byte, extra map[string]any) ([]byte, error) {
	if len(extra) == 0 {
		return b, nil
	}
	m := map[string]json.RawMessage{}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	for k, v := range extra {
		raw, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("lazarette: encode Extra[%q]: %w", k, err)
		}
		m[k] = raw
	}
	return json.Marshal(m)
}

// isNull reports whether b is the JSON literal null.
func isNull(b []byte) bool { return bytes.Equal(bytes.TrimSpace(b), []byte("null")) }

// scrubErr drops the URL from *url.Error so query values never end up in
// error strings.
func scrubErr(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}
