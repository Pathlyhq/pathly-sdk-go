package pathly

import "encoding/json"

// Scenario mirrors the public projection of an HTTP monitoring scenario.
type Scenario struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	Type                string   `json:"type"`
	URL                 *string  `json:"url"`
	Enabled             *bool    `json:"enabled"`
	IntervalSec         *int64   `json:"intervalSec"`
	Method              *string  `json:"method"`
	ExpectedStatus      *int64   `json:"expectedStatus"`
	MaxLatencyMs        *int64   `json:"maxLatencyMs"`
	ExpectText          *string  `json:"expectText"`
	Runbook             *string  `json:"runbook"`
	Cron                *string  `json:"cron"`
	LastStatus          *string  `json:"lastStatus"`
	Regions             []string `json:"regions"`
	Tags                []string `json:"tags"`
	Folder              *string  `json:"folder"`
	Severity            *string  `json:"severity"`
	MutedUntil          *string  `json:"mutedUntil"`
	ScenarioFingerprint *string  `json:"scenarioFingerprint"`
	CreatedAt           *string  `json:"createdAt"`
	// SpaceID is the Space the scenario is filed in, nil when none.
	SpaceID *string `json:"spaceId"`
}

// ScenarioInput serves both create and update. Absent pointer fields are not
// sent so the API keeps the existing value.
type ScenarioInput struct {
	Name           *string          `json:"name,omitempty"`
	Type           *string          `json:"type,omitempty"`
	URL            *string          `json:"url,omitempty"`
	IntervalSec    *int64           `json:"intervalSec,omitempty"`
	Method         *string          `json:"method,omitempty"`
	ExpectedStatus *int64           `json:"expectedStatus,omitempty"`
	MaxLatencyMs   *int64           `json:"maxLatencyMs,omitempty"`
	ExpectText     *string          `json:"expectText,omitempty"`
	Regions        []string         `json:"regions,omitempty"`
	Tags           []string         `json:"tags,omitempty"`
	Folder         *string          `json:"folder,omitempty"`
	Severity       *string          `json:"severity,omitempty"`
	Runbook        *string          `json:"runbook,omitempty"`
	Cron           *string          `json:"cron,omitempty"`
	Enabled        *bool            `json:"enabled,omitempty"`
	HttpChain      []map[string]any `json:"httpChain,omitempty"`
	// SpaceID files the scenario in a Space. To take a scenario out of its
	// Space, call MoveScenarioToSpace with a nil Space.
	SpaceID *string `json:"spaceId,omitempty"`
}

// MaintenanceWindow is a planned silence window for a scenario.
type MaintenanceWindow struct {
	ID          string  `json:"id"`
	MonitorID   *string `json:"monitorId"`
	StartsAt    *string `json:"startsAt"`
	EndsAt      *string `json:"endsAt"`
	Reason      *string `json:"reason"`
	Weekday     *int64  `json:"weekday"`
	StartMinute *int64  `json:"startMinute"`
	DurationMin *int64  `json:"durationMin"`
}

// MaintenanceWindowInput is the write payload for a maintenance window.
type MaintenanceWindowInput struct {
	MonitorID   *string `json:"monitorId,omitempty"`
	StartsAt    *string `json:"startsAt,omitempty"`
	EndsAt      *string `json:"endsAt,omitempty"`
	Reason      *string `json:"reason,omitempty"`
	Weekday     *int64  `json:"weekday,omitempty"`
	StartMinute *int64  `json:"startMinute,omitempty"`
	DurationMin *int64  `json:"durationMin,omitempty"`
}

// Webhook is an outbound signed webhook. The destination URL is never returned
// on read — only urlFingerprint. Secret is filled only on create.
type Webhook struct {
	ID             string   `json:"id"`
	Events         []string `json:"events"`
	Enabled        *bool    `json:"enabled"`
	HasSecret      *bool    `json:"hasSecret"`
	URLFingerprint *string  `json:"urlFingerprint"`
	CreatedAt      *string  `json:"createdAt"`
	Secret         *string  `json:"secret"`
}

// WebhookInput creates an outbound webhook.
type WebhookInput struct {
	URL    string   `json:"url"`
	Events []string `json:"events,omitempty"`
}

// SlaTarget is an availability objective bound to a scenario.
type SlaTarget struct {
	ID                 string   `json:"id"`
	MonitorID          *string  `json:"monitorId"`
	Name               *string  `json:"name"`
	ObjectivePct       *float64 `json:"objectivePct"`
	WindowDays         *int64   `json:"windowDays"`
	ExcludeMaintenance *bool    `json:"excludeMaintenance"`
	WarnAtBudgetRatio  *float64 `json:"warnAtBudgetRatio"`
	Enabled            *bool    `json:"enabled"`
}

// SlaTargetInput creates or replaces an SLA target (PUT upsert).
type SlaTargetInput struct {
	MonitorID          *string  `json:"monitorId,omitempty"`
	Name               *string  `json:"name,omitempty"`
	ObjectivePct       float64  `json:"objectivePct"`
	WindowDays         int64    `json:"windowDays"`
	ExcludeMaintenance *bool    `json:"excludeMaintenance,omitempty"`
	WarnAtBudgetRatio  *float64 `json:"warnAtBudgetRatio,omitempty"`
	Enabled            *bool    `json:"enabled,omitempty"`
}

// RunTrigger is the answer of RunScenario.
type RunTrigger struct {
	OK     bool    `json:"ok"`
	Queued bool    `json:"queued"`
	JobID  *string `json:"jobId"`
}

// Run is one execution. Field names follow the API (snake_case); Raw keeps
// the whole row, columns not listed here included.
type Run struct {
	ID                  string         `json:"id"`
	MonitorID           string         `json:"monitor_id"`
	Status              string         `json:"status"`
	LatencyMs           *int64         `json:"latency_ms"`
	Message             *string        `json:"message"`
	ProbeRegion         *string        `json:"probe_region"`
	TriageVerdict       *string        `json:"triage_verdict"`
	TriageReason        *string        `json:"triage_reason"`
	InMaintenance       *bool          `json:"in_maintenance"`
	CreatedAt           *string        `json:"created_at"`
	MonitorName         *string        `json:"monitor_name"`
	ScreenshotURL       *string        `json:"screenshotUrl"`
	ScreenshotExpiresAt *string        `json:"screenshotExpiresAt"`
	Raw                 map[string]any `json:"-"`
}

// UnmarshalJSON fills the typed fields and keeps the row in Raw.
func (r *Run) UnmarshalJSON(data []byte) error {
	type plain Run
	if err := json.Unmarshal(data, (*plain)(r)); err != nil {
		return err
	}
	return json.Unmarshal(data, &r.Raw)
}

// Incident is one incident, in the snake_case of the API. Raw keeps the row.
type Incident struct {
	ID            string         `json:"id"`
	MonitorID     string         `json:"monitor_id"`
	Status        string         `json:"status"`
	Title         *string        `json:"title"`
	OpenedAt      *string        `json:"opened_at"`
	ResolvedAt    *string        `json:"resolved_at"`
	Postmortem    *string        `json:"postmortem"`
	MonitorName   *string        `json:"monitor_name"`
	AssigneeEmail *string        `json:"assignee_email"`
	AssigneeName  *string        `json:"assignee_name"`
	Raw           map[string]any `json:"-"`
}

// UnmarshalJSON fills the typed fields and keeps the row in Raw.
func (i *Incident) UnmarshalJSON(data []byte) error {
	type plain Incident
	if err := json.Unmarshal(data, (*plain)(i)); err != nil {
		return err
	}
	return json.Unmarshal(data, &i.Raw)
}

// IncidentUpdate resolves or reopens an incident, or writes its postmortem.
// Send at least one field.
type IncidentUpdate struct {
	Status           *string `json:"status,omitempty"`
	Postmortem       *string `json:"postmortem,omitempty"`
	PublicPostmortem *bool   `json:"publicPostmortem,omitempty"`
}

// Member is an organization member (read only).
type Member struct {
	ID    string  `json:"id"`
	Email string  `json:"email"`
	Name  *string `json:"name"`
	Role  string  `json:"role"`
}

// SlaStatus is an SLA objective with its measured uptime and error budget.
type SlaStatus struct {
	ID                 string         `json:"id"`
	MonitorID          *string        `json:"monitorId"`
	MonitorName        *string        `json:"monitorName"`
	SpaceID            *string        `json:"spaceId"`
	SpaceName          *string        `json:"spaceName"`
	Name               string         `json:"name"`
	ObjectivePct       float64        `json:"objectivePct"`
	WindowDays         int64          `json:"windowDays"`
	ExcludeMaintenance bool           `json:"excludeMaintenance"`
	WarnAtBudgetRatio  float64        `json:"warnAtBudgetRatio"`
	Enabled            bool           `json:"enabled"`
	Status             map[string]any `json:"status"`
}

// Space groups the scenarios of one client, site or application.
type Space struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Slug         *string  `json:"slug"`
	Kind         *string  `json:"kind"`
	BrandName    *string  `json:"brandName"`
	BrandColor   *string  `json:"brandColor"`
	BrandLogoURL *string  `json:"brandLogoUrl"`
	BrandFooter  *string  `json:"brandFooter"`
	StatusPublic *bool    `json:"statusPublic"`
	CreatedAt    *string  `json:"createdAt"`
	UpdatedAt    *string  `json:"updatedAt"`
	Sites        *int64   `json:"sites"`       // on ListSpaces only
	ScenarioIDs  []string `json:"scenarioIds"` // on GetSpace only
}

// SpaceInput creates or renames a Space. Kind is client, site or application.
type SpaceInput struct {
	Name *string `json:"name,omitempty"`
	Kind *string `json:"kind,omitempty"`
}

// SpaceList is the answer of ListSpaces: the Spaces and the plan limit.
type SpaceList struct {
	Items     []Space `json:"items"`
	MaxSpaces *int64  `json:"maxSpaces"`
}

// StatusPage is the public status page of the organization or of a Space.
type StatusPage struct {
	ID       string  `json:"id"`
	Kind     string  `json:"kind"`
	SpaceID  *string `json:"spaceId"`
	Name     *string `json:"name"`
	Slug     string  `json:"slug"`
	Public   bool    `json:"public"`
	URL      *string `json:"url"`
	BadgeURL *string `json:"badgeUrl"`
}

// StatusPageInput creates a page (organization page without SpaceID) or
// updates one (Public, Slug).
type StatusPageInput struct {
	SpaceID *string `json:"spaceId,omitempty"`
	Slug    *string `json:"slug,omitempty"`
	Public  *bool   `json:"public,omitempty"`
}

// Settings holds the organization settings as the API returns them
// (alertEmails, timezone, sslWarnDays, hasSlackWebhook...).
type Settings map[string]any

// Quota is a used and allowed count; Limit and Remaining are nil when unlimited.
type Quota struct {
	Used      int64   `json:"used"`
	Limit     *int64  `json:"limit"`
	Remaining *int64  `json:"remaining"`
	Period    *string `json:"period,omitempty"`
}

// Account is the organization, its plan and quotas.
type Account struct {
	Organization struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"organization"`
	// Space is the Space of a Space key, nil otherwise.
	Space *struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"space"`
	Plan struct {
		ID              string   `json:"id"`
		Name            string   `json:"name"`
		PriceMonthlyEur *float64 `json:"priceMonthlyEur"`
	} `json:"plan"`
	Quotas     map[string]*Quota `json:"quotas"`
	BillingURL *string           `json:"billingUrl"`
}
