package collector

import (
	"context"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
	colmetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	coltrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"

	"github.com/mini4141/go-observability-platform/internal/store"
)

// Sink is where the collector writes. *store.ClickHouse satisfies it.
type Sink interface {
	InsertSpans(ctx context.Context, spans []store.Span) error
	InsertMetrics(ctx context.Context, ms []store.Metric) error
}

// Services records that a service was seen. *store.Postgres satisfies it.
type Services interface {
	UpsertService(ctx context.Context, name, env string) error
}

// Server implements the OTLP trace and metrics gRPC services.
type Server struct {
	coltrace.UnimplementedTraceServiceServer
	Sink     Sink
	Services Services
	Log      *slog.Logger
	spans    prometheus.Counter
	metrics  prometheus.Counter
}

// New builds a Server and registers its counters.
func New(sink Sink, svcs Services, log *slog.Logger, reg prometheus.Registerer) *Server {
	s := &Server{Sink: sink, Services: svcs, Log: log,
		spans:   prometheus.NewCounter(prometheus.CounterOpts{Name: "collector_spans_received_total", Help: "Spans received over OTLP."}),
		metrics: prometheus.NewCounter(prometheus.CounterOpts{Name: "collector_metrics_received_total", Help: "Metric points received over OTLP."}),
	}
	reg.MustRegister(s.spans, s.metrics)
	return s
}

// Export receives spans, stores them and logs each trace id.
func (s *Server) Export(ctx context.Context, req *coltrace.ExportTraceServiceRequest) (*coltrace.ExportTraceServiceResponse, error) {
	spans, seen := SpansFromRequest(req)
	if err := s.Sink.InsertSpans(ctx, spans); err != nil {
		s.Log.Error("insert spans", "err", err)
		return nil, err
	}
	for k := range seen {
		if err := s.Services.UpsertService(ctx, k[0], k[1]); err != nil {
			s.Log.Error("upsert service", "err", err)
		}
	}
	s.spans.Add(float64(len(spans)))
	for _, sp := range spans {
		s.Log.Info("span received", "trace_id", sp.TraceID, "span_id", sp.SpanID, "span_service", sp.Service, "span_name", sp.Name)
	}
	return &coltrace.ExportTraceServiceResponse{}, nil
}

// MetricsServer adapts Server to the metrics gRPC service, because both
// services define a method called Export.
type MetricsServer struct {
	colmetrics.UnimplementedMetricsServiceServer
	S *Server
}

// Export receives metric points and stores them.
func (m *MetricsServer) Export(ctx context.Context, req *colmetrics.ExportMetricsServiceRequest) (*colmetrics.ExportMetricsServiceResponse, error) {
	pts := MetricsFromRequest(req)
	if err := m.S.Sink.InsertMetrics(ctx, pts); err != nil {
		m.S.Log.Error("insert metrics", "err", err)
		return nil, err
	}
	m.S.metrics.Add(float64(len(pts)))
	return &colmetrics.ExportMetricsServiceResponse{}, nil
}
