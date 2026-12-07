// Command sampleapp is the traffic source: it calls the API with trace context
// so one request makes one trace across sampleapp, api and the databases.
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"

	"github.com/mini4141/go-observability-platform/internal/telemetry"
)

func main() {
	log := telemetry.Logger("sampleapp")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	shutdown, err := telemetry.Init(ctx, "sampleapp")
	if err != nil {
		log.Error("telemetry", "err", err)
		os.Exit(1)
	}
	defer shutdown(context.Background())

	apiURL := telemetry.Getenv("API_URL", "http://localhost:8080")
	client := &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport), Timeout: 10 * time.Second}
	tracer := otel.Tracer("sampleapp")

	reg := prometheus.NewRegistry()
	reqs := prometheus.NewCounter(prometheus.CounterOpts{Name: "sampleapp_requests_total", Help: "Requests sent to the API."})
	reg.MustRegister(reqs)

	// call makes one traced request through the API and returns the trace id.
	call := func(ctx context.Context, path string) (string, error) {
		ctx, span := tracer.Start(ctx, "sampleapp.call "+path)
		defer span.End()
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, apiURL+path, nil)
		resp, err := client.Do(req)
		reqs.Inc()
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, resp.Body)
		return trace.SpanContextFromContext(ctx).TraceID().String(), nil
	}

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	// POST /trigger sends one request and returns its trace id.
	mux.HandleFunc("/trigger", func(w http.ResponseWriter, r *http.Request) {
		id, err := call(r.Context(), "/v1/services")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		log.Info("triggered", "trace_id", id)
		fmt.Fprint(w, id)
	})
	srv := &http.Server{Addr: telemetry.Getenv("HTTP_ADDR", ":8081"), Handler: otelhttp.NewHandler(mux, "sampleapp",
		otelhttp.WithFilter(func(r *http.Request) bool { return r.URL.Path == "/trigger" }))}
	go func() { _ = srv.ListenAndServe() }()

	// Steady background traffic so dashboards are never empty.
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			_ = srv.Shutdown(context.Background())
			return
		case <-tick.C:
			if _, err := call(ctx, "/v1/services"); err != nil {
				log.Warn("call failed", "err", err)
			}
		}
	}
}
