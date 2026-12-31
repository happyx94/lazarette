// Copyright 2026 happyx94
// SPDX-License-Identifier: Apache-2.0

package lazarette_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/happyx94/lazarette"
)

// A tiny stand-in for a proxy so the example runs without one.
func fakeProxy() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/team/new":
			_ = json.NewEncoder(w).Encode(map[string]any{"team_id": "team-123", "team_alias": "search"})
		case "/key/generate":
			_ = json.NewEncoder(w).Encode(map[string]any{"key": "sk-example", "token": "hash-1", "team_id": "team-123", "max_budget": 25})
		case "/key/list":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"keys":        []any{map[string]any{"token": "hash-1", "key_alias": "search-ci", "max_budget": 25, "spend": 0}},
				"total_count": 1, "current_page": 1, "total_pages": 1,
			})
		default:
			http.NotFound(w, r)
		}
	}))
}

func Example() {
	srv := fakeProxy()
	defer srv.Close()

	ctx := context.Background()
	c, err := lazarette.NewClient(srv.URL, "sk-master")
	if err != nil {
		log.Fatal(err)
	}

	team, err := c.NewTeam(ctx, &lazarette.NewTeamRequest{
		TeamParams: lazarette.TeamParams{TeamAlias: lazarette.Ptr("search")},
	})
	if err != nil {
		log.Fatal(err)
	}

	key, err := c.GenerateKey(ctx, &lazarette.GenerateKeyRequest{
		KeyParams: lazarette.KeyParams{
			KeyAlias:       lazarette.Ptr("search-ci"),
			TeamID:         lazarette.Ptr(team.TeamID),
			MaxBudget:      lazarette.Ptr(25.0),
			BudgetDuration: lazarette.Ptr("30d"),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("team:", team.TeamID, "key budget:", *key.MaxBudget)

	keys, err := c.ListKeys(ctx, &lazarette.ListKeysOptions{TeamID: team.TeamID})
	if err != nil {
		log.Fatal(err)
	}
	for _, k := range keys.Keys {
		fmt.Println(k.KeyAlias, k.Spend, *k.MaxBudget)
	}
	// Output:
	// team: team-123 key budget: 25
	// search-ci 0 25
}
