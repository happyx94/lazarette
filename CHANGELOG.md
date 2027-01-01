# Changelog

All notable changes are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[semantic versioning](https://semver.org/).

## [Unreleased]

## [0.2.0] - 2027-01-01

### Changed

- `DeleteKeys` now takes a `*DeleteKeysRequest` and `RemoveTeamMember` takes
  a `*TeamMemberDeleteRequest`, in line with the other calls that send a
  body. This breaks callers of 0.1.0. To migrate:

  ```go
  // 0.1.0
  c.DeleteKeys(ctx, keys, aliases)
  c.RemoveTeamMember(ctx, teamID, userID, "")

  // 0.2.0
  c.DeleteKeys(ctx, &lazarette.DeleteKeysRequest{Keys: keys, KeyAliases: aliases})
  c.RemoveTeamMember(ctx, &lazarette.TeamMemberDeleteRequest{TeamID: teamID, UserID: userID})
  ```

## [0.1.0] - 2026-12-31

### Added

- Client with bearer auth, `WithHTTPClient`, `WithUserAgent`,
  `WithMaxResponseBytes` and typed `*APIError`.
- Keys: generate, update, delete, info, list, regenerate, block, unblock;
  `HashKey`.
- Teams: new, update, delete, info, list, member add, member delete.
- Users: new, update, delete, info, list.
- Models: add, info, delete, list (`/v1/models`).
- Budgets: new, update, delete, info, list.
- Spend: paged spend logs and cost calculation.
- Health: liveliness and readiness.
- Integration tests against the LiteLLM proxy v1.115.1 with Postgres.
- `Extra` on request structs for explicit nulls, empty lists and unmodeled
  fields.
- `IsNotFound`, `IsUnauthorized` (401) and `IsForbidden` (403).

[Unreleased]: https://github.com/happyx94/lazarette/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/happyx94/lazarette/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/happyx94/lazarette/releases/tag/v0.1.0
