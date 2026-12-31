# Changelog

All notable changes are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[semantic versioning](https://semver.org/).

## [Unreleased]

### Added

- Client with bearer auth, `WithHTTPClient`, `WithUserAgent`,
  `WithMaxResponseBytes` and typed `*APIError`.
- Keys: generate, update, delete, info, list, regenerate, block, unblock;
  `HashKey`.
- Teams: new, update, delete, info, list, member add, member delete.
- Users: new, update, delete, info, list.
- Models: add, info, delete, list (`/v1/models`).
- Budgets: new, update, delete, info, list.
- Spend: paged spend logs, team and user spend reports, cost calculation.
- Health: liveliness and readiness.
- Integration tests against the LiteLLM proxy v1.115.1 with Postgres.
