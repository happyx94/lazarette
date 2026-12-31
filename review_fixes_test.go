// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

package lazarette

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestKeyInfoHashesPlaintext(t *testing.T) {
	c, s := fake(t, 200, `{"key":"x","info":{"key_alias":"ci"}}`)
	k, err := c.KeyInfo(ctx, "sk-plain-secret-1")
	if err != nil {
		t.Fatal(err)
	}
	want := HashKey("sk-plain-secret-1")
	if s.query != "key="+want || strings.Contains(s.query, "plain-secret") {
		t.Fatalf("query %q", s.query)
	}
	if k.Token != want {
		t.Fatalf("token %q", k.Token)
	}
}

func TestSpendLogsHashesAPIKeyAndRoundsEnd(t *testing.T) {
	c, s := fake(t, 200, `{"data":[],"total":5000,"page":1,"page_size":50,"total_pages":100,"total_is_capped":true}`)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p, err := c.SpendLogs(ctx, &SpendLogsOptions{Start: start, End: start.Add(1500 * time.Millisecond), APIKey: "sk-plain-secret-2"})
	if err != nil {
		t.Fatal(err)
	}
	q, _ := url.ParseQuery(s.query)
	if q.Get("api_key") != HashKey("sk-plain-secret-2") || strings.Contains(s.query, "plain-secret") {
		t.Fatalf("api_key %q", q.Get("api_key"))
	}
	if q.Get("end_date") != "2026-01-01 00:00:02" {
		t.Fatalf("end_date %q", q.Get("end_date"))
	}
	if !p.TotalIsCapped {
		t.Fatal("TotalIsCapped not decoded")
	}
	c2, s2 := fake(t, 200, `{"data":[]}`)
	if _, err := c2.SpendLogs(ctx, &SpendLogsOptions{Start: start, End: start.Add(time.Second), APIKey: "abc"}); err != nil {
		t.Fatal(err)
	}
	q2, _ := url.ParseQuery(s2.query)
	if q2.Get("api_key") != "abc" || q2.Get("end_date") != "2026-01-01 00:00:01" {
		t.Fatal(s2.query)
	}
}

func TestExtraSendsNullAndEmptyList(t *testing.T) {
	c, s := fake(t, 200, `{"key":"h1"}`)
	_, err := c.UpdateKey(ctx, &UpdateKeyRequest{
		Key:       Ptr("h1"),
		KeyParams: KeyParams{RPMLimit: Ptr(int64(5))},
		Extra:     map[string]any{"max_budget": nil, "allowed_ips": []string{}, "new_field": 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := s.body["max_budget"]; !ok || v != nil {
		t.Fatalf("max_budget should be null: %v", s.body)
	}
	s.field(t, "allowed_ips", []string{})
	s.field(t, "new_field", 1)
	s.field(t, "rpm_limit", 5)
	s.field(t, "key", "h1")
	s.absent(t, "Extra")
}

func TestExtraOnAllRequests(t *testing.T) {
	extra := map[string]any{"zz": nil}
	reqs := []any{
		GenerateKeyRequest{Extra: extra},
		&RegenerateKeyRequest{Key: "h", Extra: extra},
		NewTeamRequest{Extra: extra},
		UpdateTeamRequest{TeamID: "t", Extra: extra},
		NewUserRequest{Extra: extra},
		UpdateUserRequest{Extra: extra},
		BudgetRequest{Extra: extra},
	}
	for _, r := range reqs {
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), `"zz":null`) || strings.Contains(string(b), "Extra") {
			t.Errorf("%T: %s", r, b)
		}
	}
	b, _ := json.Marshal(NewTeamRequest{TeamParams: TeamParams{TeamAlias: Ptr("a")}})
	if string(b) != `{"team_alias":"a"}` {
		t.Fatalf("without Extra: %s", b)
	}
	if _, err := json.Marshal(BudgetRequest{Extra: map[string]any{"bad": func() {}}}); err == nil {
		t.Fatal("want encode error")
	}
}

func TestPrintingRedactsSecrets(t *testing.T) {
	var k Key
	if err := json.Unmarshal([]byte(`{"key":"sk-topsecret99","token":"h1","key_alias":"ci"}`), &k); err != nil {
		t.Fatal(err)
	}
	for _, out := range []string{fmt.Sprint(k), fmt.Sprintf("%+v", k), fmt.Sprintf("%v", &k), fmt.Sprintf("%#v", k)} {
		if strings.Contains(out, "topsecret") || !strings.Contains(out, "ci") {
			t.Errorf("leak or missing field: %s", out)
		}
	}
	if k.Key != "sk-topsecret99" {
		t.Fatal("String must not modify the value")
	}
	u := NewUserResponse{UserID: "u1", Key: "sk-topsecret98"}
	for _, out := range []string{fmt.Sprintf("%+v", u), fmt.Sprintf("%#v", &u)} {
		if strings.Contains(out, "topsecret") || !strings.Contains(out, "u1") {
			t.Errorf("leak or missing field: %s", out)
		}
	}
}

func TestErrorRedactsAllFields(t *testing.T) {
	c, _ := fake(t, 400, `{"error":{"message":"m","type":"bad sk-leaked0001","param":"sk-leaked0002","code":"`+testKey+`"}}`)
	_, err := c.ListModels(ctx)
	var ae *APIError
	if !errors.As(err, &ae) {
		t.Fatal(err)
	}
	all := ae.Type + ae.Param + ae.Code + err.Error()
	if strings.Contains(all, "leaked") || strings.Contains(all, testKey) {
		t.Fatalf("not redacted: %+v", ae)
	}
}

func TestErrorTruncatesOnRuneBoundary(t *testing.T) {
	msg := strings.Repeat("a", maxErrMessage-1) + strings.Repeat("\u00e9", 10)
	c, _ := fake(t, 500, `{"error":{"message":"`+msg+`"}}`)
	_, err := c.ListModels(ctx)
	var ae *APIError
	if !errors.As(err, &ae) || !utf8.ValidString(ae.Message) || !strings.HasSuffix(ae.Message, "...") {
		t.Fatalf("%q", ae.Message)
	}
}

func TestLargeErrorBodyStillAPIError(t *testing.T) {
	c, _ := fake(t, 502, strings.Repeat("x", 200<<10))
	_, err := c.ListModels(ctx)
	var ae *APIError
	if !errors.As(err, &ae) || ae.StatusCode != 502 || len(ae.Message) > maxErrMessage+3 {
		t.Fatalf("got %v", err)
	}
}

func TestRequestBuildErrorScrubbed(t *testing.T) {
	c, err := NewClient("http://proxy.example", testKey)
	if err != nil {
		t.Fatal(err)
	}
	c.base.Host = "bad host\x7f"
	_, err = c.KeyInfo(ctx, "not-a-plain-key-value")
	if err == nil || strings.Contains(err.Error(), "not-a-plain-key-value") {
		t.Fatalf("got %v", err)
	}
}

func TestIsForbidden(t *testing.T) {
	c, _ := fake(t, 403, `{"detail":"no"}`)
	_, err := c.ListModels(ctx)
	if !IsForbidden(err) || IsUnauthorized(err) {
		t.Fatalf("403: forbidden=%v unauthorized=%v", IsForbidden(err), IsUnauthorized(err))
	}
	c, _ = fake(t, 401, `{"detail":"no"}`)
	_, err = c.ListModels(ctx)
	if IsForbidden(err) || !IsUnauthorized(err) {
		t.Fatal("401")
	}
}

func TestNullArrayElements(t *testing.T) {
	c, _ := fake(t, 200, `[null,{"budget_id":"b1"},null]`)
	bs, err := c.BudgetInfo(ctx, "b0", "b1", "b2")
	if err != nil {
		t.Fatal(err)
	}
	if len(bs) != 1 || bs[0].BudgetID != "b1" {
		t.Fatalf("%+v", bs)
	}
	var teams []Team
	if err := json.Unmarshal([]byte(`[null]`), &teams); err != nil {
		t.Fatal(err)
	}
	if len(teams) != 1 || teams[0].Raw != nil {
		t.Fatalf("null element should decode to a zero Team: %+v", teams)
	}
	var keys []Key
	var users []User
	var logs []SpendLog
	for _, v := range []any{&keys, &users, &logs} {
		if err := json.Unmarshal([]byte(`[null]`), v); err != nil {
			t.Fatal(err)
		}
	}
	if keys[0].Raw != nil || users[0].Raw != nil || logs[0].Raw != nil {
		t.Fatal("Raw should stay nil for null")
	}
}

func TestBudgetNullResponse(t *testing.T) {
	c, _ := fake(t, 200, `null`)
	if _, err := c.UpdateBudget(ctx, &BudgetRequest{BudgetID: Ptr("b1")}); !errors.Is(err, errNull) {
		t.Fatalf("got %v", err)
	}
}

func TestObjectLenient(t *testing.T) {
	var row SpendLog
	in := `{"request_id":"r1","metadata":"[1,2]"}`
	if err := json.Unmarshal([]byte(in), &row); err != nil {
		t.Fatal(err)
	}
	if row.RequestID != "r1" || row.Metadata != nil || !strings.Contains(string(row.Raw), "[1,2]") {
		t.Fatalf("%+v", row)
	}
	for _, v := range []string{`"abc"`, `[1]`, `null`, `3`, `"{bad"`} {
		var o Object
		if err := json.Unmarshal([]byte(v), &o); err != nil || o != nil {
			t.Errorf("%s: %v %v", v, o, err)
		}
	}
}

func TestUnparsableTimeIsUnset(t *testing.T) {
	var k Key
	if err := json.Unmarshal([]byte(`{"expires":"not a time","created_at":"2026-01-02T00:00:00Z"}`), &k); err != nil {
		t.Fatal(err)
	}
	if k.Expires.IsSet() || !k.CreatedAt.IsSet() {
		t.Fatalf("expires=%v created=%v", k.Expires, k.CreatedAt)
	}
	var tm Time
	if err := tm.UnmarshalText([]byte("2026-01-02 03:04:05")); err != nil || tm.Hour() != 3 {
		t.Fatal(err, tm)
	}
	if err := tm.UnmarshalText([]byte("nope")); err == nil || tm.IsSet() {
		t.Fatal("want error and zero")
	}
	if b, _ := tm.MarshalText(); len(b) != 0 {
		t.Fatal(string(b))
	}
}
