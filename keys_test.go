// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

package lazarette

import (
	"net/url"
	"testing"
)

func TestGenerateKey(t *testing.T) {
	c, s := fake(t, 200, `{"key":"sk-new","token":"abc123","key_alias":"ci","team_id":"t1","max_budget":10,"expires":null,"models":["m1"],"spend":0,"unknown_field":{"x":1}}`)
	k, err := c.GenerateKey(ctx, &GenerateKeyRequest{
		KeyParams: KeyParams{KeyAlias: Ptr("ci"), TeamID: Ptr("t1"), MaxBudget: Ptr(10.0), Models: []string{"m1"}, Spend: Ptr(0.0)},
		KeyType:   Ptr("llm_api"),
	})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/key/generate")
	s.field(t, "key_alias", "ci")
	s.field(t, "team_id", "t1")
	s.field(t, "max_budget", 10)
	s.field(t, "spend", 0)
	s.field(t, "key_type", "llm_api")
	s.absent(t, "duration", "rpm_limit", "metadata", "key", "blocked")
	if k.Key != "sk-new" || k.Token != "abc123" || *k.MaxBudget != 10 || k.Expires.IsSet() || len(k.Raw) == 0 {
		t.Fatalf("%+v", k)
	}
}

func TestGenerateKeyNilRequest(t *testing.T) {
	c, s := fake(t, 200, `{"key":"sk-x"}`)
	if _, err := c.GenerateKey(ctx, nil); err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/key/generate")
	if len(s.body) != 0 {
		t.Fatalf("body %v", s.body)
	}
}

func TestUpdateKey(t *testing.T) {
	c, s := fake(t, 200, `{"key":"abc123","key_alias":"ci","max_budget":20,"blocked":false}`)
	k, err := c.UpdateKey(ctx, &UpdateKeyRequest{Key: Ptr("abc123"), KeyParams: KeyParams{MaxBudget: Ptr(20.0), Blocked: Ptr(false)}})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/key/update")
	s.field(t, "key", "abc123")
	s.field(t, "max_budget", 20)
	s.field(t, "blocked", false)
	s.absent(t, "key_alias", "spend")
	if *k.MaxBudget != 20 || *k.Blocked {
		t.Fatalf("%+v", k)
	}
	if _, err := c.UpdateKey(ctx, &UpdateKeyRequest{}); err == nil {
		t.Fatal("want error without key")
	}
}

func TestDeleteKeys(t *testing.T) {
	c, s := fake(t, 200, `{"deleted_keys":["k1","a1"]}`)
	got, err := c.DeleteKeys(ctx, &DeleteKeysRequest{Keys: []string{"k1"}, KeyAliases: []string{"a1"}})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/key/delete")
	s.field(t, "keys", []string{"k1"})
	s.field(t, "key_aliases", []string{"a1"})
	if len(got) != 2 {
		t.Fatal(got)
	}
	c2, s2 := fake(t, 200, `{"deleted_keys":["a1"]}`)
	if _, err := c2.DeleteKeys(ctx, &DeleteKeysRequest{KeyAliases: []string{"a1"}}); err != nil {
		t.Fatal(err)
	}
	s2.absent(t, "keys")
	if _, err := c.DeleteKeys(ctx, &DeleteKeysRequest{}); err == nil {
		t.Fatal("want error for empty request")
	}
	if _, err := c.DeleteKeys(ctx, nil); err == nil {
		t.Fatal("want error for nil request")
	}
}

func TestKeyInfo(t *testing.T) {
	hash := "d5345c0ecc68ae6295c69f91926b2bd379e25481a40c34b5884d157a9f65d8fa"
	c, s := fake(t, 200, `{"key":"`+hash+`","info":{"key_alias":"ci","spend":1.5,"team_id":"t1","status":"active"}}`)
	k, err := c.KeyInfo(ctx, hash)
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "GET", "/key/info")
	if s.query != "key="+hash {
		t.Fatal(s.query)
	}
	if k.KeyAlias != "ci" || k.Spend != 1.5 || k.Token != hash {
		t.Fatalf("%+v", k)
	}
	c2, s2 := fake(t, 200, `{"key":"x","info":{}}`)
	if _, err := c2.KeyInfo(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if s2.query != "" {
		t.Fatal(s2.query)
	}
}

func TestListKeys(t *testing.T) {
	c, s := fake(t, 200, `{"keys":[{"token":"h1","key_alias":"a"},"h2"],"total_count":12,"current_page":2,"total_pages":3}`)
	l, err := c.ListKeys(ctx, &ListKeysOptions{Page: 2, Size: 5, TeamID: "t1", KeyAlias: "a", Status: "active", IncludeTeamKeys: true})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "GET", "/key/list")
	q, _ := url.ParseQuery(s.query)
	for k, v := range map[string]string{"page": "2", "size": "5", "team_id": "t1", "key_alias": "a", "status": "active", "include_team_keys": "true", "return_full_object": "true"} {
		if q.Get(k) != v {
			t.Errorf("query %s = %q, want %q", k, q.Get(k), v)
		}
	}
	if q.Has("user_id") {
		t.Error("empty user_id sent")
	}
	if l.TotalCount != 12 || l.CurrentPage != 2 || l.TotalPages != 3 || len(l.Keys) != 2 || l.Keys[1].Token != "h2" || l.Keys[0].KeyAlias != "a" {
		t.Fatalf("%+v", l)
	}
}

func TestRegenerateKey(t *testing.T) {
	c, s := fake(t, 200, `{"key":"sk-rotated","token":"h9","key_alias":"ci"}`)
	k, err := c.RegenerateKey(ctx, &RegenerateKeyRequest{Key: "h1", GracePeriod: Ptr("1h")})
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/key/regenerate")
	s.field(t, "key", "h1")
	s.field(t, "grace_period", "1h")
	s.absent(t, "new_key", "max_budget")
	if k.Key != "sk-rotated" {
		t.Fatalf("%+v", k)
	}
	if _, err := c.RegenerateKey(ctx, &RegenerateKeyRequest{}); err == nil {
		t.Fatal("want error")
	}
}

func TestBlockUnblockKey(t *testing.T) {
	c, s := fake(t, 200, `{"token":"h1","blocked":true}`)
	k, err := c.BlockKey(ctx, "h1")
	if err != nil {
		t.Fatal(err)
	}
	s.want(t, "POST", "/key/block")
	s.field(t, "key", "h1")
	if !*k.Blocked {
		t.Fatal("not blocked")
	}
	c2, s2 := fake(t, 200, `{"token":"h1","blocked":false}`)
	k, err = c2.UnblockKey(ctx, "h1")
	if err != nil {
		t.Fatal(err)
	}
	s2.want(t, "POST", "/key/unblock")
	if *k.Blocked {
		t.Fatal("still blocked")
	}
	if _, err := c.BlockKey(ctx, ""); err == nil {
		t.Fatal("want error")
	}
}

func TestHashKey(t *testing.T) {
	const want = "88dc28d0f030c55ed4ab77ed8faf098196cb1c05df778539800c9f1243fe6b4b"
	if got := HashKey("sk-1234"); got != want {
		t.Fatal(got)
	}
}
