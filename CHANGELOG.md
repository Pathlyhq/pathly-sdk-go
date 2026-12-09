# Changelog

## [0.3.0](https://github.com/Pathlyhq/pathly-sdk-go/compare/v0.2.0...v0.3.0) (2026-12-09)


### Features

* runs, incidents, Spaces, status pages, settings, account, members and SLA (0.2.0) ([09c011e](https://github.com/Pathlyhq/pathly-sdk-go/commit/09c011eca7f2cb6409f3c0442728e7802186b24d))


### Bug Fixes

* avoid bare URL+). in package comment (pageview junk) ([bf79626](https://github.com/Pathlyhq/pathly-sdk-go/commit/bf79626871d6003b3aff9db6835e458756cd3917))

## 0.2.0 — 2026-12-09

### Added

- Runs: `RunScenario`, `ListRuns`, `GetRun` (verdict and signed screenshot link of the failed step).
- Incidents: `ListIncidents`, `UpdateIncident` (resolve, reopen, write and publish the postmortem).
- Spaces: `CreateSpace`, `GetSpace`, `UpdateSpace`, `ArchiveSpace`, `ListSpaces`.
- Status pages: `CreateStatusPage`, `GetStatusPage`, `UpdateStatusPage`, `ListStatusPages`.
- Settings (`GetSettings`, `UpdateSettings`), account (`GetAccount`), members (`ListMembers`), measured SLA (`GetSla`), `SetScenarioBaseline`.
- `SpaceID` on `Scenario` and `ScenarioInput`, `ListSpaceScenarios` and `MoveScenarioToSpace` (pathly#256).
- Contract tests: the SDK runs against a server simulated from the API OpenAPI contract.

### Fixed

- `ListWebhooks`, `ListMaintenanceWindows` and `ListSlaTargets` no longer send `limit` and `cursor`, which these routes do not take.

## 0.1.1 — 2026-09-26

- `ScenarioInput.HttpChain` for Chain hops (`httpChain` on `/v1/scenarios`).

## 0.1.0 — 2026-09-23

- First publish: Go client for Pathly monitoring HTTP scenarios, webhooks,
  maintenance windows and SLA targets.
- `Idempotency-Key` on creates, retries (`Retry-After`, max 4, 90 s cap).
- `Ping` via `GET /v1/usage` (403 accepted).
- Stdlib only.
