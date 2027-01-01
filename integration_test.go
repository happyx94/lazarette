// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

//go:build integration

package lazarette_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/happyx94/lazarette"
)

// Run against a real proxy with a database:
//
//	LAZARETTE_PROXY_URL=http://localhost:4000 LAZARETTE_MASTER_KEY=sk-... \
//	  go test -tags integration -run Integration -v ./...
//
// The proxy needs STORE_MODEL_IN_DB=True for the model calls.
func TestIntegration(t *testing.T) {
	base, key := os.Getenv("LAZARETTE_PROXY_URL"), os.Getenv("LAZARETTE_MASTER_KEY")
	if base == "" || key == "" {
		t.Skip("LAZARETTE_PROXY_URL and LAZARETTE_MASTER_KEY not set")
	}
	c, err := lazarette.NewClient(base, key, lazarette.WithUserAgent("lazarette-integration"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	suffix := fmt.Sprint(time.Now().UnixNano())

	t.Run("health", func(t *testing.T) {
		deadline := time.Now().Add(3 * time.Minute)
		for {
			r, err := c.Readiness(ctx)
			if err == nil && r.DB == "connected" {
				t.Logf("proxy ready, db %s", r.DB)
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("proxy not ready: %v %+v", err, r)
			}
			time.Sleep(3 * time.Second)
		}
		msg, err := c.Liveliness(ctx)
		if err != nil || msg == "" {
			t.Fatalf("liveliness: %q %v", msg, err)
		}
	})

	modelName := "fake-" + suffix
	var modelID string
	t.Run("models", func(t *testing.T) {
		m, err := c.AddModel(ctx, &lazarette.ModelRequest{
			ModelName: modelName,
			LiteLLMParams: lazarette.Object{
				"model":    "openai/fake-model",
				"api_base": "http://127.0.0.1:9/v1",
				"api_key":  "not-a-real-key",
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		modelID = m.ModelID
		if modelID == "" {
			t.Fatalf("no model id: %+v", m)
		}
		// The router picks up DB models on a timer; poll briefly.
		var found bool
		for i := 0; i < 20 && !found; i++ {
			ds, err := c.ModelInfo(ctx, "")
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range ds {
				if d.ID() == modelID {
					found = true
					if d.ModelName != modelName {
						t.Fatalf("model name %q", d.ModelName)
					}
				}
			}
			if !found {
				time.Sleep(3 * time.Second)
			}
		}
		if !found {
			t.Fatalf("model %s not in /model/info", modelID)
		}
		ms, err := c.ListModels(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(ms, func(e lazarette.ModelEntry) bool { return e.ID == modelName }) {
			t.Fatalf("model %s not in /v1/models: %+v", modelName, ms)
		}
	})

	var teamID string
	t.Run("teams", func(t *testing.T) {
		tm, err := c.NewTeam(ctx, &lazarette.NewTeamRequest{
			TeamParams: lazarette.TeamParams{TeamAlias: lazarette.Ptr("it-" + suffix), MaxBudget: lazarette.Ptr(100.0)},
		})
		if err != nil {
			t.Fatal(err)
		}
		teamID = tm.TeamID
		if teamID == "" || tm.MaxBudget == nil || *tm.MaxBudget != 100 {
			t.Fatalf("%+v", tm)
		}
		up, err := c.UpdateTeam(ctx, &lazarette.UpdateTeamRequest{TeamID: teamID, TeamParams: lazarette.TeamParams{MaxBudget: lazarette.Ptr(50.0)}})
		if err != nil {
			t.Fatal(err)
		}
		if up.MaxBudget == nil || *up.MaxBudget != 50 {
			t.Fatalf("update: %+v", up)
		}
		info, err := c.TeamInfo(ctx, teamID)
		if err != nil {
			t.Fatal(err)
		}
		if info.Team.TeamAlias != "it-"+suffix {
			t.Fatalf("info: %+v", info)
		}
		ts, err := c.ListTeams(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(ts, func(x lazarette.Team) bool { return x.TeamID == teamID }) {
			t.Fatal("team not listed")
		}
	})

	userID := "it-user-" + suffix
	t.Run("users", func(t *testing.T) {
		u, err := c.NewUser(ctx, &lazarette.NewUserRequest{
			UserID:        lazarette.Ptr(userID),
			UserParams:    lazarette.UserParams{UserEmail: lazarette.Ptr(userID + "@example.com"), UserRole: lazarette.Ptr(lazarette.RoleInternalUser)},
			AutoCreateKey: lazarette.Ptr(false),
		})
		if err != nil {
			t.Fatal(err)
		}
		if u.UserID != userID {
			t.Fatalf("%+v", u)
		}
		up, err := c.UpdateUser(ctx, &lazarette.UpdateUserRequest{UserID: lazarette.Ptr(userID), UserParams: lazarette.UserParams{MaxBudget: lazarette.Ptr(7.0)}})
		if err != nil {
			t.Fatal(err)
		}
		if up.MaxBudget == nil || *up.MaxBudget != 7 {
			t.Fatalf("update: %+v", up)
		}
		if _, err := c.AddTeamMembers(ctx, &lazarette.TeamMemberAddRequest{
			TeamID: teamID, Member: []lazarette.Member{{UserID: userID, Role: "user"}}, MaxBudgetInTeam: lazarette.Ptr(5.0),
		}); err != nil {
			t.Fatal(err)
		}
		info, err := c.UserInfo(ctx, userID)
		if err != nil {
			t.Fatal(err)
		}
		if info.User.UserID != userID || !slices.Contains(info.User.Teams, teamID) {
			t.Fatalf("info: %+v", info.User)
		}
		l, err := c.ListUsers(ctx, &lazarette.ListUsersOptions{UserIDs: []string{userID}})
		if err != nil {
			t.Fatal(err)
		}
		if l.Total < 1 || len(l.Users) < 1 || l.Users[0].UserID != userID {
			t.Fatalf("list: %+v", l)
		}
	})

	t.Run("keys", func(t *testing.T) {
		alias := "it-key-" + suffix
		k, err := c.GenerateKey(ctx, &lazarette.GenerateKeyRequest{
			KeyParams: lazarette.KeyParams{
				KeyAlias:       lazarette.Ptr(alias),
				TeamID:         lazarette.Ptr(teamID),
				MaxBudget:      lazarette.Ptr(10.0),
				BudgetDuration: lazarette.Ptr("30d"),
				Metadata:       map[string]any{"owner": "integration"},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if k.Key == "" || k.TeamID != teamID {
			t.Fatalf("%+v", k)
		}
		hash := lazarette.HashKey(k.Key)
		if k.Token != "" && k.Token != hash {
			t.Fatalf("token %q != HashKey %q", k.Token, hash)
		}
		info, err := c.KeyInfo(ctx, hash)
		if err != nil {
			t.Fatal(err)
		}
		if info.KeyAlias != alias || info.MaxBudget == nil || *info.MaxBudget != 10 {
			t.Fatalf("info: %+v", info)
		}
		l, err := c.ListKeys(ctx, &lazarette.ListKeysOptions{TeamID: teamID, Size: 10})
		if err != nil {
			t.Fatal(err)
		}
		if l.TotalCount < 1 || !slices.ContainsFunc(l.Keys, func(x lazarette.Key) bool { return x.KeyAlias == alias }) {
			t.Fatalf("list: %+v", l)
		}
		up, err := c.UpdateKey(ctx, &lazarette.UpdateKeyRequest{Key: lazarette.Ptr(hash), KeyParams: lazarette.KeyParams{MaxBudget: lazarette.Ptr(20.0)}})
		if err != nil {
			t.Fatal(err)
		}
		if up.MaxBudget == nil || *up.MaxBudget != 20 {
			t.Fatalf("update: %+v", up)
		}
		b, err := c.BlockKey(ctx, hash)
		if err != nil {
			t.Fatal(err)
		}
		if b.Blocked == nil || !*b.Blocked {
			t.Fatalf("block: %+v", b)
		}
		ub, err := c.UnblockKey(ctx, hash)
		if err != nil {
			t.Fatal(err)
		}
		if ub.Blocked == nil || *ub.Blocked {
			t.Fatalf("unblock: %+v", ub)
		}
		// Regenerate needs an enterprise license on the proxy. Without one
		// the proxy refuses, which still checks the error path.
		rk, err := c.RegenerateKey(ctx, &lazarette.RegenerateKeyRequest{Key: hash})
		var regenErr *lazarette.APIError
		switch {
		case err == nil:
			if rk.Key == "" || rk.Key == k.Key {
				t.Fatalf("regenerate: %+v", rk)
			}
		case errors.As(err, &regenErr) && strings.Contains(regenErr.Message, "Enterprise"):
			t.Logf("regenerate refused without license: %d", regenErr.StatusCode)
		default:
			t.Fatal(err)
		}
		deleted, err := c.DeleteKeys(ctx, &lazarette.DeleteKeysRequest{KeyAliases: []string{alias}})
		if err != nil {
			t.Fatal(err)
		}
		if len(deleted) != 1 {
			t.Fatalf("deleted %v", deleted)
		}
		_, err = c.KeyInfo(ctx, lazarette.HashKey("sk-does-not-exist-"+suffix))
		var ae *lazarette.APIError
		if !errors.As(err, &ae) {
			t.Fatalf("want APIError for unknown key, got %v", err)
		}
		t.Logf("unknown key: status %d type %q", ae.StatusCode, ae.Type)
	})

	t.Run("budgets", func(t *testing.T) {
		id := "it-budget-" + suffix
		b, err := c.NewBudget(ctx, &lazarette.BudgetRequest{BudgetID: lazarette.Ptr(id), MaxBudget: lazarette.Ptr(3.0), BudgetDuration: lazarette.Ptr("1d")})
		if err != nil {
			t.Fatal(err)
		}
		if b.BudgetID != id || b.MaxBudget == nil || *b.MaxBudget != 3 {
			t.Fatalf("%+v", b)
		}
		if _, err := c.UpdateBudget(ctx, &lazarette.BudgetRequest{BudgetID: lazarette.Ptr(id), MaxBudget: lazarette.Ptr(4.0)}); err != nil {
			t.Fatal(err)
		}
		bs, err := c.BudgetInfo(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if len(bs) != 1 || bs[0].MaxBudget == nil || *bs[0].MaxBudget != 4 {
			t.Fatalf("info: %+v", bs)
		}
		all, err := c.ListBudgets(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(all, func(x lazarette.Budget) bool { return x.BudgetID == id }) {
			t.Fatal("budget not listed")
		}
		if err := c.DeleteBudget(ctx, id); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("spend", func(t *testing.T) {
		now := time.Now().UTC()
		p, err := c.SpendLogs(ctx, &lazarette.SpendLogsOptions{Start: now.Add(-24 * time.Hour), End: now.Add(time.Hour)})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("spend logs total %d", p.Total)
		cost, err := c.CalculateSpend(ctx, "gpt-4o-mini", []map[string]any{{"role": "user", "content": "hello there"}})
		if err != nil {
			t.Fatal(err)
		}
		if cost <= 0 {
			t.Fatalf("cost %v", cost)
		}
	})

	t.Run("cleanup", func(t *testing.T) {
		if err := c.RemoveTeamMember(ctx, &lazarette.TeamMemberDeleteRequest{TeamID: teamID, UserID: userID}); err != nil {
			t.Fatal(err)
		}
		if err := c.DeleteUsers(ctx, userID); err != nil {
			t.Fatal(err)
		}
		if err := c.DeleteTeams(ctx, teamID); err != nil {
			t.Fatal(err)
		}
		if _, err := c.TeamInfo(ctx, teamID); err == nil {
			t.Fatal("team still there after delete")
		}
		if modelID != "" {
			if err := c.DeleteModel(ctx, modelID); err != nil {
				t.Fatal(err)
			}
		}
	})
}
