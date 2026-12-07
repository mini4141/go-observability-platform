package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/mini4141/go-observability-platform/internal/store"
)

type fake struct{}

func (fake) Services(context.Context) ([]store.Service, error) {
	return []store.Service{{ID: 1, Name: "api", Env: "local"}}, nil
}
func (fake) TraceSpans(_ context.Context, id string) ([]store.Span, error) {
	if id == "abc" {
		return []store.Span{{TraceID: "abc", Name: "root"}}, nil
	}
	return nil, nil
}
func (fake) RecentMetrics(context.Context, string, int) ([]store.Metric, error) { return nil, nil }
func (fake) Start(_ context.Context, n string) (string, string, error)       { return n + "-1", "run-1", nil }

func get(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	h := &Handler{Services: fake{}, Traces: fake{}, Starter: fake{}}
	rec := httptest.NewRecorder()
	h.Router(prometheus.NewRegistry()).ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestServices(t *testing.T) {
	rec := get(t, "GET", "/v1/services")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"name":"api"`) {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestTraceFoundAndMissing(t *testing.T) {
	if rec := get(t, "GET", "/v1/traces/abc"); rec.Code != 200 {
		t.Fatalf("found: %d", rec.Code)
	}
	if rec := get(t, "GET", "/v1/traces/nope"); rec.Code != http.StatusNotFound {
		t.Fatalf("missing: %d", rec.Code)
	}
}

func TestStartWorkflow(t *testing.T) {
	if rec := get(t, "POST", "/v1/workflows/BackupPostgres/start"); rec.Code != http.StatusAccepted {
		t.Fatalf("start: %d %s", rec.Code, rec.Body.String())
	}
}
