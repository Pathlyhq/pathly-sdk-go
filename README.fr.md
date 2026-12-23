# Pathly SDK Go

[English](README.md) · **Français** · [Español](README.es.md)


[![Powered by Pathly](https://img.shields.io/badge/Powered%20by-Pathly-0B5FFF?style=flat-square)](https://pathlyhq.com)
[![Website](https://img.shields.io/badge/Website-pathlyhq.com-111827?style=flat-square)](https://pathlyhq.com)
[![API docs](https://img.shields.io/badge/API-developers-2563eb?style=flat-square)](https://pathlyhq.com/fr/developers)
[![Start free](https://img.shields.io/badge/Free%20trial-14%20days-16a34a?style=flat-square)](https://pathlyhq.com/fr/login?mode=signup)

**Pour utiliser ce SDK, vous avez besoin d’une clé API. Obtenez votre clé gratuite en vous inscrivant ici : [https://pathlyhq.com/fr/login?mode=signup&utm_source=github&utm_medium=readme&utm_campaign=signup_cta](https://pathlyhq.com/fr/login?mode=signup&utm_source=github&utm_medium=readme&utm_campaign=signup_cta).**

> **Démarrage en un clic.** Créez un compte gratuit sur [Pathly](https://pathlyhq.com) ([inscription](https://pathlyhq.com/fr/login?mode=signup&utm_source=github&utm_medium=readme&utm_campaign=signup_cta)), générez une clé API dans la console, puis exportez `PATHLY_API_TOKEN`. Ce dépôt est le pont officiel vers [la surveillance Pathly](https://pathlyhq.com) — contrôles HTTP et parcours navigateur (panier, connexion, disponibilité), données hébergées dans l’UE. Référence API : [pathlyhq.com/fr/developers](https://pathlyhq.com/fr/developers).

> **La version anglaise fait référence.** Ce document traduit [`README.md`](README.md).

Client Go officiel de l’API publique [Pathly](https://pathlyhq.com) `/v1`.
Pilotez la [supervision Pathly](https://pathlyhq.com) ([Pathly monitoring](https://pathlyhq.com))
depuis vos services : scénarios HTTP, fenêtres de maintenance, webhooks signés
et objectifs de disponibilité.

- Produit : [pathlyhq.com](https://pathlyhq.com)
- Développeurs (FR) : [pathlyhq.com/fr/developers](https://pathlyhq.com/fr/developers)
- Développeurs (EN) : [pathlyhq.com/en/developers](https://pathlyhq.com/en/developers)
- API : `https://api.pathlyhq.com`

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
	client, err := pathly.New() // lit PATHLY_API_TOKEN
	if err != nil {
		log.Fatal(err)
	}

	// Un Espace par client, site ou application.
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

	// Lancer maintenant, puis lire le verdict.
	if _, err := client.RunScenario(ctx, sc.ID); err != nil {
		log.Fatal(err)
	}
	runs, err := client.ListRuns(ctx, sc.ID)
	if err == nil && len(runs) > 0 {
		fmt.Println(runs[0].Status, runs[0].LatencyMs)
	}

	// Clore un incident avec un constat public.
	incidents, _ := client.ListIncidents(ctx)
	for _, inc := range incidents {
		if inc.Status == "open" {
			_, _ = client.UpdateIncident(ctx, inc.ID, pathly.IncidentUpdate{
				Status:           ptr("resolved"),
				Postmortem:       ptr("Cache CDN purgé, paiement rétabli à 14 h 05."),
				PublicPostmortem: ptr(true),
			})
			break
		}
	}

	// Publier la page de statut de l’Espace.
	page, err := client.CreateStatusPage(ctx, pathly.StatusPageInput{SpaceID: &space.ID}, "")
	if err == nil {
		_, _ = client.UpdateStatusPage(ctx, page.ID, pathly.StatusPageInput{Public: ptr(true)})
	}

	// Objectif SLA, puis disponibilité mesurée et budget d’erreur.
	_, _ = client.UpsertSlaTarget(ctx, pathly.SlaTargetInput{MonitorID: &sc.ID, ObjectivePct: 99.9, WindowDays: 30}, "")
	sla, _ := client.GetSla(ctx)
	fmt.Println(sla)

	// Offre, quotas, réglages et membres.
	account, err := client.GetAccount(ctx)
	if err == nil {
		fmt.Println(account.Plan.Name, account.Quotas["flow"])
	}
	_, _ = client.UpdateSettings(ctx, map[string]any{"alertEmails": []string{"ops@example.com"}})
	members, _ := client.ListMembers(ctx)
	fmt.Println(len(members), "membres")
}
```

## Authentification

| Variable | Rôle |
|---|---|
| `PATHLY_API_TOKEN` | Clé d’organisation (`sp_…`). Obligatoire. |
| `PATHLY_API_URL` | Base API. Défaut `https://api.pathlyhq.com`. |

Ne jamais committer la clé. `Ping` tolère un 403 (clé valide sans `org:read`).
Doc API : [pathlyhq.com/fr/developers](https://pathlyhq.com/fr/developers).

Les parcours navigateur se créent dans la console [Pathly](https://pathlyhq.com) :
ce SDK couvre les scénarios **HTTP** de [Pathly monitoring](https://pathlyhq.com).
Le secret webhook n’est renvoyé qu’à la création.

## Ressources

| Ressource | Méthodes |
|---|---|
| Scénario | `CreateScenario`, `GetScenario`, `UpdateScenario`, `DeleteScenario`, `ListScenarios`, `ListSpaceScenarios`, `MoveScenarioToSpace`, `MuteScenario`, `SetScenarioBaseline` |
| Exécution | `RunScenario`, `ListRuns`, `GetRun` |
| Incident | `ListIncidents`, `UpdateIncident` |
| Espace | `CreateSpace`, `GetSpace`, `UpdateSpace`, `ArchiveSpace`, `ListSpaces` |
| Page de statut | `CreateStatusPage`, `GetStatusPage`, `UpdateStatusPage`, `ListStatusPages` |
| SLA | `GetSla`, `UpsertSlaTarget`, `GetSlaTarget`, `DeleteSlaTarget`, `ListSlaTargets` |
| Réglages, compte, membres | `GetSettings`, `UpdateSettings`, `GetAccount`, `ListMembers` |

Les tests exécutent le client contre un serveur simulé à partir du contrat
OpenAPI de l’API (`testdata/openapi.json`).

## Développement

```bash
go test -cover ./...
```

Couverture exigée : **100 %**.

Liens utiles : [pathlyhq.com](https://pathlyhq.com),
[developers EN](https://pathlyhq.com/en/developers),
[developers FR](https://pathlyhq.com/fr/developers).


## Packages associés

| Package | Role |
|---|---|
| [terraform-provider-pathly](https://github.com/Pathlyhq/terraform-provider-pathly) | Terraform / OpenTofu |
| [pathly-sdk-typescript](https://github.com/pathlyhq/pathly-sdk-typescript) | @pathlyhq/sdk |
| [pathly-sdk-python](https://github.com/pathlyhq/pathly-sdk-python) | pathly |
| [pathly-sdk-php](https://github.com/pathlyhq/pathly-sdk-php) | pathlyhq/sdk |
| [pathly-sdk-ruby](https://github.com/pathlyhq/pathly-sdk-ruby) | Ruby gem |
| [Pathly product](https://pathlyhq.com) | [Pathly monitoring](https://pathlyhq.com) |
## À propos de Pathly

[Pathly](https://pathlyhq.com) surveille les parcours clients des agences et e-commerçants : rejoue le tunnel, détecte un checkout cassé avant l’appel du client, et joint la preuve (capture, étape, consigne) à la facture de maintenance. Produit : [pathlyhq.com](https://pathlyhq.com) · Développeurs : [pathlyhq.com/fr/developers](https://pathlyhq.com/fr/developers) · Tarifs : [pathlyhq.com/fr/pricing](https://pathlyhq.com/fr/pricing).

## Auteur

| | |
|---|---|
| **Entreprise** | Pathly |
| **Auteur** | Pathly |

Voir [AUTHORS](AUTHORS). Site : [pathlyhq.com](https://pathlyhq.com).

## Licence

Apache-2.0
