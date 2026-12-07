"""Generates grafana/dashboards/obs.json. Run: python scripts/gen-dashboard.py"""
import json

CH = {"type": "grafana-clickhouse-datasource", "uid": "ch"}
PROM = {"type": "prometheus", "uid": "prom"}


def ch(sql, fmt):
    return {"refId": "A", "datasource": CH, "editorType": "sql", "format": fmt, "rawSql": sql,
            "queryType": "table" if fmt == 1 else "traces"}


def prom(expr, legend=""):
    return {"refId": "A", "datasource": PROM, "expr": expr, "legendFormat": legend}


latest = "(SELECT trace_id FROM spans WHERE service = 'api' ORDER BY ts DESC LIMIT 1)"
panels = [
    {"id": 1, "type": "stat", "title": "Monitored databases up", "gridPos": {"x": 0, "y": 0, "w": 6, "h": 5},
     "datasource": PROM, "targets": [prom("target_up", "{{target}}")]},
    {"id": 2, "type": "timeseries", "title": "Spans received per second", "gridPos": {"x": 6, "y": 0, "w": 9, "h": 5},
     "datasource": PROM, "targets": [prom("rate(collector_spans_received_total[1m])", "spans/s")]},
    {"id": 3, "type": "timeseries", "title": "API p95 latency (s)", "gridPos": {"x": 15, "y": 0, "w": 9, "h": 5},
     "datasource": PROM,
     "targets": [prom("histogram_quantile(0.95, sum by (le) (rate(api_request_duration_seconds_bucket[1m])))", "p95")]},
    {"id": 4, "type": "table", "title": "Recent spans (ClickHouse)", "gridPos": {"x": 0, "y": 5, "w": 24, "h": 7},
     "datasource": CH,
     "targets": [ch("SELECT ts, service, name, round(duration_ms,2) AS duration_ms, trace_id FROM spans ORDER BY ts DESC LIMIT 15", 1)]},
    {"id": 5, "type": "traces", "title": "Latest trace through sampleapp, api and Postgres",
     "gridPos": {"x": 0, "y": 12, "w": 24, "h": 10}, "datasource": CH,
     "targets": [ch("SELECT trace_id AS traceID, span_id AS spanID, parent_span_id AS parentSpanID, service AS serviceName, "
                    "name AS operationName, ts AS startTime, duration_ms AS duration FROM spans WHERE trace_id = "
                    + latest + " ORDER BY ts", 3)]},
]
d = {"uid": "obs", "title": "Observability platform", "schemaVersion": 39, "version": 1, "refresh": "5s",
     "time": {"from": "now-15m", "to": "now"}, "panels": panels}
with open("grafana/dashboards/obs.json", "w") as f:
    json.dump(d, f, indent=1)
