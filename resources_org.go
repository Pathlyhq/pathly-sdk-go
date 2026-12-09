package pathly

import (
	"context"
	"net/http"
	"net/url"
)

// ---------------------------------------------------------------------------
// Runs
// ---------------------------------------------------------------------------

// RunScenario queues a run now. Poll ListRuns or GetRun for the verdict.
func (c *Client) RunScenario(ctx context.Context, scenarioID string) (*RunTrigger, error) {
	out := &RunTrigger{}
	err := c.do(ctx, request{
		method: http.MethodPost,
		path:   "/v1/scenarios/" + url.PathEscape(scenarioID) + "/run",
		out:    out,
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ListRuns walks every page of runs, most recent first. An empty scenarioID
// lists the runs of the whole organization (a Space key must give one).
func (c *Client) ListRuns(ctx context.Context, scenarioID string) ([]Run, error) {
	if scenarioID == "" {
		return listPaged[Run](ctx, c, "/v1/runs")
	}
	return listPaged[Run](ctx, c, "/v1/runs", url.Values{"scenarioId": []string{scenarioID}})
}

// GetRun reads one run, its verdict and, on failure, a signed screenshot link.
func (c *Client) GetRun(ctx context.Context, id string) (*Run, error) {
	out := &Run{}
	err := c.do(ctx, request{method: http.MethodGet, path: "/v1/runs/" + url.PathEscape(id), out: out})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Incidents and members
// ---------------------------------------------------------------------------

// ListIncidents walks every page of incidents, most recent first.
func (c *Client) ListIncidents(ctx context.Context) ([]Incident, error) {
	return listPaged[Incident](ctx, c, "/v1/incidents")
}

// UpdateIncident resolves or reopens an incident, or writes and publishes its
// postmortem.
func (c *Client) UpdateIncident(ctx context.Context, id string, in IncidentUpdate) (*Incident, error) {
	var out struct {
		Item Incident `json:"item"`
	}
	err := c.do(ctx, request{
		method: http.MethodPatch,
		path:   "/v1/incidents/" + url.PathEscape(id),
		body:   in,
		out:    &out,
	})
	if err != nil {
		return nil, err
	}
	return &out.Item, nil
}

// ListMembers lists the organization members (read only).
func (c *Client) ListMembers(ctx context.Context) ([]Member, error) {
	return listAll[Member](ctx, c, "/v1/members")
}

// ---------------------------------------------------------------------------
// Spaces
// ---------------------------------------------------------------------------

// ListSpaces lists the active Spaces and the plan limit.
func (c *Client) ListSpaces(ctx context.Context) (*SpaceList, error) {
	out := &SpaceList{}
	if err := c.do(ctx, request{method: http.MethodGet, path: "/v1/spaces", out: out}); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateSpace creates a Space. Name is required.
func (c *Client) CreateSpace(ctx context.Context, in SpaceInput) (*Space, error) {
	return c.space(ctx, http.MethodPost, "/v1/spaces", in)
}

// GetSpace reads one Space with the ids of its scenarios.
func (c *Client) GetSpace(ctx context.Context, id string) (*Space, error) {
	return c.space(ctx, http.MethodGet, "/v1/spaces/"+url.PathEscape(id), nil)
}

// UpdateSpace renames a Space or changes its kind.
func (c *Client) UpdateSpace(ctx context.Context, id string, in SpaceInput) (*Space, error) {
	return c.space(ctx, http.MethodPatch, "/v1/spaces/"+url.PathEscape(id), in)
}

// ArchiveSpace archives a Space. Its scenarios stay in the organization.
func (c *Client) ArchiveSpace(ctx context.Context, id string) error {
	return c.do(ctx, request{method: http.MethodDelete, path: "/v1/spaces/" + url.PathEscape(id)})
}

func (c *Client) space(ctx context.Context, method, path string, body any) (*Space, error) {
	out := &Space{}
	if err := c.do(ctx, request{method: method, path: path, body: body, out: out}); err != nil {
		return nil, err
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Status pages
// ---------------------------------------------------------------------------

// ListStatusPages lists the organization page and the Space pages.
func (c *Client) ListStatusPages(ctx context.Context) ([]StatusPage, error) {
	return listAll[StatusPage](ctx, c, "/v1/status-pages")
}

// CreateStatusPage creates the organization page, or a Space page with
// SpaceID. An Idempotency-Key is always sent.
func (c *Client) CreateStatusPage(ctx context.Context, in StatusPageInput, idempotencyKey string) (*StatusPage, error) {
	if idempotencyKey == "" {
		idempotencyKey = newIdempotencyKey()
	}
	out := &StatusPage{}
	err := c.do(ctx, request{
		method:         http.MethodPost,
		path:           "/v1/status-pages",
		body:           in,
		idempotencyKey: idempotencyKey,
		out:            out,
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetStatusPage reads one status page.
func (c *Client) GetStatusPage(ctx context.Context, id string) (*StatusPage, error) {
	out := &StatusPage{}
	err := c.do(ctx, request{method: http.MethodGet, path: "/v1/status-pages/" + url.PathEscape(id), out: out})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateStatusPage publishes, unpublishes or renames a status page. Only
// Public and Slug are read from in.
func (c *Client) UpdateStatusPage(ctx context.Context, id string, in StatusPageInput) (*StatusPage, error) {
	out := &StatusPage{}
	err := c.do(ctx, request{
		method: http.MethodPatch,
		path:   "/v1/status-pages/" + url.PathEscape(id),
		body:   StatusPageInput{Slug: in.Slug, Public: in.Public},
		out:    out,
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Settings, account, SLA
// ---------------------------------------------------------------------------

// GetSettings reads the organization settings.
func (c *Client) GetSettings(ctx context.Context) (Settings, error) {
	return c.settings(ctx, http.MethodGet, nil)
}

// UpdateSettings changes the given settings only, keyed by their API names
// (alertEmails, timezone, sslWarnDays...).
func (c *Client) UpdateSettings(ctx context.Context, changes map[string]any) (Settings, error) {
	return c.settings(ctx, http.MethodPatch, changes)
}

func (c *Client) settings(ctx context.Context, method string, body any) (Settings, error) {
	var out struct {
		Settings Settings `json:"settings"`
	}
	if err := c.do(ctx, request{method: method, path: "/v1/settings", body: body, out: &out}); err != nil {
		return nil, err
	}
	return out.Settings, nil
}

// GetAccount reads the organization (or the Space of a Space key), the plan
// and the quotas.
func (c *Client) GetAccount(ctx context.Context) (*Account, error) {
	out := &Account{}
	if err := c.do(ctx, request{method: http.MethodGet, path: "/v1/account", out: out}); err != nil {
		return nil, err
	}
	return out, nil
}

// GetSla lists every SLA objective with its measured uptime and error budget.
func (c *Client) GetSla(ctx context.Context) ([]SlaStatus, error) {
	return listAll[SlaStatus](ctx, c, "/v1/sla")
}
