// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

package lazarette

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// User is an internal user row as returned by the /user endpoints.
type User struct {
	UserID         string             `json:"user_id"`
	UserEmail      string             `json:"user_email,omitempty"`
	UserAlias      string             `json:"user_alias,omitempty"`
	UserRole       string             `json:"user_role,omitempty"`
	Teams          []string           `json:"teams,omitempty"`
	Models         []string           `json:"models,omitempty"`
	Spend          float64            `json:"spend"`
	MaxBudget      *float64           `json:"max_budget,omitempty"`
	BudgetDuration string             `json:"budget_duration,omitempty"`
	BudgetResetAt  Time               `json:"budget_reset_at,omitempty"`
	TPMLimit       *int64             `json:"tpm_limit,omitempty"`
	RPMLimit       *int64             `json:"rpm_limit,omitempty"`
	ModelSpend     map[string]float64 `json:"model_spend,omitempty"`
	Metadata       map[string]any     `json:"metadata,omitempty"`
	CreatedAt      Time               `json:"created_at,omitempty"`
	UpdatedAt      Time               `json:"updated_at,omitempty"`

	// Raw is the full JSON object as sent by the proxy.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a user and keeps the raw object in Raw.
func (u *User) UnmarshalJSON(b []byte) error {
	if isNull(b) {
		return nil
	}
	type plain User
	var p plain
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	*u = User(p)
	u.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// User roles accepted by the proxy.
const (
	RoleProxyAdmin           = "proxy_admin"
	RoleProxyAdminViewOnly   = "proxy_admin_viewer"
	RoleInternalUser         = "internal_user"
	RoleInternalUserViewOnly = "internal_user_viewer"
)

// UserParams holds the fields shared by user create and update requests.
type UserParams struct {
	UserEmail      *string        `json:"user_email,omitempty"`
	UserAlias      *string        `json:"user_alias,omitempty"`
	UserRole       *string        `json:"user_role,omitempty"`
	Models         []string       `json:"models,omitempty"`
	MaxBudget      *float64       `json:"max_budget,omitempty"`
	BudgetDuration *string        `json:"budget_duration,omitempty"`
	TPMLimit       *int64         `json:"tpm_limit,omitempty"`
	RPMLimit       *int64         `json:"rpm_limit,omitempty"`
	Metadata       map[string]any `json:"metadata,omitempty"`
}

// NewUserRequest is the body of POST /user/new.
type NewUserRequest struct {
	UserParams
	// UserID sets a custom id. Leave nil to let the proxy create one.
	UserID *string `json:"user_id,omitempty"`
	// Teams lists team ids to add the user to.
	Teams []string `json:"teams,omitempty"`
	// AutoCreateKey controls whether the proxy also creates a key for the
	// user. The proxy default is true.
	AutoCreateKey   *bool    `json:"auto_create_key,omitempty"`
	SendInviteEmail *bool    `json:"send_invite_email,omitempty"`
	KeyAlias        *string  `json:"key_alias,omitempty"`
	Duration        *string  `json:"duration,omitempty"`
	Organizations   []string `json:"organizations,omitempty"`
	// Extra is merged into the JSON body last. Use it to send an explicit
	// null (nil value) or empty list, or fields this struct does not model.
	Extra map[string]any `json:"-"`
}

// MarshalJSON encodes the request and merges Extra.
func (r NewUserRequest) MarshalJSON() ([]byte, error) {
	type plain NewUserRequest
	b, err := json.Marshal(plain(r))
	if err != nil {
		return nil, err
	}
	return mergeExtra(b, r.Extra)
}

// NewUserResponse is the response of POST /user/new. Key is the plaintext
// secret of the key created with the user, if any. String and GoString
// redact it.
type NewUserResponse struct {
	UserID    string   `json:"user_id"`
	UserEmail string   `json:"user_email,omitempty"`
	UserRole  string   `json:"user_role,omitempty"`
	Key       string   `json:"key,omitempty"`
	KeyAlias  string   `json:"key_alias,omitempty"`
	Token     string   `json:"token,omitempty"`
	TeamID    string   `json:"team_id,omitempty"`
	MaxBudget *float64 `json:"max_budget,omitempty"`
	Expires   Time     `json:"expires,omitempty"`
}

// String formats the response with the key secret redacted.
func (r NewUserResponse) String() string {
	type plain NewUserResponse
	return fmt.Sprintf("%+v", plain(r.redacted()))
}

// GoString is like String for the %#v verb.
func (r NewUserResponse) GoString() string {
	type plain NewUserResponse
	return fmt.Sprintf("%#v", plain(r.redacted()))
}

func (r NewUserResponse) redacted() NewUserResponse {
	if r.Key != "" {
		r.Key = "sk-[redacted]"
	}
	return r
}

// UpdateUserRequest is the body of POST /user/update. UserID or UserEmail
// identifies the user.
type UpdateUserRequest struct {
	UserParams
	UserID *string  `json:"user_id,omitempty"`
	Spend  *float64 `json:"spend,omitempty"`
	// Extra is merged into the JSON body last. Use it to send an explicit
	// null (nil value) or empty list, or fields this struct does not model.
	Extra map[string]any `json:"-"`
}

// MarshalJSON encodes the request and merges Extra.
func (r UpdateUserRequest) MarshalJSON() ([]byte, error) {
	type plain UpdateUserRequest
	b, err := json.Marshal(plain(r))
	if err != nil {
		return nil, err
	}
	return mergeExtra(b, r.Extra)
}

// NewUser creates an internal user.
func (c *Client) NewUser(ctx context.Context, req *NewUserRequest) (*NewUserResponse, error) {
	if req == nil {
		req = &NewUserRequest{}
	}
	var out NewUserResponse
	if err := c.do(ctx, "POST", "/user/new", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateUser changes a user and returns the updated row.
func (c *Client) UpdateUser(ctx context.Context, req *UpdateUserRequest) (*User, error) {
	if req == nil || (req.UserID == nil && req.UserEmail == nil) {
		return nil, errors.New("lazarette: UpdateUser needs UserID or UserEmail")
	}
	var raw json.RawMessage
	if err := c.do(ctx, "POST", "/user/update", nil, req, &raw); err != nil {
		return nil, err
	}
	var out User
	if err := unmarshalData(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteUsers deletes users by id.
func (c *Client) DeleteUsers(ctx context.Context, userIDs ...string) error {
	if len(userIDs) == 0 {
		return errors.New("lazarette: DeleteUsers needs at least one id")
	}
	return c.do(ctx, "POST", "/user/delete", nil, map[string][]string{"user_ids": userIDs}, nil)
}

// UserInfoResponse is the response of GET /user/info.
type UserInfoResponse struct {
	UserID string `json:"user_id"`
	User   User   `json:"user_info"`
	Keys   []Key  `json:"keys"`
	Teams  []Team `json:"teams"`
}

// UserInfo returns a user with their keys and teams.
func (c *Client) UserInfo(ctx context.Context, userID string) (*UserInfoResponse, error) {
	if userID == "" {
		return nil, errors.New("lazarette: empty user id")
	}
	var out UserInfoResponse
	if err := c.do(ctx, "GET", "/user/info", url.Values{"user_id": {userID}}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListUsersOptions filters GET /user/list. Zero values are not sent.
type ListUsersOptions struct {
	Page      int // 1-based
	PageSize  int // 1..100; proxy default 25
	Role      string
	UserIDs   []string
	UserEmail string // partial match
	TeamID    string
	SortBy    string
	SortOrder string // "asc" or "desc"
}

// UserList is one page of users.
type UserList struct {
	Users      []User `json:"users"`
	Total      int    `json:"total"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
	TotalPages int    `json:"total_pages"`
}

// ListUsers returns one page of users.
func (c *Client) ListUsers(ctx context.Context, opts *ListUsersOptions) (*UserList, error) {
	q := url.Values{}
	if opts != nil {
		setInt(q, "page", opts.Page)
		setInt(q, "page_size", opts.PageSize)
		setStr(q, "role", opts.Role)
		setStr(q, "user_ids", strings.Join(opts.UserIDs, ","))
		setStr(q, "user_email", opts.UserEmail)
		setStr(q, "team", opts.TeamID)
		setStr(q, "sort_by", opts.SortBy)
		setStr(q, "sort_order", opts.SortOrder)
	}
	var out UserList
	if err := c.do(ctx, "GET", "/user/list", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// unmarshalData decodes raw into out, unwrapping a {"data": {...}} envelope
// when present.
func unmarshalData(raw json.RawMessage, out any) error {
	var env struct {
		Data json.RawMessage `json:"data"`
	}
	if json.Unmarshal(raw, &env) == nil && len(env.Data) > 0 && env.Data[0] == '{' {
		raw = env.Data
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return errors.New("lazarette: decode response: " + err.Error())
	}
	return nil
}
