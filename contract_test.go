package pathly

// The SDK against a server simulated from the API contract (see
// mockserver_test.go). Every operation of the contract must be called once by
// TestContract, so a route added to the SDK without its contract, or the
// other way round, breaks the build.

import (
	"context"
	"reflect"
	"testing"
	"time"
)

const (
	scenarioUUID = "11111111-1111-4111-8111-111111111111"
	runUUID      = "22222222-2222-4222-8222-222222222222"
	incidentUUID = "33333333-3333-4333-8333-333333333333"
	spaceUUID    = "44444444-4444-4444-8444-444444444444"
	pageUUID     = "55555555-5555-4555-8555-555555555555"
	webhookUUID  = "66666666-6666-4666-8666-666666666666"
	windowUUID   = "77777777-7777-4777-8777-777777777777"
	targetUUID   = "88888888-8888-4888-8888-888888888888"
)

func ptr[T any](v T) *T { return &v }

func merge(base map[string]any, body any) map[string]any {
	out := map[string]any{}
	for k, v := range base {
		out[k] = v
	}
	if m, ok := body.(map[string]any); ok {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

// mustOK returns v, or fails the test through a panic when err is set.
func mustOK[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestContract(t *testing.T) {
	ctx := context.Background()
	srv := newMockServer(t)
	c, err := New(WithToken("test-token"), WithBaseURL(srv.URL), WithSleep(func(time.Duration) {}))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("scenarios and Space filing", func(t *testing.T) {
		srv.on(t, "post_v1_scenarios", func(r recorded) reply {
			return reply{Status: 201, Body: merge(map[string]any{"id": scenarioUUID}, r.Body)}
		})
		created := mustOK(c.CreateScenario(ctx, ScenarioInput{
			Name: ptr("Checkout"), Type: ptr("http"), URL: ptr("https://shop.example.com/"),
			IntervalSec: ptr(int64(300)), SpaceID: ptr(spaceUUID),
		}, ""))
		if created.SpaceID == nil || *created.SpaceID != spaceUUID {
			t.Fatalf("spaceId: %v", created.SpaceID)
		}
		if srv.last().Header.Get("Idempotency-Key") == "" {
			t.Fatal("no Idempotency-Key")
		}

		srv.on(t, "get_v1_scenarios__id_", func(recorded) reply {
			return reply{Body: map[string]any{"id": scenarioUUID, "name": "Checkout"}}
		})
		mustOK(c.GetScenario(ctx, scenarioUUID))

		srv.on(t, "patch_v1_scenarios__id_", func(r recorded) reply {
			return reply{Body: merge(map[string]any{"id": scenarioUUID}, r.Body)}
		})
		mustOK(c.UpdateScenario(ctx, scenarioUUID, ScenarioInput{Name: ptr("Checkout 2")}))
		out := mustOK(c.MoveScenarioToSpace(ctx, scenarioUUID, nil))
		if out.SpaceID != nil || !reflect.DeepEqual(srv.last().Body, map[string]any{"spaceId": nil}) {
			t.Fatalf("move out of Space: %v", srv.last().Body)
		}
		mustOK(c.MoveScenarioToSpace(ctx, scenarioUUID, ptr(spaceUUID)))

		srv.on(t, "get_v1_scenarios", func(r recorded) reply {
			return reply{Body: map[string]any{"items": []any{
				map[string]any{"id": scenarioUUID, "spaceId": r.Query.Get("space_id")},
			}}}
		})
		inSpace := mustOK(c.ListSpaceScenarios(ctx, spaceUUID))
		if *inSpace[0].SpaceID != spaceUUID || srv.last().Query.Get("limit") != "200" {
			t.Fatalf("space filter: %v", srv.last().Query)
		}
		mustOK(c.ListScenarios(ctx))
		if srv.last().Query.Has("space_id") {
			t.Fatal("space_id sent without filter")
		}

		if err := c.MuteScenario(ctx, scenarioUUID, ptr("2099-01-01T00:00:00Z")); err != nil {
			t.Fatal(err)
		}
		srv.on(t, "post_v1_scenarios__id__baseline", func(recorded) reply {
			return reply{Body: map[string]any{"ok": true, "baselineRunId": runUUID}}
		})
		if id := mustOK(c.SetScenarioBaseline(ctx, scenarioUUID)); id != runUUID {
			t.Fatalf("baseline: %s", id)
		}
		if err := c.DeleteScenario(ctx, scenarioUUID); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("runs", func(t *testing.T) {
		srv.on(t, "post_v1_scenarios__id__run", func(recorded) reply {
			return reply{Body: map[string]any{"ok": true, "queued": true, "jobId": "job-1"}}
		})
		if tr := mustOK(c.RunScenario(ctx, scenarioUUID)); !tr.Queued || *tr.JobID != "job-1" {
			t.Fatalf("trigger: %+v", tr)
		}

		srv.on(t, "get_v1_runs", func(r recorded) reply {
			if r.Query.Get("cursor") != "" {
				return reply{Body: map[string]any{"items": []any{map[string]any{"id": runUUID, "status": "ok"}}}}
			}
			return reply{Body: map[string]any{
				"items":      []any{map[string]any{"id": runUUID, "status": "fail", "extra": 1}},
				"nextCursor": "next",
			}}
		})
		runs := mustOK(c.ListRuns(ctx, scenarioUUID))
		if len(runs) != 2 || runs[0].Status != "fail" || runs[0].Raw["extra"] != float64(1) {
			t.Fatalf("runs: %+v", runs)
		}
		if srv.last().Query.Get("scenarioId") != scenarioUUID {
			t.Fatalf("scenarioId: %v", srv.last().Query)
		}
		mustOK(c.ListRuns(ctx, ""))
		if srv.last().Query.Has("scenarioId") {
			t.Fatal("scenarioId sent without filter")
		}

		srv.on(t, "get_v1_runs__id_", func(recorded) reply {
			return reply{Body: map[string]any{"id": runUUID, "status": "fail", "screenshotUrl": "https://api.example/s"}}
		})
		if run := mustOK(c.GetRun(ctx, runUUID)); *run.ScreenshotURL != "https://api.example/s" {
			t.Fatalf("run: %+v", run)
		}
	})

	t.Run("incidents and members", func(t *testing.T) {
		srv.on(t, "get_v1_incidents", func(recorded) reply {
			return reply{Body: map[string]any{"items": []any{map[string]any{"id": incidentUUID, "status": "open"}}}}
		})
		if inc := mustOK(c.ListIncidents(ctx)); inc[0].Status != "open" || inc[0].Raw["id"] != incidentUUID {
			t.Fatalf("incidents: %+v", inc)
		}
		srv.on(t, "patch_v1_incidents__id_", func(r recorded) reply {
			return reply{Body: map[string]any{"item": merge(map[string]any{"id": incidentUUID}, r.Body)}}
		})
		closed := mustOK(c.UpdateIncident(ctx, incidentUUID, IncidentUpdate{
			Status: ptr("resolved"), Postmortem: ptr("CDN purge"), PublicPostmortem: ptr(true),
		}))
		if closed.Status != "resolved" {
			t.Fatalf("incident: %+v", closed)
		}

		srv.on(t, "get_v1_members", func(recorded) reply {
			return reply{Body: map[string]any{"items": []any{map[string]any{"id": "u1", "email": "ops@example.com", "role": "owner"}}}}
		})
		if members := mustOK(c.ListMembers(ctx)); members[0].Role != "owner" {
			t.Fatalf("members: %+v", members)
		}
	})

	t.Run("Spaces", func(t *testing.T) {
		srv.on(t, "post_v1_spaces", func(r recorded) reply {
			return reply{Status: 201, Body: merge(map[string]any{"id": spaceUUID}, r.Body)}
		})
		if s := mustOK(c.CreateSpace(ctx, SpaceInput{Name: ptr("Client A"), Kind: ptr("client")})); *s.Kind != "client" {
			t.Fatalf("space: %+v", s)
		}
		srv.on(t, "get_v1_spaces__id_", func(recorded) reply {
			return reply{Body: map[string]any{"id": spaceUUID, "name": "A", "scenarioIds": []any{scenarioUUID}}}
		})
		if s := mustOK(c.GetSpace(ctx, spaceUUID)); s.ScenarioIDs[0] != scenarioUUID {
			t.Fatalf("space: %+v", s)
		}
		srv.on(t, "patch_v1_spaces__id_", func(r recorded) reply {
			return reply{Body: merge(map[string]any{"id": spaceUUID}, r.Body)}
		})
		if s := mustOK(c.UpdateSpace(ctx, spaceUUID, SpaceInput{Name: ptr("Client B")})); s.Name != "Client B" {
			t.Fatalf("space: %+v", s)
		}
		srv.on(t, "get_v1_spaces", func(recorded) reply {
			return reply{Body: map[string]any{"items": []any{map[string]any{"id": spaceUUID, "name": "B", "sites": 1}}, "maxSpaces": 10}}
		})
		if l := mustOK(c.ListSpaces(ctx)); *l.MaxSpaces != 10 || *l.Items[0].Sites != 1 {
			t.Fatalf("spaces: %+v", l)
		}
		if err := c.ArchiveSpace(ctx, spaceUUID); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("status pages", func(t *testing.T) {
		page := map[string]any{"id": pageUUID, "kind": "space", "spaceId": spaceUUID, "slug": "acme/a", "public": false}
		srv.on(t, "post_v1_status_pages", func(r recorded) reply {
			return reply{Status: 201, Body: merge(page, r.Body)}
		})
		if p := mustOK(c.CreateStatusPage(ctx, StatusPageInput{SpaceID: ptr(spaceUUID)}, "idem-1")); p.Kind != "space" {
			t.Fatalf("page: %+v", p)
		}
		if srv.last().Header.Get("Idempotency-Key") != "idem-1" {
			t.Fatal("Idempotency-Key not kept")
		}
		mustOK(c.CreateStatusPage(ctx, StatusPageInput{Slug: ptr("acme"), Public: ptr(true)}, ""))
		srv.on(t, "get_v1_status_pages__id_", func(recorded) reply { return reply{Body: page} })
		mustOK(c.GetStatusPage(ctx, pageUUID))
		srv.on(t, "patch_v1_status_pages__id_", func(r recorded) reply { return reply{Body: merge(page, r.Body)} })
		if p := mustOK(c.UpdateStatusPage(ctx, pageUUID, StatusPageInput{SpaceID: ptr(spaceUUID), Public: ptr(true)})); !p.Public {
			t.Fatalf("page: %+v", p)
		}
		if !reflect.DeepEqual(srv.last().Body, map[string]any{"public": true}) {
			t.Fatalf("patch body: %v", srv.last().Body)
		}
		srv.on(t, "get_v1_status_pages", func(recorded) reply { return reply{Body: map[string]any{"items": []any{page}}} })
		if l := mustOK(c.ListStatusPages(ctx)); len(l) != 1 {
			t.Fatalf("pages: %+v", l)
		}
	})

	t.Run("settings, account, SLA", func(t *testing.T) {
		srv.on(t, "get_v1_settings", func(recorded) reply {
			return reply{Body: map[string]any{"settings": map[string]any{"timezone": "Europe/Paris"}}}
		})
		if s := mustOK(c.GetSettings(ctx)); s["timezone"] != "Europe/Paris" {
			t.Fatalf("settings: %v", s)
		}
		srv.on(t, "patch_v1_settings", func(r recorded) reply { return reply{Body: map[string]any{"settings": r.Body}} })
		s := mustOK(c.UpdateSettings(ctx, map[string]any{"alertEmails": []string{"ops@example.com"}, "sslWarnDays": []int{30, 7}}))
		if !reflect.DeepEqual(s["sslWarnDays"], []any{float64(30), float64(7)}) {
			t.Fatalf("settings: %v", s)
		}

		srv.on(t, "get_v1_account", func(recorded) reply {
			return reply{Body: map[string]any{
				"organization": map[string]any{"id": "o", "name": "Acme"},
				"space":        nil,
				"plan":         map[string]any{"id": "solo", "name": "Solo", "priceMonthlyEur": 9},
				"quotas":       map[string]any{"flow": map[string]any{"used": 1, "limit": 3, "remaining": 2}, "spaces": nil},
			}}
		})
		a := mustOK(c.GetAccount(ctx))
		if a.Plan.Name != "Solo" || *a.Quotas["flow"].Remaining != 2 || a.Quotas["spaces"] != nil || a.Space != nil {
			t.Fatalf("account: %+v", a)
		}

		srv.on(t, "get_v1_sla", func(recorded) reply {
			return reply{Body: map[string]any{"items": []any{map[string]any{"id": targetUUID, "objectivePct": 99.9, "status": map[string]any{"state": "ok"}}}}}
		})
		if sla := mustOK(c.GetSla(ctx)); sla[0].ObjectivePct != 99.9 || sla[0].Status["state"] != "ok" {
			t.Fatalf("sla: %+v", sla)
		}
	})

	t.Run("0.1 surface", func(t *testing.T) {
		srv.on(t, "post_v1_webhooks", func(recorded) reply {
			return reply{Status: 201, Body: map[string]any{"id": webhookUUID, "secret": "s"}}
		})
		mustOK(c.CreateWebhook(ctx, WebhookInput{URL: "https://hooks.example.com/p", Events: []string{"run.failed"}}, ""))
		srv.on(t, "get_v1_webhooks__id_", func(recorded) reply { return reply{Body: map[string]any{"id": webhookUUID}} })
		mustOK(c.GetWebhook(ctx, webhookUUID))
		srv.on(t, "get_v1_webhooks", func(recorded) reply { return reply{Body: map[string]any{"items": []any{}}} })
		mustOK(c.ListWebhooks(ctx))
		if err := c.DeleteWebhook(ctx, webhookUUID); err != nil {
			t.Fatal(err)
		}

		srv.on(t, "post_v1_maintenance_windows", func(recorded) reply { return reply{Status: 201, Body: map[string]any{"id": windowUUID}} })
		mustOK(c.CreateMaintenanceWindow(ctx, MaintenanceWindowInput{
			MonitorID: ptr(scenarioUUID), StartsAt: ptr("2099-01-01T00:00:00Z"), EndsAt: ptr("2099-01-01T01:00:00Z"),
		}, ""))
		srv.on(t, "get_v1_maintenance_windows__id_", func(recorded) reply { return reply{Body: map[string]any{"id": windowUUID}} })
		mustOK(c.GetMaintenanceWindow(ctx, windowUUID))
		srv.on(t, "get_v1_maintenance_windows", func(recorded) reply { return reply{Body: map[string]any{"items": []any{}}} })
		mustOK(c.ListMaintenanceWindows(ctx))
		if err := c.DeleteMaintenanceWindow(ctx, windowUUID); err != nil {
			t.Fatal(err)
		}

		srv.on(t, "put_v1_sla_targets", func(recorded) reply { return reply{Body: map[string]any{"id": targetUUID}} })
		mustOK(c.UpsertSlaTarget(ctx, SlaTargetInput{MonitorID: ptr(scenarioUUID), ObjectivePct: 99.9, WindowDays: 30}, ""))
		srv.on(t, "get_v1_sla_targets__id_", func(recorded) reply { return reply{Body: map[string]any{"id": targetUUID}} })
		mustOK(c.GetSlaTarget(ctx, targetUUID))
		srv.on(t, "get_v1_sla_targets", func(recorded) reply { return reply{Body: map[string]any{"items": []any{}}} })
		mustOK(c.ListSlaTargets(ctx))
		if err := c.DeleteSlaTarget(ctx, targetUUID); err != nil {
			t.Fatal(err)
		}

		srv.on(t, "get_v1_usage", func(recorded) reply { return reply{Body: map[string]any{"planId": "solo"}} })
		if err := c.Ping(ctx); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("errors keep their typed answer", func(t *testing.T) {
		srv.on(t, "get_v1_runs__id_", func(recorded) reply { return reply{Status: 404, Body: map[string]any{"error": "gone"}} })
		if _, err := c.GetRun(ctx, runUUID); !IsNotFound(err) {
			t.Fatalf("want 404, got %v", err)
		}
		srv.on(t, "get_v1_spaces", func(recorded) reply { return reply{Status: 404, Body: map[string]any{"error": "closed"}} })
		if _, err := c.ListSpaces(ctx); !IsNotFound(err) {
			t.Fatalf("want 404, got %v", err)
		}
		for _, call := range []func() error{
			func() error { _, err := c.RunScenario(ctx, "not-a-uuid"); return err },
			func() error { _, err := c.UpdateIncident(ctx, "not-a-uuid", IncidentUpdate{}); return err },
			func() error { _, err := c.CreateSpace(ctx, SpaceInput{}); return err },
			func() error { _, err := c.GetSpace(ctx, "not-a-uuid"); return err },
			func() error { _, err := c.CreateStatusPage(ctx, StatusPageInput{SpaceID: ptr("x")}, ""); return err },
			func() error { _, err := c.GetStatusPage(ctx, "not-a-uuid"); return err },
			func() error { _, err := c.UpdateStatusPage(ctx, "not-a-uuid", StatusPageInput{}); return err },
			func() error { _, err := c.MoveScenarioToSpace(ctx, "not-a-uuid", nil); return err },
		} {
			if err := call(); err == nil {
				t.Fatal("want an error from the contract server")
			}
		}
		srv.mu.Lock()
		srv.violations = nil
		srv.mu.Unlock()
	})

	srv.mu.Lock()
	defer srv.mu.Unlock()
	if len(srv.violations) > 0 {
		t.Fatalf("contract violations: %v", srv.violations)
	}
	called := map[string]bool{}
	for _, call := range srv.calls {
		called[call.OperationID] = true
	}
	for _, id := range srv.operationIDs() {
		if !called[id] {
			t.Errorf("operation %s never called", id)
		}
	}
}

func TestValidator(t *testing.T) {
	f := false
	s := &schema{
		Type: "object", Required: []string{"a"}, AdditionalProperties: &f,
		Properties: map[string]*schema{
			"a": {Type: "integer"},
			"b": {Type: "array", Items: &schema{Type: "string", Format: "email"}},
			"c": {Type: "string", Enum: []any{"x"}},
			"d": {Type: "boolean"},
			"e": {Type: "number"},
			"f": {Type: "string", Format: "date-time"},
			"g": {Type: "string", Format: "uri"},
		},
	}
	ok := map[string]any{"a": float64(1), "b": []any{"a@b.c"}, "c": "x", "d": true, "e": 1.5, "f": "2099-01-01T00:00:00Z", "g": "https://x"}
	if errs := validate(ok, s, "body"); len(errs) != 0 {
		t.Fatalf("valid body rejected: %v", errs)
	}
	bad := map[string]any{"b": []any{"nope"}, "c": "y", "d": 1.0, "e": "1", "f": "x", "g": "ftp://x", "z": 1.0}
	if errs := validate(bad, s, "body"); len(errs) != 8 {
		t.Fatalf("want 8 errors, got %v", errs)
	}
	if errs := validate(nil, &schema{Type: "string"}, "x"); len(errs) != 1 {
		t.Fatalf("null accepted: %v", errs)
	}
}
