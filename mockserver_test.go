package pathly

// HTTP server simulated from the OpenAPI contract of the Pathly API.
//
// testdata/openapi.json holds the operations this SDK calls, taken from the
// contract the API publishes (/public/openapi.json). The server refuses any
// call the contract does not describe: unknown route or method, undeclared
// query parameter, malformed path id, body field that is missing, unknown, of
// the wrong type or outside its enum. A client that drifts from the API
// therefore fails here instead of in production.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type schema struct {
	Type                 string             `json:"type"`
	Format               string             `json:"format"`
	Enum                 []any              `json:"enum"`
	Nullable             bool               `json:"nullable"`
	Required             []string           `json:"required"`
	Properties           map[string]*schema `json:"properties"`
	AdditionalProperties *bool              `json:"additionalProperties"`
	Items                *schema            `json:"items"`
}

type parameter struct {
	Name     string  `json:"name"`
	In       string  `json:"in"`
	Required bool    `json:"required"`
	Schema   *schema `json:"schema"`
}

type operation struct {
	OperationID string      `json:"operationId"`
	Parameters  []parameter `json:"parameters"`
	RequestBody *struct {
		Content map[string]struct {
			Schema *schema `json:"schema"`
		} `json:"content"`
	} `json:"requestBody"`
	Responses map[string]any `json:"responses"`
}

type route struct {
	method string
	re     *regexp.Regexp
	op     operation
}

type recorded struct {
	OperationID string
	Method      string
	Path        string
	Query       url.Values
	Header      http.Header
	Body        any
}

// reply is what a handler answers; Status 0 means the first 2xx of the contract.
type reply struct {
	Status int
	Body   any
}

type mockServer struct {
	URL        string
	mu         sync.Mutex
	routes     []route
	calls      []recorded
	violations []string
	handlers   map[string]func(recorded) reply
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func loadRoutes(t *testing.T) []route {
	t.Helper()
	raw, err := os.ReadFile("testdata/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]operation `json:"paths"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	var out []route
	param := regexp.MustCompile(`\{[^}]+\}`)
	for template, item := range doc.Paths {
		re := regexp.MustCompile("^" + param.ReplaceAllString(template, "([^/]+)") + "$")
		for method, op := range item {
			out = append(out, route{method: strings.ToUpper(method), re: re, op: op})
		}
	}
	return out
}

func checkFormat(v, format, at string) []string {
	switch format {
	case "uuid":
		if !uuidRe.MatchString(v) {
			return []string{at + ": not a uuid"}
		}
	case "email":
		if !regexp.MustCompile(`^[^@\s]+@[^@\s]+$`).MatchString(v) {
			return []string{at + ": not an email"}
		}
	case "date-time":
		if _, err := time.Parse(time.RFC3339, v); err != nil {
			return []string{at + ": not a date-time"}
		}
	case "uri":
		if !strings.HasPrefix(v, "http://") && !strings.HasPrefix(v, "https://") {
			return []string{at + ": not a uri"}
		}
	}
	return nil
}

// validate returns the errors of value against s, nil when it conforms.
func validate(value any, s *schema, at string) []string {
	if s == nil {
		return nil
	}
	if value == nil {
		if s.Nullable {
			return nil
		}
		return []string{at + ": null not allowed"}
	}
	if len(s.Enum) > 0 {
		found := false
		for _, e := range s.Enum {
			if e == value {
				found = true
			}
		}
		if !found {
			return []string{fmt.Sprintf("%s: %v not in enum", at, value)}
		}
	}
	switch s.Type {
	case "string":
		v, ok := value.(string)
		if !ok {
			return []string{at + ": string expected"}
		}
		return checkFormat(v, s.Format, at)
	case "integer":
		v, ok := value.(float64)
		if !ok || v != float64(int64(v)) {
			return []string{at + ": integer expected"}
		}
	case "number":
		if _, ok := value.(float64); !ok {
			return []string{at + ": number expected"}
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return []string{at + ": boolean expected"}
		}
	case "array":
		v, ok := value.([]any)
		if !ok {
			return []string{at + ": array expected"}
		}
		var errs []string
		for i, item := range v {
			errs = append(errs, validate(item, s.Items, fmt.Sprintf("%s.%d", at, i))...)
		}
		return errs
	case "object":
		v, ok := value.(map[string]any)
		if !ok {
			return []string{at + ": object expected"}
		}
		var errs []string
		for _, k := range s.Required {
			if _, ok := v[k]; !ok {
				errs = append(errs, at+"."+k+": required")
			}
		}
		for k, item := range v {
			if prop, ok := s.Properties[k]; ok {
				errs = append(errs, validate(item, prop, at+"."+k)...)
			} else if s.AdditionalProperties != nil && !*s.AdditionalProperties {
				errs = append(errs, at+"."+k+": not in the contract")
			}
		}
		return errs
	}
	return nil
}

func successOf(op operation) int {
	codes := make([]string, 0, len(op.Responses))
	for c := range op.Responses {
		if strings.HasPrefix(c, "2") {
			codes = append(codes, c)
		}
	}
	sort.Strings(codes)
	if len(codes) == 0 {
		return http.StatusOK
	}
	n, _ := strconv.Atoi(codes[0])
	return n
}

func newMockServer(t *testing.T) *mockServer {
	t.Helper()
	m := &mockServer{routes: loadRoutes(t), handlers: map[string]func(recorded) reply{}}
	srv := httptest.NewServer(http.HandlerFunc(m.serve))
	t.Cleanup(srv.Close)
	m.URL = srv.URL
	return m
}

func (m *mockServer) operationIDs() []string {
	var ids []string
	for _, r := range m.routes {
		ids = append(ids, r.op.OperationID)
	}
	sort.Strings(ids)
	return ids
}

func (m *mockServer) on(t *testing.T, operationID string, h func(recorded) reply) {
	t.Helper()
	for _, r := range m.routes {
		if r.op.OperationID == operationID {
			m.mu.Lock()
			m.handlers[operationID] = h
			m.mu.Unlock()
			return
		}
	}
	t.Fatalf("%s is not in the contract", operationID)
}

func (m *mockServer) last() recorded {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls[len(m.calls)-1]
}

func (m *mockServer) send(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (m *mockServer) serve(w http.ResponseWriter, r *http.Request) {
	reject := func(msg string) {
		m.mu.Lock()
		m.violations = append(m.violations, r.Method+" "+r.URL.Path+": "+msg)
		m.mu.Unlock()
		m.send(w, http.StatusBadRequest, map[string]string{"error": msg})
	}
	var rt *route
	for i := range m.routes {
		if m.routes[i].method == r.Method && m.routes[i].re.MatchString(r.URL.Path) {
			rt = &m.routes[i]
			break
		}
	}
	if rt == nil {
		reject("operation not in the contract")
		return
	}
	if r.Header.Get("Authorization") != "Bearer test-token" {
		m.send(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	var errs []string
	values := rt.re.FindStringSubmatch(r.URL.Path)[1:]
	i := 0
	for _, p := range rt.op.Parameters {
		if p.In == "path" && i < len(values) {
			v, _ := url.PathUnescape(values[i])
			errs = append(errs, validate(v, p.Schema, "path."+p.Name)...)
			i++
		}
	}
	query := r.URL.Query()
	for k, vs := range query {
		var declared *parameter
		for j := range rt.op.Parameters {
			if rt.op.Parameters[j].In == "query" && rt.op.Parameters[j].Name == k {
				declared = &rt.op.Parameters[j]
			}
		}
		if declared == nil {
			errs = append(errs, "query."+k+": not in the contract")
			continue
		}
		var v any = vs[0]
		if declared.Schema != nil && declared.Schema.Type == "integer" {
			n, err := strconv.ParseFloat(vs[0], 64)
			if err == nil {
				v = n
			}
		}
		errs = append(errs, validate(v, declared.Schema, "query."+k)...)
	}
	if r.Header.Get("Idempotency-Key") != "" {
		declared := false
		for _, p := range rt.op.Parameters {
			if p.In == "header" && p.Name == "Idempotency-Key" {
				declared = true
			}
		}
		if !declared {
			errs = append(errs, "header Idempotency-Key: not in the contract")
		}
	}

	raw, _ := io.ReadAll(r.Body)
	var body any
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &body); err != nil {
			errs = append(errs, "body: not JSON")
		}
	}
	var bodySchema *schema
	if rt.op.RequestBody != nil {
		bodySchema = rt.op.RequestBody.Content["application/json"].Schema
	}
	switch {
	case bodySchema != nil && len(raw) == 0:
		errs = append(errs, "body: required")
	case bodySchema == nil && len(raw) > 0:
		errs = append(errs, "body: the operation takes none")
	case bodySchema != nil:
		errs = append(errs, validate(body, bodySchema, "body")...)
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		reject(strings.Join(errs, "; "))
		return
	}

	call := recorded{
		OperationID: rt.op.OperationID,
		Method:      r.Method,
		Path:        r.URL.Path,
		Query:       query,
		Header:      r.Header.Clone(),
		Body:        body,
	}
	m.mu.Lock()
	m.calls = append(m.calls, call)
	h := m.handlers[rt.op.OperationID]
	m.mu.Unlock()
	out := reply{Body: map[string]any{}}
	if h != nil {
		out = h(call)
	}
	if out.Status == 0 {
		out.Status = successOf(rt.op)
	}
	m.send(w, out.Status, out.Body)
}
