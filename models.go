// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

package lazarette

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
)

// Object is a JSON object. When decoding it also accepts a string that holds
// a JSON object, which the proxy returns for some stored model fields.
type Object map[string]any

// UnmarshalJSON decodes an object or a JSON-encoded object string. Anything
// else (null, arrays, other strings) leaves o nil instead of failing the
// whole response; the original value is still in the parent's Raw, where
// the parent has one.
func (o *Object) UnmarshalJSON(b []byte) error {
	*o = nil
	if len(b) > 0 && b[0] == '"' {
		var s string
		if json.Unmarshal(b, &s) != nil {
			return nil
		}
		b = []byte(s)
	}
	var m map[string]any
	if json.Unmarshal(b, &m) == nil {
		*o = m
	}
	return nil
}

// ModelRequest is the body of POST /model/new: one deployment.
//
// LiteLLMParams must at least hold "model", e.g. "openai/gpt-4o". Provider
// credentials such as "api_key" also go here; the proxy stores them
// encrypted. ModelInfo may hold "id" to pick the deployment id.
type ModelRequest struct {
	ModelName     string `json:"model_name"`
	LiteLLMParams Object `json:"litellm_params"`
	ModelInfo     Object `json:"model_info,omitempty"`
}

// StoredModel is a model row as returned by POST /model/new.
type StoredModel struct {
	ModelID       string `json:"model_id"`
	ModelName     string `json:"model_name"`
	LiteLLMParams Object `json:"litellm_params,omitempty"`
	ModelInfo     Object `json:"model_info,omitempty"`
	CreatedAt     Time   `json:"created_at,omitempty"`
	CreatedBy     string `json:"created_by,omitempty"`
}

// ModelDeployment is one entry of GET /model/info. Secrets in LiteLLMParams
// are removed by the proxy.
type ModelDeployment struct {
	ModelName     string `json:"model_name"`
	LiteLLMParams Object `json:"litellm_params"`
	ModelInfo     Object `json:"model_info"`
}

// ID returns model_info.id, the deployment id used by DeleteModel.
func (d ModelDeployment) ID() string {
	s, _ := d.ModelInfo["id"].(string)
	return s
}

// ModelEntry is one entry of the OpenAI-style GET /v1/models list.
type ModelEntry struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

// AddModel adds a deployment to the proxy. The proxy needs
// STORE_MODEL_IN_DB=True and a database for this.
func (c *Client) AddModel(ctx context.Context, req *ModelRequest) (*StoredModel, error) {
	if req == nil || req.ModelName == "" || req.LiteLLMParams == nil {
		return nil, errors.New("lazarette: AddModel needs ModelName and LiteLLMParams")
	}
	var out StoredModel
	if err := c.do(ctx, "POST", "/model/new", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ModelInfo returns deployment details. An empty id returns every
// deployment the caller can see.
func (c *Client) ModelInfo(ctx context.Context, modelID string) ([]ModelDeployment, error) {
	q := url.Values{}
	setStr(q, "litellm_model_id", modelID)
	var out struct {
		Data []ModelDeployment `json:"data"`
	}
	if err := c.do(ctx, "GET", "/model/info", q, nil, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// DeleteModel removes a deployment by its model_info.id.
func (c *Client) DeleteModel(ctx context.Context, modelID string) error {
	if modelID == "" {
		return errors.New("lazarette: empty model id")
	}
	return c.do(ctx, "POST", "/model/delete", nil, map[string]string{"id": modelID}, nil)
}

// ListModels returns the model names the caller can use, from /v1/models.
func (c *Client) ListModels(ctx context.Context) ([]ModelEntry, error) {
	var out struct {
		Data []ModelEntry `json:"data"`
	}
	if err := c.do(ctx, "GET", "/v1/models", nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}
