// Package api serves the HTTP query API.
package api

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"

	"github.com/mini4141/go-observability-platform/internal/store"
)

//go:embed openapi.yaml
var openapiSpec []byte

// Services lists monitored services.
type Services interface {
	Services(ctx context.Context) ([]store.Service, error)
}

// Traces reads spans and metrics.
type Traces interface {
	TraceSpans(ctx context.Context, traceID string) ([]store.Span, error)
	RecentMetrics(ctx context.Context, service string, limit int) ([]store.Metric, error)
}

// Starter starts a maintenance workflow and returns its workflow and run ids.
type Starter interface {
	Start(ctx context.Context, name string) (workflowID, runID string, err error)
}

// Handler holds the API dependencies.
type Handler struct {
	Services Services
	Traces   Traces
	Starter  Starter
}

var tracer = otel.Tracer("api")

// Router builds the chi router. Every request is traced and counted.
func (h *Handler) Router(reg *prometheus.Registry) http.Handler {
	dur := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "api_request_duration_seconds", Help: "API request latency.", Buckets: prometheus.DefBuckets,
	}, []string{"route", "code"})
	reg.MustRegister(dur)

	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			start := time.Now()
			rw := &statusWriter{ResponseWriter: w, code: 200}
			next.ServeHTTP(rw, req)
			route := chi.RouteContext(req.Context()).RoutePattern()
			dur.WithLabelValues(route, strconv.Itoa(rw.code)).Observe(time.Since(start).Seconds())
		})
	})
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	r.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	r.Get("/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		w.Write(openapiSpec)
	})
	r.Get("/v1/services", h.services)
	r.Get("/v1/traces/{id}", h.trace)
	r.Get("/v1/metrics", h.metrics)
	r.Post("/v1/workflows/{name}/start", h.start)
	// otelhttp wraps the router so each request becomes a span in the caller's trace.
	return otelhttp.NewHandler(r, "api", otelhttp.WithFilter(func(req *http.Request) bool {
		return req.URL.Path != "/healthz" && req.URL.Path != "/metrics"
	}))
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(c int) { w.code = c; w.ResponseWriter.WriteHeader(c) }

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *Handler) services(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "postgres.query services")
	defer span.End()
	list, err := h.Services.Services(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *Handler) trace(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "clickhouse.query spans")
	defer span.End()
	spans, err := h.Traces.TraceSpans(ctx, chi.URLParam(r, "id"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if len(spans) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "trace not found"})
		return
	}
	writeJSON(w, http.StatusOK, spans)
}

func (h *Handler) metrics(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "clickhouse.query metrics")
	defer span.End()
	ms, err := h.Traces.RecentMetrics(ctx, r.URL.Query().Get("service"), 100)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, ms)
}

func (h *Handler) start(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if name != "BackupPostgres" && name != "RebuildIndex" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown workflow"})
		return
	}
	wf, run, err := h.Starter.Start(r.Context(), name)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"workflow_id": wf, "run_id": run})
}
