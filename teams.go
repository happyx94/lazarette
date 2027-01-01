// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

package lazarette

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
)

// Member is a team member. Role is "admin" or "user".
type Member struct {
	UserID    string `json:"user_id,omitempty"`
	UserEmail string `json:"user_email,omitempty"`
	Role      string `json:"role"`
}

// Team is a team row as returned by the /team endpoints.
type Team struct {
	TeamID              string         `json:"team_id"`
	TeamAlias           string         `json:"team_alias,omitempty"`
	OrganizationID      string         `json:"organization_id,omitempty"`
	MembersWithRoles    []Member       `json:"members_with_roles,omitempty"`
	Models              []string       `json:"models,omitempty"`
	Spend               float64        `json:"spend"`
	MaxBudget           *float64       `json:"max_budget,omitempty"`
	BudgetDuration      string         `json:"budget_duration,omitempty"`
	BudgetResetAt       Time           `json:"budget_reset_at,omitempty"`
	TPMLimit            *int64         `json:"tpm_limit,omitempty"`
	RPMLimit            *int64         `json:"rpm_limit,omitempty"`
	MaxParallelRequests *int64         `json:"max_parallel_requests,omitempty"`
	Metadata            map[string]any `json:"metadata,omitempty"`
	Blocked             *bool          `json:"blocked,omitempty"`
	CreatedAt           Time           `json:"created_at,omitempty"`
	UpdatedAt           Time           `json:"updated_at,omitempty"`

	// Raw is the full JSON object as sent by the proxy.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a team and keeps the raw object in Raw.
func (t *Team) UnmarshalJSON(b []byte) error {
	if isNull(b) {
		return nil
	}
	type plain Team
	var p plain
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	*t = Team(p)
	t.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// TeamParams holds the fields shared by team create and update requests.
type TeamParams struct {
	TeamAlias                *string        `json:"team_alias,omitempty"`
	OrganizationID           *string        `json:"organization_id,omitempty"`
	Models                   []string       `json:"models,omitempty"`
	MaxBudget                *float64       `json:"max_budget,omitempty"`
	SoftBudget               *float64       `json:"soft_budget,omitempty"`
	BudgetDuration           *string        `json:"budget_duration,omitempty"`
	TPMLimit                 *int64         `json:"tpm_limit,omitempty"`
	RPMLimit                 *int64         `json:"rpm_limit,omitempty"`
	Metadata                 map[string]any `json:"metadata,omitempty"`
	Tags                     []string       `json:"tags,omitempty"`
	Guardrails               []string       `json:"guardrails,omitempty"`
	ModelAliases             map[string]any `json:"model_aliases,omitempty"`
	ModelMaxBudget           map[string]any `json:"model_max_budget,omitempty"`
	Blocked                  *bool          `json:"blocked,omitempty"`
	TeamMemberBudget         *float64       `json:"team_member_budget,omitempty"`
	TeamMemberBudgetDuration *string        `json:"team_member_budget_duration,omitempty"`
	TeamMemberRPMLimit       *int64         `json:"team_member_rpm_limit,omitempty"`
	TeamMemberTPMLimit       *int64         `json:"team_member_tpm_limit,omitempty"`
	TeamMemberKeyDuration    *string        `json:"team_member_key_duration,omitempty"`
}

// NewTeamRequest is the body of POST /team/new.
type NewTeamRequest struct {
	TeamParams
	// TeamID sets a custom id. Leave nil to let the proxy create one.
	TeamID           *string  `json:"team_id,omitempty"`
	MembersWithRoles []Member `json:"members_with_roles,omitempty"`
	// Extra is merged into the JSON body last. Use it to send an explicit
	// null (nil value) or empty list, or fields this struct does not model.
	Extra map[string]any `json:"-"`
}

// MarshalJSON encodes the request and merges Extra.
func (r NewTeamRequest) MarshalJSON() ([]byte, error) {
	type plain NewTeamRequest
	b, err := json.Marshal(plain(r))
	if err != nil {
		return nil, err
	}
	return mergeExtra(b, r.Extra)
}

// UpdateTeamRequest is the body of POST /team/update. TeamID is required.
type UpdateTeamRequest struct {
	TeamParams
	TeamID string `json:"team_id"`
	// Extra is merged into the JSON body last. Use it to send an explicit
	// null (nil value) or empty list, or fields this struct does not model.
	Extra map[string]any `json:"-"`
}

// MarshalJSON encodes the request and merges Extra.
func (r UpdateTeamRequest) MarshalJSON() ([]byte, error) {
	type plain UpdateTeamRequest
	b, err := json.Marshal(plain(r))
	if err != nil {
		return nil, err
	}
	return mergeExtra(b, r.Extra)
}

// NewTeam creates a team.
func (c *Client) NewTeam(ctx context.Context, req *NewTeamRequest) (*Team, error) {
	if req == nil {
		req = &NewTeamRequest{}
	}
	var out Team
	if err := c.do(ctx, "POST", "/team/new", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateTeam changes a team and returns the updated row.
func (c *Client) UpdateTeam(ctx context.Context, req *UpdateTeamRequest) (*Team, error) {
	if req == nil || req.TeamID == "" {
		return nil, errors.New("lazarette: UpdateTeam needs TeamID")
	}
	var out struct {
		Data Team `json:"data"`
	}
	if err := c.do(ctx, "POST", "/team/update", nil, req, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// DeleteTeams deletes teams by id.
func (c *Client) DeleteTeams(ctx context.Context, teamIDs ...string) error {
	if len(teamIDs) == 0 {
		return errors.New("lazarette: DeleteTeams needs at least one id")
	}
	return c.do(ctx, "POST", "/team/delete", nil, map[string][]string{"team_ids": teamIDs}, nil)
}

// TeamInfoResponse is the response of GET /team/info.
type TeamInfoResponse struct {
	TeamID string `json:"team_id"`
	Team   Team   `json:"team_info"`
	Keys   []Key  `json:"keys"`
	// TeamMemberships holds per-member budget rows, left raw.
	TeamMemberships []json.RawMessage `json:"team_memberships"`
}

// TeamInfo returns a team with its keys and memberships.
func (c *Client) TeamInfo(ctx context.Context, teamID string) (*TeamInfoResponse, error) {
	if teamID == "" {
		return nil, errors.New("lazarette: empty team id")
	}
	var out TeamInfoResponse
	if err := c.do(ctx, "GET", "/team/info", url.Values{"team_id": {teamID}}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListTeamsOptions filters GET /team/list. Zero values are not sent.
type ListTeamsOptions struct {
	UserID         string // only teams this user belongs to
	OrganizationID string
}

// ListTeams returns all teams visible to the caller.
func (c *Client) ListTeams(ctx context.Context, opts *ListTeamsOptions) ([]Team, error) {
	q := url.Values{}
	if opts != nil {
		setStr(q, "user_id", opts.UserID)
		setStr(q, "organization_id", opts.OrganizationID)
	}
	var out []Team
	if err := c.do(ctx, "GET", "/team/list", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// TeamMemberAddRequest is the body of POST /team/member_add.
type TeamMemberAddRequest struct {
	TeamID          string   `json:"team_id"`
	Member          []Member `json:"member"`
	MaxBudgetInTeam *float64 `json:"max_budget_in_team,omitempty"`
	BudgetDuration  *string  `json:"budget_duration,omitempty"`
	AllowedModels   []string `json:"allowed_models,omitempty"`
}

// AddTeamMembers adds members to a team and returns the updated team.
func (c *Client) AddTeamMembers(ctx context.Context, req *TeamMemberAddRequest) (*Team, error) {
	if req == nil || req.TeamID == "" || len(req.Member) == 0 {
		return nil, errors.New("lazarette: AddTeamMembers needs TeamID and at least one Member")
	}
	var out Team
	if err := c.do(ctx, "POST", "/team/member_add", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TeamMemberDeleteRequest is the body of POST /team/member_delete. Set
// UserID or UserEmail.
type TeamMemberDeleteRequest struct {
	TeamID    string `json:"team_id"`
	UserID    string `json:"user_id,omitempty"`
	UserEmail string `json:"user_email,omitempty"`
}

// RemoveTeamMember removes one member, by user id or email, from a team.
func (c *Client) RemoveTeamMember(ctx context.Context, req *TeamMemberDeleteRequest) error {
	if req == nil || req.TeamID == "" || (req.UserID == "" && req.UserEmail == "") {
		return errors.New("lazarette: RemoveTeamMember needs TeamID and UserID or UserEmail")
	}
	return c.do(ctx, "POST", "/team/member_delete", nil, req, nil)
}
