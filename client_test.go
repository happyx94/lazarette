// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

package lazarette

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testKey = "sk-master-test-1234"

type seen struct {
	method, path, query, auth, ua, ctype string
	body                                 map[string]any
}

// fake starts a server that records the request and replies with status and
// body.
func fake(t *testing.T, status int, resp string) (*Client, *seen) {
	t.Helper()
	s := &seen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.method, s.path, s.query = r.Method, r.URL.Path, r.URL.RawQuery
		s.auth, s.ua, s.ctype = r.Header.Get("Authorization"), r.Header.Get("User-Agent"), r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		if len(b) > 0 {
			if err := json.Unmarshal(b, &s.body); err != nil {
				t.Errorf("request body is not a JSON object: %s", b)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, resp)
	}))
	t.Cleanup(srv.Close)
	c, err := NewClient(srv.URL, testKey)
	if err != nil {
		t.Fatal(err)
	}
	return c, s
}

func (s *seen) want(t *testing.T, method, path string) {
	t.Helper()
	if s.method != method || s.path != path {
		t.Fatalf("got %s %s, want %s %s", s.method, s.path, method, path)
	}
	if s.auth != "Bearer "+testKey {
		t.Fatalf("Authorization = %q", s.auth)
	}
	if s.body != nil && s.ctype != "application/json" {
		t.Fatalf("Content-Type = %q", s.ctype)
	}
}

func (s *seen) field(t *testing.T, name string, want any) {
	t.Helper()
	got, ok := s.body[name]
	if !ok {
		t.Fatalf("body has no %q: %v", name, s.body)
	}
	gb, _ := json.Marshal(got)
	wb, _ := json.Marshal(want)
	if string(gb) != string(wb) {
		t.Fatalf("body[%q] = %s, want %s", name, gb, wb)
	}
}

func (s *seen) absent(t *testing.T, names ...string) {
	t.Helper()
	for _, n := range names {
		if _, ok := s.body[n]; ok {
			t.Fatalf("body should not have %q: %v", n, s.body)
		}
	}
}

var ctx = context.Background()

func TestNewClient(t *testing.T) {
	for _, bad := range []string{"", "localhost:4000", "ftp://x", "http://", "://x"} {
		if _, err := NewClient(bad, "k"); err == nil {
			t.Errorf("NewClient(%q) should fail", bad)
		}
	}
	c, err := NewClient("https://proxy.example/litellm/", "k", WithUserAgent("x/1"), WithHTTPClient(nil))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.endpoint("/key/list", nil); got != "https://proxy.example/litellm/key/list" {
		t.Fatalf("endpoint = %s", got)
	}
	if c.hc != http.DefaultClient || c.userAgent != "x/1" {
		t.Fatal("options not applied")
	}
}

func TestUserAgentAndHTTPClient(t *testing.T) {
	c, s := fake(t, 200, `"I'm alive!"`)
	hc := &http.Client{Timeout: 5 * time.Second}
	WithHTTPClient(hc)(c)
	WithUserAgent("ops-tool/2")(c)
	if _, err := c.Liveliness(ctx); err != nil {
		t.Fatal(err)
	}
	if s.ua != "ops-tool/2" || c.hc != hc {
		t.Fatalf("ua = %q", s.ua)
	}
}

func TestDefaultUserAgent(t *testing.T) {
	c, s := fake(t, 200, `"ok"`)
	if _, err := c.Liveliness(ctx); err != nil {
		t.Fatal(err)
	}
	if s.ua != "lazarette/"+Version {
		t.Fatalf("ua = %q", s.ua)
	}
}

func TestAPIErrorProxyShape(t *testing.T) {
	c, _ := fake(t, 401, `{"error":{"message":"Authentication Error, invalid key sk-abcdef123456","type":"auth_error","param":"None","code":"401"}}`)
	_, err := c.ListKeys(ctx, nil)
	var ae *APIError
	if !errors.As(err, &ae) {
		t.Fatalf("want *APIError, got %T %v", err, err)
	}
	if ae.StatusCode != 401 || ae.Type != "auth_error" || ae.Code != "401" || ae.Param != "None" {
		t.Fatalf("%+v", ae)
	}
	if strings.Contains(err.Error(), "abcdef123456") {
		t.Fatalf("key leaked into error: %v", err)
	}
	if !IsUnauthorized(err) || IsNotFound(err) {
		t.Fatal("status helpers")
	}
	if ae.Path != "/key/list" || ae.Method != "GET" {
		t.Fatalf("%+v", ae)
	}
}

func TestAPIErrorDetailShapes(t *testing.T) {
	cases := []struct{ body, want string }{
		{`{"detail":{"error":"Team not found"}}`, "Team not found"},
		{`{"detail":"Not Found"}`, "Not Found"},
		{`{"detail":[{"loc":["body","team_id"],"msg":"Field required"}]}`, "Field required"},
		{`{"error":"plain"}`, "plain"},
		{`<html>bad gateway</html>`, "<html>bad gateway</html>"},
	}
	for _, tc := range cases {
		c, _ := fake(t, 404, tc.body)
		_, err := c.TeamInfo(ctx, "t1")
		var ae *APIError
		if !errors.As(err, &ae) || !strings.Contains(ae.Message, tc.want) {
			t.Errorf("body %s: got %v", tc.body, err)
		}
		if !IsNotFound(err) {
			t.Errorf("IsNotFound false for %v", err)
		}
	}
}

func TestAPIErrorRedactsMasterKey(t *testing.T) {
	c, _ := fake(t, 500, `{"error":{"message":"boom `+testKey+` and master-raw","type":"x"}}`)
	c.key = "master-raw"
	_, err := c.ListModels(ctx)
	if err == nil || strings.Contains(err.Error(), "master-raw") || strings.Contains(err.Error(), "test-1234") {
		t.Fatalf("secret in error: %v", err)
	}
}

func TestAPIErrorTruncates(t *testing.T) {
	c, _ := fake(t, 500, `{"error":{"message":"`+strings.Repeat("a", 5000)+`"}}`)
	_, err := c.ListModels(ctx)
	var ae *APIError
	if !errors.As(err, &ae) || len(ae.Message) > maxErrMessage+3 {
		t.Fatalf("len %d", len(ae.Message))
	}
}

func TestResponseCap(t *testing.T) {
	c, _ := fake(t, 200, `{"data":[`+strings.Repeat(`{"id":"m"},`, 100)+`{"id":"m"}]}`)
	WithMaxResponseBytes(64)(c)
	if _, err := c.ListModels(ctx); err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Fatalf("want size error, got %v", err)
	}
	WithMaxResponseBytes(0)(c)
	if c.maxBody != DefaultMaxResponseBytes {
		t.Fatal("reset")
	}
}

func TestTransportErrorHasNoQuery(t *testing.T) {
	c, err := NewClient("http://127.0.0.1:1", testKey)
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.KeyInfo(ctx, "sk-secretvalue999")
	if err == nil || strings.Contains(err.Error(), "secretvalue") {
		t.Fatalf("got %v", err)
	}
}

func TestContextCanceled(t *testing.T) {
	c, _ := fake(t, 200, `{}`)
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := c.Readiness(cctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	var nilCtx context.Context
	if _, err := c.Readiness(nilCtx); err == nil {
		t.Fatal("nil ctx should fail")
	}
}

func TestDecodeError(t *testing.T) {
	c, _ := fake(t, 200, `not json`)
	if _, err := c.Readiness(ctx); err == nil || !strings.Contains(err.Error(), "decode") {
		t.Fatalf("got %v", err)
	}
}

func TestTime(t *testing.T) {
	var v struct {
		A, B, C, D, E Time
	}
	in := `{"A":"2026-01-02T03:04:05.123Z","B":"2026-01-02T03:04:05.123456","C":null,"D":"weird","E":"2026-01-02"}`
	if err := json.Unmarshal([]byte(in), &v); err != nil {
		t.Fatal(err)
	}
	if v.A.Year() != 2026 || v.B.Nanosecond() != 123456000 || !v.C.IsZero() || !v.D.IsZero() || v.E.Day() != 2 {
		t.Fatalf("%+v", v)
	}
	b, _ := json.Marshal(v.C)
	if string(b) != "null" {
		t.Fatal(string(b))
	}
	b, _ = json.Marshal(v.A)
	if string(b) != `"2026-01-02T03:04:05.123Z"` {
		t.Fatal(string(b))
	}
}

func TestObjectAcceptsString(t *testing.T) {
	var o struct{ A, B, C Object }
	if err := json.Unmarshal([]byte(`{"A":"{\"x\":1}","B":{"y":2},"C":""}`), &o); err != nil {
		t.Fatal(err)
	}
	if o.A["x"] != 1.0 || o.B["y"] != 2.0 || o.C != nil {
		t.Fatalf("%+v", o)
	}
}

func TestPtr(t *testing.T) {
	if *Ptr(3.5) != 3.5 || *Ptr("a") != "a" {
		t.Fatal()
	}
}
