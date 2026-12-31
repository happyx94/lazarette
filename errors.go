// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

package lazarette

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"
)

// APIError is returned when the proxy answers with a non-2xx status.
//
// Message and Type come from LiteLLM's error body, which is either
// {"error": {"message", "type", "param", "code"}} or FastAPI's
// {"detail": ...}. Anything that looks like a virtual key (sk-...), and the
// client's own key, is redacted from all string fields.
type APIError struct {
	StatusCode int    // HTTP status code
	Method     string // request method
	Path       string // request path, without query
	Message    string // error message from the proxy, may be empty
	Type       string // LiteLLM error type, e.g. "auth_error", may be empty
	Param      string // offending parameter, if the proxy reported one
	Code       string // LiteLLM error code, usually the status as a string
}

func (e *APIError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "lazarette: %s %s: %d %s", e.Method, e.Path, e.StatusCode, http.StatusText(e.StatusCode))
	if e.Type != "" {
		b.WriteString(" (" + e.Type + ")")
	}
	if e.Message != "" {
		b.WriteString(": " + e.Message)
	}
	return b.String()
}

// IsNotFound reports whether err is an *APIError with status 404.
func IsNotFound(err error) bool { return hasStatus(err, http.StatusNotFound) }

// IsUnauthorized reports whether err is an *APIError with status 401.
func IsUnauthorized(err error) bool { return hasStatus(err, http.StatusUnauthorized) }

// IsForbidden reports whether err is an *APIError with status 403.
func IsForbidden(err error) bool { return hasStatus(err, http.StatusForbidden) }

func hasStatus(err error, code int) bool {
	var ae *APIError
	return errors.As(err, &ae) && ae.StatusCode == code
}

const maxErrMessage = 1024

var keyLike = regexp.MustCompile(`sk-[A-Za-z0-9_\-]{4,}`)

func newAPIError(method, path string, status int, body []byte, secret string) *APIError {
	e := &APIError{StatusCode: status, Method: method, Path: path}
	parseErrorBody(e, body)
	e.Message = scrubField(e.Message, secret, maxErrMessage)
	e.Type = scrubField(e.Type, secret, maxErrField)
	e.Param = scrubField(e.Param, secret, maxErrField)
	e.Code = scrubField(e.Code, secret, maxErrField)
	return e
}

const maxErrField = 128

// scrubField redacts secrets from s and truncates it to at most max bytes
// on a rune boundary.
func scrubField(s, secret string, max int) string {
	if secret != "" {
		s = strings.ReplaceAll(s, secret, "[redacted]")
	}
	s = keyLike.ReplaceAllString(s, "sk-[redacted]")
	if len(s) <= max {
		return s
	}
	cut := max
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "..."
}

func parseErrorBody(e *APIError, body []byte) {
	var env struct {
		Error  json.RawMessage `json:"error"`
		Detail json.RawMessage `json:"detail"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		e.Message = strings.TrimSpace(string(body))
		return
	}
	switch {
	case len(env.Error) > 0 && env.Error[0] == '{':
		var o struct {
			Message any `json:"message"`
			Type    any `json:"type"`
			Param   any `json:"param"`
			Code    any `json:"code"`
		}
		if json.Unmarshal(env.Error, &o) == nil {
			e.Message, e.Type, e.Param, e.Code = str(o.Message), str(o.Type), str(o.Param), str(o.Code)
		}
	case len(env.Error) > 0:
		e.Message = str(rawAny(env.Error))
	case len(env.Detail) > 0:
		d := rawAny(env.Detail)
		// HTTPException(detail={"error": "..."}) is common in LiteLLM.
		if m, ok := d.(map[string]any); ok {
			if v, ok := m["error"]; ok {
				e.Message = str(v)
				return
			}
			if v, ok := m["message"]; ok {
				e.Message = str(v)
				return
			}
		}
		e.Message = str(d)
	}
}

func rawAny(r json.RawMessage) any {
	var v any
	_ = json.Unmarshal(r, &v)
	return v
}

func str(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		if t == float64(int64(t)) {
			return fmt.Sprintf("%d", int64(t))
		}
		return fmt.Sprint(t)
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}
