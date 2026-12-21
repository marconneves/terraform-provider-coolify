package tests

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// MockCoolify is an in-memory fake of the Coolify API for resource unit
// tests: register handlers per route and point the provider at URL.
//
//	m := tests.NewMockCoolify(t)
//	m.Handle("GET", "/api/v1/projects/{uuid}", func(r *tests.MockRequest) (int, any) { ... })
//	resource.UnitTest(t, resource.TestCase{
//		ProtoV6ProviderFactories: tests.ProviderFactories,
//		Steps: []resource.TestStep{{Config: m.ProviderConfig() + `resource "coolify_x" "t" {...}`}},
//	})
type MockCoolify struct {
	t      *testing.T
	server *httptest.Server
	mu     sync.Mutex
	routes []mockRoute
	// Calls records "METHOD /path" of every request, in order.
	Calls []string
	// Store is free-form state shared by the handlers of a test.
	Store map[string]map[string]any
}

// MockRequest is what a handler receives.
type MockRequest struct {
	Method string
	Path   string
	Vars   map[string]string
	Query  map[string][]string
	// Body is the decoded JSON body (nil when there is none).
	Body map[string]any
	Raw  []byte
	Mock *MockCoolify
}

// MockHandler returns the status and a value encoded as JSON (a string is
// sent as is).
type MockHandler func(r *MockRequest) (int, any)

type mockRoute struct {
	method  string
	re      *regexp.Regexp
	names   []string
	handler MockHandler
}

var varRe = regexp.MustCompile(`\{([a-zA-Z0-9_]+)\}`)

// NewMockCoolify starts the fake server; it is closed with the test.
func NewMockCoolify(t *testing.T) *MockCoolify {
	m := &MockCoolify{t: t, Store: map[string]map[string]any{}}
	m.server = httptest.NewServer(http.HandlerFunc(m.serve))
	t.Cleanup(m.server.Close)
	return m
}

// URL is the base address of the fake instance.
func (m *MockCoolify) URL() string { return m.server.URL }

// ProviderConfig returns a provider block pointing at the fake instance.
func (m *MockCoolify) ProviderConfig() string {
	return fmt.Sprintf("provider \"coolify\" {\n  address = %q\n  token   = \"test-token\"\n}\n", m.server.URL)
}

// Handle registers a handler. Path segments in braces are captured in Vars.
func (m *MockCoolify) Handle(method, pattern string, h MockHandler) {
	var names []string
	parts := strings.Split(pattern, "/")
	for i, part := range parts {
		if v := varRe.FindStringSubmatch(part); v != nil && v[0] == part {
			names = append(names, v[1])
			parts[i] = "([^/]+)"
		} else {
			parts[i] = regexp.QuoteMeta(part)
		}
	}
	expr := "^" + strings.Join(parts, "/") + "$"
	m.mu.Lock()
	defer m.mu.Unlock()
	m.routes = append(m.routes, mockRoute{method: method, re: regexp.MustCompile(expr), names: names, handler: h})
}

// Collection returns (creating it) a named map in Store.
func (m *MockCoolify) Collection(name string) map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Store[name] == nil {
		m.Store[name] = map[string]any{}
	}
	return m.Store[name]
}

// Called reports whether "METHOD /path" was requested.
func (m *MockCoolify) Called(call string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.Calls {
		if c == call {
			return true
		}
	}
	return false
}

func (m *MockCoolify) serve(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	m.mu.Lock()
	m.Calls = append(m.Calls, r.Method+" "+r.URL.Path)
	routes := append([]mockRoute(nil), m.routes...)
	m.mu.Unlock()

	if r.Header.Get("Authorization") != "Bearer test-token" {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"message":"Unauthenticated."}`)
		return
	}
	for _, rt := range routes {
		if rt.method != r.Method {
			continue
		}
		match := rt.re.FindStringSubmatch(r.URL.Path)
		if match == nil {
			continue
		}
		req := &MockRequest{Method: r.Method, Path: r.URL.Path, Vars: map[string]string{}, Query: r.URL.Query(), Raw: raw, Mock: m}
		for i, n := range rt.names {
			req.Vars[n] = match[i+1]
		}
		if len(raw) > 0 && strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			if err := json.Unmarshal(raw, &req.Body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"message":"Invalid request.","error":"Invalid JSON format."}`)
				return
			}
			if len(req.Body) == 0 {
				// Coolify refuses an empty JSON object.
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"message":"Invalid request.","error":"Empty JSON."}`)
				return
			}
		}
		status, out := rt.handler(req)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		switch v := out.(type) {
		case nil:
		case string:
			_, _ = io.WriteString(w, v)
		default:
			_ = json.NewEncoder(w).Encode(v)
		}
		return
	}
	w.WriteHeader(http.StatusNotFound)
	_, _ = fmt.Fprintf(w, `{"message":"mock: no route for %s %s"}`, r.Method, r.URL.Path)
}

// Merge copies the keys of src into dst and returns dst.
func Merge(dst map[string]any, src map[string]any) map[string]any {
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// As converts v to T, returning the zero value when it is not a T (checked
// type assertion for mock handlers).
func As[T any](v any) T {
	t, _ := v.(T)
	return t
}
