# lazarette

[![Go Reference](https://pkg.go.dev/badge/github.com/happyx94/lazarette.svg)](https://pkg.go.dev/github.com/happyx94/lazarette)
[![ci](https://github.com/happyx94/lazarette/actions/workflows/ci.yml/badge.svg)](https://github.com/happyx94/lazarette/actions/workflows/ci.yml)

Go client for the admin API of the LiteLLM proxy: virtual keys, teams, users, budgets, models, spend and health.

Unofficial. Not affiliated with or endorsed by BerriAI or LiteLLM.

Go tools that manage a LiteLLM proxy (operators, Terraform providers, secrets plugins, key brokers) tend to each write the same admin client. This is that client, once, with tests against a real proxy.

- Standard library only (`net/http`, `encoding/json`)
- `context.Context` on every call
- Optional request fields are pointers, so unset fields are not sent
- Unknown response fields are ignored; most types keep the raw JSON in `Raw`
- Errors come back as `*lazarette.APIError` with the status code and the proxy's message and type
- Response bodies are size capped; keys are redacted from error messages

## Install

```sh
go get github.com/happyx94/lazarette
```

Requires Go 1.23 or newer.

## Usage

Create a team, give it a key with a monthly budget, then list the team's keys:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/happyx94/lazarette"
)

func main() {
	ctx := context.Background()
	c, err := lazarette.NewClient("http://localhost:4000", os.Getenv("LITELLM_MASTER_KEY"))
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
	// key.Key is the secret. The proxy only returns it here.
	fmt.Println("new key for team", team.TeamID, "hash", lazarette.HashKey(key.Key))

	keys, err := c.ListKeys(ctx, &lazarette.ListKeysOptions{TeamID: team.TeamID})
	if err != nil {
		log.Fatal(err)
	}
	for _, k := range keys.Keys {
		fmt.Println(k.KeyAlias, k.Spend)
	}
}
```

Handling errors:

```go
info, err := c.KeyInfo(ctx, lazarette.HashKey(secret))
var apiErr *lazarette.APIError
if errors.As(err, &apiErr) {
	log.Printf("proxy said %d %s: %s", apiErr.StatusCode, apiErr.Type, apiErr.Message)
}
```

Pass key hashes (`HashKey`) rather than secrets to lookups that use query strings, such as `KeyInfo`, so secrets stay out of access logs.

## Coverage

| Area | Methods | Endpoints |
|---|---|---|
| Keys | `GenerateKey`, `UpdateKey`, `DeleteKeys`, `KeyInfo`, `ListKeys`, `RegenerateKey`, `BlockKey`, `UnblockKey` | `/key/*` |
| Teams | `NewTeam`, `UpdateTeam`, `DeleteTeams`, `TeamInfo`, `ListTeams`, `AddTeamMembers`, `RemoveTeamMember` | `/team/*` |
| Users | `NewUser`, `UpdateUser`, `DeleteUsers`, `UserInfo`, `ListUsers` | `/user/*` |
| Models | `AddModel`, `ModelInfo`, `DeleteModel`, `ListModels` | `/model/new`, `/model/info`, `/model/delete`, `/v1/models` |
| Budgets | `NewBudget`, `UpdateBudget`, `DeleteBudget`, `BudgetInfo`, `ListBudgets` | `/budget/*` |
| Spend | `SpendLogs`, `CalculateSpend` | `/spend/logs/v2`, `/spend/calculate` |
| Health | `Liveliness`, `Readiness` | `/health/liveliness`, `/health/readiness` |

Endpoints that need an enterprise license (spend reports, tag spend), beta or deprecated ones are left out. `RegenerateKey` is included but the proxy only allows it with an enterprise license; without one you get an `*APIError`.

## Proxy versions

Tested in CI against the LiteLLM proxy image `ghcr.io/berriai/litellm:v1.115.1` with Postgres. Other recent versions should work; open an issue if a field moved.

Almost everything here needs a proxy backed by a database (`DATABASE_URL`) and the master key. `AddModel` and `DeleteModel` also need `STORE_MODEL_IN_DB=True`. Only the health calls work without a database.

## Tests

```sh
go test -race ./...
```

Integration tests run against a real proxy:

```sh
LAZARETTE_PROXY_URL=http://localhost:4000 LAZARETTE_MASTER_KEY=sk-... \
  go test -tags integration -run Integration -v ./...
```

They create and delete their own team, user, key, budget and model. Point them at a throwaway proxy.

## License

Apache-2.0. Copyright 2026 happyx94.
