# Pathly Go SDK

**English** · [Français](README.fr.md) · [Español](README.es.md)


[![Powered by Pathly](https://img.shields.io/badge/Powered%20by-Pathly-0B5FFF?style=flat-square)](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go)
[![Website](https://img.shields.io/badge/Website-pathlyhq.com-111827?style=flat-square)](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go)
[![API docs](https://img.shields.io/badge/API-developers-2563eb?style=flat-square)](https://pathlyhq.com/en/developers?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go)
[![Start free](https://img.shields.io/badge/Solo-start%20free-16a34a?style=flat-square)](https://pathlyhq.com/en/login?mode=signup&utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go)
[![Checkout verified by Pathly](https://pathlyhq.com/api/v1/badge/pathlyhq.com.svg)](https://pathlyhq.com/en?src=badge&utm_source=github-readme&utm_medium=readme&utm_campaign=pathly-sdk-go)

**See also:** [AttackScout](https://attackscout.com/?utm_source=github-readme&utm_medium=readme&utm_campaign=pathly-sdk-go), a free external security audit of any website.

**To use this SDK, you need an API key. Get your free API key by signing up here: [https://pathlyhq.com/en/login?mode=signup&utm_source=github&utm_medium=readme&utm_campaign=signup_cta](https://pathlyhq.com/en/login?mode=signup&utm_source=github&utm_medium=readme&utm_campaign=signup_cta).**

> **Get started in one click.** Create a free account on [Pathly](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) ([sign up](https://pathlyhq.com/en/login?mode=signup&utm_source=github&utm_medium=readme&utm_campaign=signup_cta)), create an API key in the console, then export `PATHLY_API_TOKEN`. This project is the official bridge to [Pathly monitoring](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) — real-browser and HTTP checks for checkout, login and availability, with data hosted in the EU. Full API reference: [pathlyhq.com/en/developers](https://pathlyhq.com/en/developers?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go).

**Guides:** [Pathly with Go SDK](https://pathlyhq.com/en/developers/sdk-go?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) · [Try a Flow on your own site, no account needed](https://pathlyhq.com/en/try-flow?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go)

Official Go client for the [Pathly](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) public `/v1` API.
Wire [Pathly monitoring](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) into your services, workers and
CI: HTTP scenarios, runs, incidents, Spaces, status pages, SLA objectives and
their measure, settings, account, members, maintenance windows and signed webhooks.

- Product: [pathlyhq.com](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go)
- Developers (EN): [pathlyhq.com/en/developers](https://pathlyhq.com/en/developers?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go)
- Developers (FR): [pathlyhq.com/fr/developers](https://pathlyhq.com/fr/developers?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go)
- API host: `https://api.pathlyhq.com`

```bash
go get github.com/pathlyhq/pathly-sdk-go
export PATHLY_API_TOKEN="sp_…"
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/pathlyhq/pathly-sdk-go"
)

func ptr[T any](v T) *T { return &v }

func main() {
	ctx := context.Background()
	client, err := pathly.New() // reads PATHLY_API_TOKEN
	if err != nil {
		log.Fatal(err)
	}

	// One Space per client, site or application.
	space, err := client.CreateSpace(ctx, pathly.SpaceInput{Name: ptr("Acme Shop"), Kind: ptr("client")})
	if err != nil {
		log.Fatal(err)
	}

	sc, err := client.CreateScenario(ctx, pathly.ScenarioInput{
		Name:        ptr("Checkout"),
		URL:         ptr("https://shop.example.com/cart"),
		IntervalSec: ptr(int64(300)),
		SpaceID:     &space.ID,
	}, "")
	if err != nil {
		log.Fatal(err)
	}

	// Run it now, then read the verdict.
	if _, err := client.RunScenario(ctx, sc.ID); err != nil {
		log.Fatal(err)
	}
	runs, err := client.ListRuns(ctx, sc.ID)
	if err == nil && len(runs) > 0 {
		fmt.Println(runs[0].Status, runs[0].LatencyMs)
	}

	// Close an incident with a public postmortem.
	incidents, _ := client.ListIncidents(ctx)
	for _, inc := range incidents {
		if inc.Status == "open" {
			_, _ = client.UpdateIncident(ctx, inc.ID, pathly.IncidentUpdate{
				Status:           ptr("resolved"),
				Postmortem:       ptr("CDN cache purged, checkout back at 14:05."),
				PublicPostmortem: ptr(true),
			})
			break
		}
	}

	// Publish the status page of the Space.
	page, err := client.CreateStatusPage(ctx, pathly.StatusPageInput{SpaceID: &space.ID}, "")
	if err == nil {
		_, _ = client.UpdateStatusPage(ctx, page.ID, pathly.StatusPageInput{Public: ptr(true)})
	}

	// SLA objective, then its measured uptime and error budget.
	_, _ = client.UpsertSlaTarget(ctx, pathly.SlaTargetInput{MonitorID: &sc.ID, ObjectivePct: 99.9, WindowDays: 30}, "")
	sla, _ := client.GetSla(ctx)
	fmt.Println(sla)

	// Plan, quotas, settings and members.
	account, err := client.GetAccount(ctx)
	if err == nil {
		fmt.Println(account.Plan.Name, account.Quotas["flow"])
	}
	_, _ = client.UpdateSettings(ctx, map[string]any{"alertEmails": []string{"ops@example.com"}})
	members, _ := client.ListMembers(ctx)
	fmt.Println(len(members), "members")
}
```

## Why Pathly monitoring

[Pathly](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) is EU-hosted synthetic monitoring for the journeys
your customers actually take. Use this SDK when you want the same [Pathly
monitoring](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) controls as the console, from Go:

| Need | Link |
|---|---|
| Product overview | [pathlyhq.com](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) |
| API & SDK docs (EN) | [pathlyhq.com/en/developers](https://pathlyhq.com/en/developers?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) |
| API & SDK docs (FR) | [pathlyhq.com/fr/developers](https://pathlyhq.com/fr/developers?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) |
| Status & uptime story | [Pathly monitoring](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) on [pathlyhq.com](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) |

## Authentication

| Variable | Purpose |
|---|---|
| `PATHLY_API_TOKEN` | Organization API key (`sp_` prefix). Required. |
| `PATHLY_API_URL` | API base. Defaults to `https://api.pathlyhq.com`. |

Never hard-code the token. Prefer the environment or a secret store.

`Client.Ping` calls `GET /v1/usage` and **accepts HTTP 403**: the key is valid
but lacks `org:read`. That keeps least privilege for scenario-only keys.

Scopes: `scenarios:read/write`, `runs:read`, `runs:trigger`, `incidents:read/write`,
`org:read/write` (Spaces, settings, account), `status:read/write`, `members:read`,
`alerting:read/write`, `maintenance:read/write`, `sla:read/write`. Details on [pathlyhq.com/en/developers](https://pathlyhq.com/en/developers?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go).

## Resources

| Resource | Methods |
|---|---|
| Scenario (HTTP) | `CreateScenario`, `GetScenario`, `UpdateScenario`, `DeleteScenario`, `ListScenarios`, `ListSpaceScenarios`, `MoveScenarioToSpace`, `MuteScenario`, `SetScenarioBaseline` |
| Run | `RunScenario`, `ListRuns`, `GetRun` (signed screenshot link of a failed step) |
| Incident | `ListIncidents`, `UpdateIncident` (resolve, reopen, postmortem, publish) |
| Space | `CreateSpace`, `GetSpace`, `UpdateSpace`, `ArchiveSpace`, `ListSpaces` |
| Status page | `CreateStatusPage`, `GetStatusPage`, `UpdateStatusPage`, `ListStatusPages` |
| SLA | `GetSla` (measured), `UpsertSlaTarget` (PUT), `GetSlaTarget`, `DeleteSlaTarget`, `ListSlaTargets` |
| Settings | `GetSettings`, `UpdateSettings` |
| Account | `GetAccount` (organization, plan, quotas) |
| Member | `ListMembers` (read only) |
| Maintenance window | `CreateMaintenanceWindow`, `GetMaintenanceWindow`, `DeleteMaintenanceWindow`, `ListMaintenanceWindows` |
| Webhook | `CreateWebhook`, `GetWebhook`, `DeleteWebhook`, `ListWebhooks` |

`Run` and `Incident` map the API's snake_case fields and keep the whole row in
`Raw`.

Browser journeys are **not** managed here: create them in the [Pathly](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go)
console. This package is for **HTTP** [Pathly monitoring](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go)
scenarios only.

The webhook **secret** is returned once at creation. Store it in a vault. The
API never returns the destination URL on read, only `urlFingerprint`.

## Behavior

- Creates send an `Idempotency-Key` (auto-generated unless you pass one).
- HTTP 429 and 5xx honour `Retry-After` (capped at 90 seconds, four attempts).
- HTTP 404 is detectable with `pathly.IsNotFound(err)`.
- Zero third-party runtime dependencies (stdlib only).
- Tests run the client against a server simulated from the API OpenAPI contract
  (`testdata/openapi.json`): a call the contract does not describe fails CI.

## Development

```bash
go test -cover ./...
```

Coverage is required at **100%**.

See [examples/complete](./examples/complete) and the API reference on
[pathlyhq.com/en/developers](https://pathlyhq.com/en/developers?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go)
([FR](https://pathlyhq.com/fr/developers?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go)).

## Related packages

| Package | Role |
|---|---|
| [terraform-provider-pathly](https://github.com/Pathlyhq/terraform-provider-pathly) | Terraform / OpenTofu |
| [pathly-sdk-typescript](https://github.com/pathlyhq/pathly-sdk-typescript) | `@pathlyhq/sdk` |
| [pathly-sdk-python](https://github.com/pathlyhq/pathly-sdk-python) | `pathly` |
| [pathly-sdk-php](https://github.com/pathlyhq/pathly-sdk-php) | `pathlyhq/sdk` |
| [Pathly product](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) | [Pathly monitoring](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) |

## About Pathly

[Pathly](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) is synthetic monitoring for agencies and e-commerce: replay the customer journey, catch broken checkouts before your clients call, and keep evidence (screenshot, step, runbook) ready for the invoice. Product: [pathlyhq.com](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) · Developers: [pathlyhq.com/en/developers](https://pathlyhq.com/en/developers?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go) · Status & pricing: [pathlyhq.com/en/pricing](https://pathlyhq.com/en/pricing?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go).

## Author

| | |
|---|---|
| **Company** | Pathly |
| **Author** | Pathly |

See [AUTHORS](AUTHORS). Homepage: [pathlyhq.com](https://pathlyhq.com/en?utm_source=github&utm_medium=readme&utm_campaign=pathly-sdk-go).

## License

Apache-2.0
