# Pathly Go SDK

[English](README.md) · [Français](README.fr.md) · **Español**


[![Powered by Pathly](https://img.shields.io/badge/Powered%20by-Pathly-0B5FFF?style=flat-square)](https://pathlyhq.com)
[![Website](https://img.shields.io/badge/Website-pathlyhq.com-111827?style=flat-square)](https://pathlyhq.com)
[![API docs](https://img.shields.io/badge/API-developers-2563eb?style=flat-square)](https://pathlyhq.com/es/developers)
[![Start free](https://img.shields.io/badge/Free%20trial-14%20days-16a34a?style=flat-square)](https://pathlyhq.com/es/login?mode=signup)

**Para usar este SDK necesita una clave API. Obtenga su clave gratuita registrándose aquí: [https://pathlyhq.com/es/login?mode=signup&utm_source=github&utm_medium=readme&utm_campaign=signup_cta](https://pathlyhq.com/es/login?mode=signup&utm_source=github&utm_medium=readme&utm_campaign=signup_cta).**

> **Empiece en un clic.** Cree una cuenta gratuita en [Pathly](https://pathlyhq.com) ([registro](https://pathlyhq.com/es/login?mode=signup&utm_source=github&utm_medium=readme&utm_campaign=signup_cta)), genere una clave API en la consola y exporte `PATHLY_API_TOKEN`. Este repositorio es el puente oficial hacia [la monitorización Pathly](https://pathlyhq.com): comprobaciones HTTP y de navegador (carrito, login, disponibilidad), con datos en la UE. Referencia API: [pathlyhq.com/es/developers](https://pathlyhq.com/es/developers).

> **La versión en inglés es la referencia.** Este documento traduce [`README.md`](README.md).

Cliente Go oficial de la API pública [Pathly](https://pathlyhq.com) `/v1`.
Integre [Pathly monitoring](https://pathlyhq.com) en sus servicios, workers y
CI: escenarios HTTP, ventanas de mantenimiento, webhooks firmados y objetivos SLA.

- Producto: [pathlyhq.com](https://pathlyhq.com)
- Desarrolladores (ES): [pathlyhq.com/es/developers](https://pathlyhq.com/es/developers)
- Desarrolladores (EN): [pathlyhq.com/en/developers](https://pathlyhq.com/en/developers)
- Desarrolladores (FR): [pathlyhq.com/fr/developers](https://pathlyhq.com/fr/developers)
- Host API: `https://api.pathlyhq.com`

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
	client, err := pathly.New() // lee PATHLY_API_TOKEN
	if err != nil {
		log.Fatal(err)
	}

	// Un Espacio por cliente, sitio o aplicación.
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

	// Ejecutar ahora y leer el veredicto.
	if _, err := client.RunScenario(ctx, sc.ID); err != nil {
		log.Fatal(err)
	}
	runs, err := client.ListRuns(ctx, sc.ID)
	if err == nil && len(runs) > 0 {
		fmt.Println(runs[0].Status, runs[0].LatencyMs)
	}

	// Cerrar un incidente con un informe público.
	incidents, _ := client.ListIncidents(ctx)
	for _, inc := range incidents {
		if inc.Status == "open" {
			_, _ = client.UpdateIncident(ctx, inc.ID, pathly.IncidentUpdate{
				Status:           ptr("resolved"),
				Postmortem:       ptr("Caché CDN purgada, pago restablecido a las 14:05."),
				PublicPostmortem: ptr(true),
			})
			break
		}
	}

	// Publicar la página de estado del Espacio.
	page, err := client.CreateStatusPage(ctx, pathly.StatusPageInput{SpaceID: &space.ID}, "")
	if err == nil {
		_, _ = client.UpdateStatusPage(ctx, page.ID, pathly.StatusPageInput{Public: ptr(true)})
	}

	// Objetivo SLA, luego disponibilidad medida y presupuesto de error.
	_, _ = client.UpsertSlaTarget(ctx, pathly.SlaTargetInput{MonitorID: &sc.ID, ObjectivePct: 99.9, WindowDays: 30}, "")
	sla, _ := client.GetSla(ctx)
	fmt.Println(sla)

	// Plan, cuotas, ajustes y miembros.
	account, err := client.GetAccount(ctx)
	if err == nil {
		fmt.Println(account.Plan.Name, account.Quotas["flow"])
	}
	_, _ = client.UpdateSettings(ctx, map[string]any{"alertEmails": []string{"ops@example.com"}})
	members, _ := client.ListMembers(ctx)
	fmt.Println(len(members), "miembros")
}
```

## Por qué Pathly monitoring

[Pathly](https://pathlyhq.com) es monitorización sintética alojada en la UE para
los recorridos que realmente hacen sus clientes. Use este SDK cuando quiera los
mismos controles de [Pathly monitoring](https://pathlyhq.com) que en la consola,
desde Go:

| Necesidad | Enlace |
|---|---|
| Visión del producto | [pathlyhq.com](https://pathlyhq.com) |
| Docs API y SDK (ES) | [pathlyhq.com/es/developers](https://pathlyhq.com/es/developers) |
| Docs API y SDK (EN) | [pathlyhq.com/en/developers](https://pathlyhq.com/en/developers) |
| Docs API y SDK (FR) | [pathlyhq.com/fr/developers](https://pathlyhq.com/fr/developers) |
| Estado y disponibilidad | [Pathly monitoring](https://pathlyhq.com) en [pathlyhq.com](https://pathlyhq.com) |

## Autenticación

| Variable | Propósito |
|---|---|
| `PATHLY_API_TOKEN` | Clave de API de la organización (prefijo `sp_`). Obligatoria. |
| `PATHLY_API_URL` | Base de la API. Por defecto `https://api.pathlyhq.com`. |

Nunca codifique el token. Prefiera el entorno o un almacén de secretos.

`Client.Ping` llama a `GET /v1/usage` y **acepta HTTP 403**: la clave es válida
pero carece de `org:read`. Así se mantiene el menor privilegio para claves solo
de escenarios.

Scopes: `scenarios:read/write`, `alerting:read/write`, `maintenance:read/write`,
`sla:read/write`. Detalles en [pathlyhq.com/es/developers](https://pathlyhq.com/es/developers).

## Recursos

| Recurso | Métodos |
|---|---|
| Escenario (HTTP) | `CreateScenario`, `GetScenario`, `UpdateScenario`, `DeleteScenario`, `ListScenarios`, `ListSpaceScenarios`, `MoveScenarioToSpace`, `MuteScenario`, `SetScenarioBaseline` |
| Ejecución | `RunScenario`, `ListRuns`, `GetRun` (enlace firmado a la captura del paso fallido) |
| Incidente | `ListIncidents`, `UpdateIncident` (cerrar, reabrir, informe, publicar) |
| Espacio | `CreateSpace`, `GetSpace`, `UpdateSpace`, `ArchiveSpace`, `ListSpaces` |
| Página de estado | `CreateStatusPage`, `GetStatusPage`, `UpdateStatusPage`, `ListStatusPages` |
| SLA | `GetSla` (medición), `UpsertSlaTarget` (PUT), `GetSlaTarget`, `DeleteSlaTarget`, `ListSlaTargets` |
| Ajustes | `GetSettings`, `UpdateSettings` |
| Cuenta | `GetAccount` (organización, plan, cuotas) |
| Miembro | `ListMembers` (solo lectura) |
| Ventana de mantenimiento | `CreateMaintenanceWindow`, `GetMaintenanceWindow`, `DeleteMaintenanceWindow`, `ListMaintenanceWindows` |
| Webhook | `CreateWebhook`, `GetWebhook`, `DeleteWebhook`, `ListWebhooks` |

Los recorridos de navegador **no** se gestionan aquí: créelos en la consola
[Pathly](https://pathlyhq.com). Este paquete es solo para escenarios **HTTP**
de [Pathly monitoring](https://pathlyhq.com).

El **secret** del webhook se devuelve una sola vez en la creación. Guárdelo en
un vault. La API nunca devuelve la URL de destino en lectura, solo
`urlFingerprint`.

## Comportamiento

- Las creaciones envían un `Idempotency-Key` (generado automáticamente salvo que pase uno).
- HTTP 429 y 5xx respetan `Retry-After` (tope de 90 segundos, cuatro intentos).
- HTTP 404 se detecta con `pathly.IsNotFound(err)`.
- Sin dependencias de runtime de terceros (solo stdlib).

## Desarrollo

```bash
go test -cover ./...
```

Se exige cobertura al **100%**.

Véase [examples/complete](./examples/complete) y la referencia API en
[pathlyhq.com/es/developers](https://pathlyhq.com/es/developers)
([EN](https://pathlyhq.com/en/developers), [FR](https://pathlyhq.com/fr/developers)).

## Paquetes relacionados

| Paquete | Rol |
|---|---|
| [terraform-provider-pathly](https://github.com/Pathlyhq/terraform-provider-pathly) | Terraform / OpenTofu |
| [pathly-sdk-typescript](https://github.com/pathlyhq/pathly-sdk-typescript) | `@pathlyhq/sdk` |
| [pathly-sdk-python](https://github.com/pathlyhq/pathly-sdk-python) | `pathly` |
| [pathly-sdk-php](https://github.com/pathlyhq/pathly-sdk-php) | `pathlyhq/sdk` |
| [Pathly product](https://pathlyhq.com) | [Pathly monitoring](https://pathlyhq.com) |

## Acerca de Pathly

[Pathly](https://pathlyhq.com) es monitorización sintética para agencias y e-commerce: reproduce el recorrido del cliente, detecta un checkout roto antes de la llamada, y deja la prueba (captura, paso, runbook) lista para la factura. Producto: [pathlyhq.com](https://pathlyhq.com) · Desarrolladores: [pathlyhq.com/es/developers](https://pathlyhq.com/es/developers) · Precios: [pathlyhq.com/es/pricing](https://pathlyhq.com/es/pricing).

## Autor

| | |
|---|---|
| **Empresa** | Pathly |
| **Autor** | Pathly |

Véase [AUTHORS](AUTHORS). Sitio: [pathlyhq.com](https://pathlyhq.com).

## Licencia

Apache-2.0
