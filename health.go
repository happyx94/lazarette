// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

package lazarette

import (
	"context"
	"encoding/json"
)

// Readiness is the response of GET /health/readiness. The proxy may only
// fill Status and DB on this public probe.
type Readiness struct {
	Status         string `json:"status"`
	DB             string `json:"db,omitempty"`
	Cache          any    `json:"cache,omitempty"`
	LiteLLMVersion string `json:"litellm_version,omitempty"`
	LogLevel       string `json:"log_level,omitempty"`

	// Raw is the full JSON object as sent by the proxy.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes the readiness payload and keeps it in Raw.
func (r *Readiness) UnmarshalJSON(b []byte) error {
	if isNull(b) {
		return nil
	}
	type plain Readiness
	var p plain
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	*r = Readiness(p)
	r.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// Liveliness calls GET /health/liveliness and returns the proxy's message,
// usually "I'm alive!". It needs no database.
func (c *Client) Liveliness(ctx context.Context) (string, error) {
	var raw json.RawMessage
	if err := c.do(ctx, "GET", "/health/liveliness", nil, nil, &raw); err != nil {
		return "", err
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s, nil
	}
	var obj struct {
		Status string `json:"status"`
	}
	_ = json.Unmarshal(raw, &obj)
	return obj.Status, nil
}

// Readiness calls GET /health/readiness. The proxy answers 503 when its
// database is configured but unreachable; that comes back as an *APIError.
func (c *Client) Readiness(ctx context.Context) (*Readiness, error) {
	var out Readiness
	if err := c.do(ctx, "GET", "/health/readiness", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
