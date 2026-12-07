// Package collector turns OTLP requests into store rows and serves OTLP over gRPC.
package collector

import (
	"encoding/hex"
	"time"

	colmetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	coltrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"

	"github.com/mini4141/go-observability-platform/internal/store"
)

func attr(attrs []*commonpb.KeyValue, key string) string {
	for _, a := range attrs {
		if a.Key == key {
			return a.GetValue().GetStringValue()
		}
	}
	return ""
}

// SpansFromRequest flattens an OTLP trace request into rows and returns the
// service name and environment pairs it saw.
func SpansFromRequest(req *coltrace.ExportTraceServiceRequest) ([]store.Span, map[[2]string]bool) {
	var out []store.Span
	seen := map[[2]string]bool{}
	for _, rs := range req.GetResourceSpans() {
		svc := attr(rs.GetResource().GetAttributes(), "service.name")
		if svc == "" {
			svc = "unknown"
		}
		env := attr(rs.GetResource().GetAttributes(), "deployment.environment")
		if env == "" {
			env = "local"
		}
		seen[[2]string{svc, env}] = true
		for _, ss := range rs.GetScopeSpans() {
			for _, sp := range ss.GetSpans() {
				start := int64(sp.GetStartTimeUnixNano())
				end := int64(sp.GetEndTimeUnixNano())
				out = append(out, store.Span{
					TraceID:      hex.EncodeToString(sp.GetTraceId()),
					SpanID:       hex.EncodeToString(sp.GetSpanId()),
					ParentSpanID: hex.EncodeToString(sp.GetParentSpanId()),
					Service:      svc,
					Name:         sp.GetName(),
					DurationMs:   float64(end-start) / 1e6,
					TS:           time.Unix(0, start).UTC(),
				})
			}
		}
	}
	return out, seen
}

// MetricsFromRequest flattens gauge and sum data points into rows.
func MetricsFromRequest(req *colmetrics.ExportMetricsServiceRequest) []store.Metric {
	var out []store.Metric
	for _, rm := range req.GetResourceMetrics() {
		svc := attr(rm.GetResource().GetAttributes(), "service.name")
		if svc == "" {
			svc = "unknown"
		}
		for _, sm := range rm.GetScopeMetrics() {
			for _, m := range sm.GetMetrics() {
				var pts []*metricspb.NumberDataPoint
				if g := m.GetGauge(); g != nil {
					pts = g.GetDataPoints()
				} else if s := m.GetSum(); s != nil {
					pts = s.GetDataPoints()
				}
				for _, p := range pts {
					v := p.GetAsDouble()
					if _, ok := p.GetValue().(*metricspb.NumberDataPoint_AsInt); ok {
						v = float64(p.GetAsInt())
					}
					out = append(out, store.Metric{
						Service: svc, Name: m.GetName(), Value: v,
						TS: time.Unix(0, int64(p.GetTimeUnixNano())).UTC(),
					})
				}
			}
		}
	}
	return out
}
