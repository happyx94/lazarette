// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

package lazarette

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Key is a virtual key as returned by the /key endpoints.
//
// Key holds the plaintext secret after GenerateKey and RegenerateKey (and
// so does Raw); UpdateKey echoes back whatever identifier you sent. Token is
// the hashed key, which is what /key/list returns and what the other
// endpoints accept in place of the secret. String and GoString redact Key
// and omit Raw, so printing a Key with fmt does not show the secret.
type Key struct {
	Key                 string             `json:"key,omitempty"`
	Token               string             `json:"token,omitempty"`
	KeyName             string             `json:"key_name,omitempty"`
	KeyAlias            string             `json:"key_alias,omitempty"`
	UserID              string             `json:"user_id,omitempty"`
	TeamID              string             `json:"team_id,omitempty"`
	OrganizationID      string             `json:"organization_id,omitempty"`
	Models              []string           `json:"models,omitempty"`
	Spend               float64            `json:"spend"`
	MaxBudget           *float64           `json:"max_budget,omitempty"`
	SoftBudget          *float64           `json:"soft_budget,omitempty"`
	BudgetDuration      string             `json:"budget_duration,omitempty"`
	BudgetResetAt       Time               `json:"budget_reset_at,omitempty"`
	BudgetID            string             `json:"budget_id,omitempty"`
	TPMLimit            *int64             `json:"tpm_limit,omitempty"`
	RPMLimit            *int64             `json:"rpm_limit,omitempty"`
	MaxParallelRequests *int64             `json:"max_parallel_requests,omitempty"`
	ModelMaxBudget      map[string]any     `json:"model_max_budget,omitempty"`
	ModelSpend          map[string]float64 `json:"model_spend,omitempty"`
	Metadata            map[string]any     `json:"metadata,omitempty"`
	Tags                []string           `json:"tags,omitempty"`
	Blocked             *bool              `json:"blocked,omitempty"`
	Expires             Time               `json:"expires,omitempty"`
	CreatedAt           Time               `json:"created_at,omitempty"`
	UpdatedAt           Time               `json:"updated_at,omitempty"`
	CreatedBy           string             `json:"created_by,omitempty"`
	UpdatedBy           string             `json:"updated_by,omitempty"`

	// Raw is the full JSON object as sent by the proxy, for fields this
	// struct does not model.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON accepts a key object or, as /key/list returns by default, a
// bare hashed token string.
func (k *Key) UnmarshalJSON(b []byte) error {
	if isNull(b) {
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		*k = Key{}
		return json.Unmarshal(b, &k.Token)
	}
	type plain Key
	var p plain
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	*k = Key(p)
	k.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// KeyParams holds the fields shared by key generate, update and regenerate
// requests. Nil fields are not sent.
type KeyParams struct {
	KeyAlias            *string             `json:"key_alias,omitempty"`
	Duration            *string             `json:"duration,omitempty"`
	Models              []string            `json:"models,omitempty"`
	Spend               *float64            `json:"spend,omitempty"`
	MaxBudget           *float64            `json:"max_budget,omitempty"`
	SoftBudget          *float64            `json:"soft_budget,omitempty"`
	BudgetDuration      *string             `json:"budget_duration,omitempty"`
	BudgetID            *string             `json:"budget_id,omitempty"`
	UserID              *string             `json:"user_id,omitempty"`
	TeamID              *string             `json:"team_id,omitempty"`
	OrganizationID      *string             `json:"organization_id,omitempty"`
	MaxParallelRequests *int64              `json:"max_parallel_requests,omitempty"`
	TPMLimit            *int64              `json:"tpm_limit,omitempty"`
	RPMLimit            *int64              `json:"rpm_limit,omitempty"`
	ModelMaxBudget      map[string]any      `json:"model_max_budget,omitempty"`
	ModelRPMLimit       map[string]int64    `json:"model_rpm_limit,omitempty"`
	ModelTPMLimit       map[string]int64    `json:"model_tpm_limit,omitempty"`
	Metadata            map[string]any      `json:"metadata,omitempty"`
	Aliases             map[string]string   `json:"aliases,omitempty"`
	Tags                []string            `json:"tags,omitempty"`
	Guardrails          []string            `json:"guardrails,omitempty"`
	AllowedRoutes       []string            `json:"allowed_routes,omitempty"`
	AllowedIPs          []string            `json:"allowed_ips,omitempty"`
	Blocked             *bool               `json:"blocked,omitempty"`
	Permissions         map[string]any      `json:"permissions,omitempty"`
	Config              map[string]any      `json:"config,omitempty"`
	EnforcedParams      []string            `json:"enforced_params,omitempty"`
	BudgetFallbacks     map[string][]string `json:"budget_fallbacks,omitempty"`
}

// GenerateKeyRequest is the body of POST /key/generate.
type GenerateKeyRequest struct {
	KeyParams
	// Key sets a custom key value (must start with "sk-"). Leave nil to let
	// the proxy create one.
	Key *string `json:"key,omitempty"`
	// KeyType is "llm_api", "management", "read_only" or "default".
	KeyType          *string `json:"key_type,omitempty"`
	SendInviteEmail  *bool   `json:"send_invite_email,omitempty"`
	AutoRotate       *bool   `json:"auto_rotate,omitempty"`
	RotationInterval *string `json:"rotation_interval,omitempty"`
	// Extra is merged into the JSON body last. Use it to send an explicit
	// null (nil value) or empty list, or fields this struct does not model.
	Extra map[string]any `json:"-"`
}

// MarshalJSON encodes the request and merges Extra.
func (r GenerateKeyRequest) MarshalJSON() ([]byte, error) {
	type plain GenerateKeyRequest
	b, err := json.Marshal(plain(r))
	if err != nil {
		return nil, err
	}
	return mergeExtra(b, r.Extra)
}

// UpdateKeyRequest is the body of POST /key/update. Key (plaintext or hashed)
// or KeyAlias identifies the key.
type UpdateKeyRequest struct {
	KeyParams
	Key                *string    `json:"key,omitempty"`
	TempBudgetIncrease *float64   `json:"temp_budget_increase,omitempty"`
	TempBudgetExpiry   *time.Time `json:"temp_budget_expiry,omitempty"`
	AutoRotate         *bool      `json:"auto_rotate,omitempty"`
	RotationInterval   *string    `json:"rotation_interval,omitempty"`
	// Extra is merged into the JSON body last. Use it to send an explicit
	// null (nil value) or empty list, or fields this struct does not model.
	Extra map[string]any `json:"-"`
}

// MarshalJSON encodes the request and merges Extra.
func (r UpdateKeyRequest) MarshalJSON() ([]byte, error) {
	type plain UpdateKeyRequest
	b, err := json.Marshal(plain(r))
	if err != nil {
		return nil, err
	}
	return mergeExtra(b, r.Extra)
}

// RegenerateKeyRequest is the body of POST /key/regenerate. Key is required.
type RegenerateKeyRequest struct {
	KeyParams
	Key string `json:"key"`
	// NewKey sets the new key value; must start with "sk-".
	NewKey *string `json:"new_key,omitempty"`
	// GracePeriod keeps the old key valid for a while, e.g. "24h".
	GracePeriod *string `json:"grace_period,omitempty"`
	// Extra is merged into the JSON body last. Use it to send an explicit
	// null (nil value) or empty list, or fields this struct does not model.
	Extra map[string]any `json:"-"`
}

// MarshalJSON encodes the request and merges Extra.
func (r RegenerateKeyRequest) MarshalJSON() ([]byte, error) {
	type plain RegenerateKeyRequest
	b, err := json.Marshal(plain(r))
	if err != nil {
		return nil, err
	}
	return mergeExtra(b, r.Extra)
}

// HashKey returns the hashed form of a plaintext key (hex SHA-256), which
// the proxy stores as the key's token. Use it to look keys up without
// putting the secret in a URL.
func HashKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// String formats the key with the secret redacted and Raw left out.
func (k Key) String() string {
	type plain Key
	return fmt.Sprintf("%+v", plain(k.redacted()))
}

// GoString is like String for the %#v verb.
func (k Key) GoString() string {
	type plain Key
	return fmt.Sprintf("%#v", plain(k.redacted()))
}

func (k Key) redacted() Key {
	if k.Key != "" {
		k.Key = "sk-[redacted]"
	}
	k.Raw = nil
	return k
}

// GenerateKey creates a virtual key. The returned Key.Key holds the secret;
// the proxy does not show it again.
func (c *Client) GenerateKey(ctx context.Context, req *GenerateKeyRequest) (*Key, error) {
	if req == nil {
		req = &GenerateKeyRequest{}
	}
	var out Key
	if err := c.do(ctx, "POST", "/key/generate", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateKey changes an existing key.
func (c *Client) UpdateKey(ctx context.Context, req *UpdateKeyRequest) (*Key, error) {
	if req == nil || (req.Key == nil && req.KeyAlias == nil) {
		return nil, errors.New("lazarette: UpdateKey needs Key or KeyAlias")
	}
	var out Key
	if err := c.do(ctx, "POST", "/key/update", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteKeysRequest is the body of POST /key/delete. Set Keys, KeyAliases
// or both.
type DeleteKeysRequest struct {
	// Keys are plaintext ("sk-...") or hashed keys. They go in the request
	// body, never in the URL.
	Keys       []string `json:"keys,omitempty"`
	KeyAliases []string `json:"key_aliases,omitempty"`
}

// DeleteKeys deletes keys by key and/or alias and returns what the proxy
// reports as deleted.
func (c *Client) DeleteKeys(ctx context.Context, req *DeleteKeysRequest) ([]string, error) {
	if req == nil || (len(req.Keys) == 0 && len(req.KeyAliases) == 0) {
		return nil, errors.New("lazarette: DeleteKeys needs Keys or KeyAliases")
	}
	var out struct {
		DeletedKeys []string `json:"deleted_keys"`
	}
	if err := c.do(ctx, "POST", "/key/delete", nil, req, &out); err != nil {
		return nil, err
	}
	return out.DeletedKeys, nil
}

// KeyInfo returns one key by its hashed token. A plaintext key (starting
// with "sk-") is hashed locally with HashKey and never sent, since the value
// goes in the query string. When the client authenticates with a virtual
// key, an empty key returns that key.
func (c *Client) KeyInfo(ctx context.Context, key string) (*Key, error) {
	if strings.HasPrefix(key, "sk-") {
		key = HashKey(key)
	}
	q := url.Values{}
	if key != "" {
		q.Set("key", key)
	}
	var out struct {
		Key  string `json:"key"`
		Info Key    `json:"info"`
	}
	if err := c.do(ctx, "GET", "/key/info", q, nil, &out); err != nil {
		return nil, err
	}
	if out.Info.Token == "" && len(key) == 64 {
		out.Info.Token = key
	}
	return &out.Info, nil
}

// ListKeysOptions filters GET /key/list. Zero values are not sent.
type ListKeysOptions struct {
	Page           int    // 1-based; proxy default 1
	Size           int    // 1..100; proxy default 10
	UserID         string // exact match
	TeamID         string
	OrganizationID string
	KeyAlias       string // exact match
	KeyHash        string
	// Status is "active", "expired", "revoked" or "deleted".
	Status          string
	SortBy          string // e.g. "created_at", "spend"
	SortOrder       string // "asc" or "desc"
	IncludeTeamKeys bool
}

// KeyList is one page of keys.
type KeyList struct {
	Keys        []Key `json:"keys"`
	TotalCount  int   `json:"total_count"`
	CurrentPage int   `json:"current_page"`
	TotalPages  int   `json:"total_pages"`
}

// ListKeys returns one page of keys with full key objects.
func (c *Client) ListKeys(ctx context.Context, opts *ListKeysOptions) (*KeyList, error) {
	q := url.Values{}
	q.Set("return_full_object", "true")
	if opts != nil {
		setInt(q, "page", opts.Page)
		setInt(q, "size", opts.Size)
		setStr(q, "user_id", opts.UserID)
		setStr(q, "team_id", opts.TeamID)
		setStr(q, "organization_id", opts.OrganizationID)
		setStr(q, "key_alias", opts.KeyAlias)
		setStr(q, "key_hash", opts.KeyHash)
		setStr(q, "status", opts.Status)
		setStr(q, "sort_by", opts.SortBy)
		setStr(q, "sort_order", opts.SortOrder)
		if opts.IncludeTeamKeys {
			q.Set("include_team_keys", "true")
		}
	}
	var out KeyList
	if err := c.do(ctx, "GET", "/key/list", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RegenerateKey replaces a key's secret, optionally changing its settings.
// The returned Key.Key holds the new secret.
//
// The proxy only allows this with an enterprise license; without one it
// answers with an error, returned as *APIError.
func (c *Client) RegenerateKey(ctx context.Context, req *RegenerateKeyRequest) (*Key, error) {
	if req == nil || req.Key == "" {
		return nil, errors.New("lazarette: RegenerateKey needs Key")
	}
	var out Key
	if err := c.do(ctx, "POST", "/key/regenerate", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BlockKey blocks a key (plaintext or hashed) so requests with it fail.
func (c *Client) BlockKey(ctx context.Context, key string) (*Key, error) {
	return c.blockKey(ctx, "/key/block", key)
}

// UnblockKey reverses BlockKey.
func (c *Client) UnblockKey(ctx context.Context, key string) (*Key, error) {
	return c.blockKey(ctx, "/key/unblock", key)
}

func (c *Client) blockKey(ctx context.Context, path, key string) (*Key, error) {
	if key == "" {
		return nil, errors.New("lazarette: empty key")
	}
	var out Key
	if err := c.do(ctx, "POST", path, nil, map[string]string{"key": key}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func setStr(q url.Values, k, v string) {
	if v != "" {
		q.Set(k, v)
	}
}

func setInt(q url.Values, k string, v int) {
	if v > 0 {
		q.Set(k, strconv.Itoa(v))
	}
}
