package collector

import (
	"testing"

	coltrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
)

func TestSpansFromRequest(t *testing.T) {
	req := &coltrace.ExportTraceServiceRequest{ResourceSpans: []*tracepb.ResourceSpans{{
		Resource: &resourcepb.Resource{Attributes: []*commonpb.KeyValue{{
			Key: "service.name", Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: "api"}},
		}}},
		ScopeSpans: []*tracepb.ScopeSpans{{Spans: []*tracepb.Span{{
			TraceId: []byte{1, 2}, SpanId: []byte{3}, Name: "GET /x",
			StartTimeUnixNano: 1_000_000_000, EndTimeUnixNano: 1_005_000_000,
		}}}},
	}}}
	spans, seen := SpansFromRequest(req)
	if len(spans) != 1 || spans[0].TraceID != "0102" || spans[0].Service != "api" || spans[0].DurationMs != 5 {
		t.Fatalf("unexpected spans: %+v", spans)
	}
	if !seen[[2]string{"api", "local"}] {
		t.Fatalf("service not seen: %v", seen)
	}
}
