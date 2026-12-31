// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

package lazarette

import (
	"context"
	"encoding/json"
	"errors"
)

// Budget is a reusable budget row. Keys, teams and customers can point at
// one through budget_id.
type Budget struct {
	BudgetID            string           `json:"budget_id"`
	MaxBudget           *float64         `json:"max_budget,omitempty"`
	SoftBudget          *float64         `json:"soft_budget,omitempty"`
	MaxParallelRequests *int64           `json:"max_parallel_requests,omitempty"`
	TPMLimit            *int64           `json:"tpm_limit,omitempty"`
	RPMLimit            *int64           `json:"rpm_limit,omitempty"`
	TPDLimit            *int64           `json:"tpd_limit,omitempty"`
	ModelMaxBudget      map[string]any   `json:"model_max_budget,omitempty"`
	ModelTPMLimit       map[string]int64 `json:"model_tpm_limit,omitempty"`
	ModelRPMLimit       map[string]int64 `json:"model_rpm_limit,omitempty"`
	BudgetDuration      string           `json:"budget_duration,omitempty"`
	BudgetResetAt       Time             `json:"budget_reset_at,omitempty"`
	CreatedAt           Time             `json:"created_at,omitempty"`
	UpdatedAt           Time             `json:"updated_at,omitempty"`
	CreatedBy           string           `json:"created_by,omitempty"`
	UpdatedBy           string           `json:"updated_by,omitempty"`

	// Raw is the full JSON object as sent by the proxy.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a budget and keeps the raw object in Raw.
func (b *Budget) UnmarshalJSON(data []byte) error {
	if isNull(data) {
		return nil
	}
	type plain Budget
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*b = Budget(p)
	b.Raw = append(json.RawMessage(nil), data...)
	return nil
}

// BudgetRequest is the body of POST /budget/new and /budget/update. For
// update, BudgetID is required.
type BudgetRequest struct {
	BudgetID            *string          `json:"budget_id,omitempty"`
	MaxBudget           *float64         `json:"max_budget,omitempty"`
	SoftBudget          *float64         `json:"soft_budget,omitempty"`
	MaxParallelRequests *int64           `json:"max_parallel_requests,omitempty"`
	TPMLimit            *int64           `json:"tpm_limit,omitempty"`
	RPMLimit            *int64           `json:"rpm_limit,omitempty"`
	TPDLimit            *int64           `json:"tpd_limit,omitempty"`
	BudgetDuration      *string          `json:"budget_duration,omitempty"`
	ModelMaxBudget      map[string]any   `json:"model_max_budget,omitempty"`
	ModelTPMLimit       map[string]int64 `json:"model_tpm_limit,omitempty"`
	ModelRPMLimit       map[string]int64 `json:"model_rpm_limit,omitempty"`
	// Extra is merged into the JSON body last. Use it to send an explicit
	// null (nil value) or empty list, or fields this struct does not model.
	Extra map[string]any `json:"-"`
}

// MarshalJSON encodes the request and merges Extra.
func (r BudgetRequest) MarshalJSON() ([]byte, error) {
	type plain BudgetRequest
	b, err := json.Marshal(plain(r))
	if err != nil {
		return nil, err
	}
	return mergeExtra(b, r.Extra)
}

// NewBudget creates a budget.
func (c *Client) NewBudget(ctx context.Context, req *BudgetRequest) (*Budget, error) {
	if req == nil {
		req = &BudgetRequest{}
	}
	var out Budget
	if err := c.do(ctx, "POST", "/budget/new", nil, req, &out); err != nil {
		return nil, err
	}
	if out.Raw == nil {
		return nil, errNull
	}
	return &out, nil
}

// UpdateBudget changes a budget.
func (c *Client) UpdateBudget(ctx context.Context, req *BudgetRequest) (*Budget, error) {
	if req == nil || req.BudgetID == nil || *req.BudgetID == "" {
		return nil, errors.New("lazarette: UpdateBudget needs BudgetID")
	}
	var out Budget
	if err := c.do(ctx, "POST", "/budget/update", nil, req, &out); err != nil {
		return nil, err
	}
	if out.Raw == nil {
		return nil, errNull
	}
	return &out, nil
}

// DeleteBudget deletes a budget by id.
func (c *Client) DeleteBudget(ctx context.Context, budgetID string) error {
	if budgetID == "" {
		return errors.New("lazarette: empty budget id")
	}
	return c.do(ctx, "POST", "/budget/delete", nil, map[string]string{"id": budgetID}, nil)
}

// BudgetInfo returns the budgets with the given ids. Ids the proxy does not
// know are skipped (it answers null for them).
func (c *Client) BudgetInfo(ctx context.Context, budgetIDs ...string) ([]Budget, error) {
	if len(budgetIDs) == 0 {
		return nil, errors.New("lazarette: BudgetInfo needs at least one id")
	}
	var out []Budget
	if err := c.do(ctx, "POST", "/budget/info", nil, map[string][]string{"budgets": budgetIDs}, &out); err != nil {
		return nil, err
	}
	return dropNullBudgets(out), nil
}

// ListBudgets returns all budgets.
func (c *Client) ListBudgets(ctx context.Context) ([]Budget, error) {
	var out []Budget
	if err := c.do(ctx, "GET", "/budget/list", nil, nil, &out); err != nil {
		return nil, err
	}
	return dropNullBudgets(out), nil
}

// dropNullBudgets removes entries that were JSON null.
func dropNullBudgets(in []Budget) []Budget {
	out := in[:0]
	for _, b := range in {
		if b.Raw != nil {
			out = append(out, b)
		}
	}
	return out
}
