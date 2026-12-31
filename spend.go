// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

package lazarette

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"time"
)

// SpendLog is one request row from the spend log.
type SpendLog struct {
	RequestID        string          `json:"request_id"`
	CallType         string          `json:"call_type"`
	APIKey           string          `json:"api_key"` // hashed key
	Spend            float64         `json:"spend"`
	TotalTokens      int64           `json:"total_tokens"`
	PromptTokens     int64           `json:"prompt_tokens"`
	CompletionTokens int64           `json:"completion_tokens"`
	StartTime        *Time           `json:"startTime,omitempty"`
	EndTime          *Time           `json:"endTime,omitempty"`
	Model            string          `json:"model"`
	ModelID          string          `json:"model_id,omitempty"`
	ModelGroup       string          `json:"model_group,omitempty"`
	APIBase          string          `json:"api_base,omitempty"`
	User             string          `json:"user,omitempty"`
	TeamID           string          `json:"team_id,omitempty"`
	EndUser          string          `json:"end_user,omitempty"`
	Status           string          `json:"status,omitempty"`
	Metadata         Object          `json:"metadata,omitempty"`
	RequestTags      json.RawMessage `json:"request_tags,omitempty"`

	// Raw is the full JSON object as sent by the proxy.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a spend log row and keeps the raw object in Raw.
func (s *SpendLog) UnmarshalJSON(b []byte) error {
	type plain SpendLog
	var p plain
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	*s = SpendLog(p)
	s.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// SpendLogsOptions filters GET /spend/logs/v2. Start and End are required.
type SpendLogsOptions struct {
	Start, End time.Time
	Page       int // 1-based
	PageSize   int // 1..1000; proxy default 50
	APIKey     string
	UserID     string
	TeamID     string
	RequestID  string
	Model      string
	KeyAlias   string
	// Status is "success" or "failure".
	Status string
}

// SpendLogPage is one page of spend logs.
type SpendLogPage struct {
	Data       []SpendLog `json:"data"`
	Total      int        `json:"total"`
	Page       int        `json:"page"`
	PageSize   int        `json:"page_size"`
	TotalPages int        `json:"total_pages"`
}

const spendTimeLayout = "2006-01-02 15:04:05"

// SpendLogs returns one page of spend log rows in a time range.
func (c *Client) SpendLogs(ctx context.Context, opts *SpendLogsOptions) (*SpendLogPage, error) {
	if opts == nil || opts.Start.IsZero() || opts.End.IsZero() {
		return nil, errors.New("lazarette: SpendLogs needs Start and End")
	}
	q := url.Values{}
	q.Set("start_date", opts.Start.UTC().Format(spendTimeLayout))
	q.Set("end_date", opts.End.UTC().Format(spendTimeLayout))
	setInt(q, "page", opts.Page)
	setInt(q, "page_size", opts.PageSize)
	setStr(q, "api_key", opts.APIKey)
	setStr(q, "user_id", opts.UserID)
	setStr(q, "team_id", opts.TeamID)
	setStr(q, "request_id", opts.RequestID)
	setStr(q, "model", opts.Model)
	setStr(q, "key_alias", opts.KeyAlias)
	setStr(q, "status_filter", opts.Status)
	var out SpendLogPage
	if err := c.do(ctx, "GET", "/spend/logs/v2", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SpendReportRow is one row of a team or user spend report, grouped by key
// with a per-model breakdown. Its shape is left to the proxy.
type SpendReportRow = map[string]any

const reportDateLayout = "2006-01-02"

// TeamSpendReport returns spend for a team between two dates (inclusive,
// UTC days), from GET /team/spend/report. An empty teamID uses the caller's
// team.
func (c *Client) TeamSpendReport(ctx context.Context, start, end time.Time, teamID string) ([]SpendReportRow, error) {
	q, err := reportQuery(start, end)
	if err != nil {
		return nil, err
	}
	setStr(q, "team_id", teamID)
	var out []SpendReportRow
	if err := c.do(ctx, "GET", "/team/spend/report", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// UserSpendReport returns spend for an internal user between two dates,
// from GET /user/spend/report. An empty userID uses the caller's user.
func (c *Client) UserSpendReport(ctx context.Context, start, end time.Time, userID string) ([]SpendReportRow, error) {
	q, err := reportQuery(start, end)
	if err != nil {
		return nil, err
	}
	setStr(q, "internal_user_id", userID)
	var out []SpendReportRow
	if err := c.do(ctx, "GET", "/user/spend/report", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func reportQuery(start, end time.Time) (url.Values, error) {
	if start.IsZero() || end.IsZero() {
		return nil, errors.New("lazarette: spend report needs start and end")
	}
	q := url.Values{}
	q.Set("start_date", start.UTC().Format(reportDateLayout))
	q.Set("end_date", end.UTC().Format(reportDateLayout))
	return q, nil
}

// CalculateSpend asks the proxy what a request to model with these chat
// messages would cost, using the proxy's pricing for that model.
func (c *Client) CalculateSpend(ctx context.Context, model string, messages []map[string]any) (float64, error) {
	if model == "" || len(messages) == 0 {
		return 0, errors.New("lazarette: CalculateSpend needs model and messages")
	}
	body := map[string]any{"model": model, "messages": messages}
	var out struct {
		Cost float64 `json:"cost"`
	}
	if err := c.do(ctx, "POST", "/spend/calculate", nil, body, &out); err != nil {
		return 0, err
	}
	return out.Cost, nil
}
