#!/usr/bin/env bash
# Headline check: one request, one trace id, seen in collector log, ClickHouse and the API.
set -euo pipefail
cd "$(dirname "$0")/.."
API=${API_URL:-http://localhost:8080}
TRIGGER=${TRIGGER_URL:-http://localhost:8081}
TID=$(curl -fsS "$TRIGGER/trigger")
echo "trace id: $TID"
sleep 6   # batch exporter flush
echo "--- collector log"
docker compose logs collector --no-log-prefix 2>/dev/null | grep "$TID" | head -5
docker compose logs collector --no-log-prefix 2>/dev/null | grep -q "$TID" || { echo "FAIL: not in collector log"; exit 1; }
echo "--- ClickHouse"
docker compose exec -T clickhouse clickhouse-client --user obs --password "${CLICKHOUSE_PASSWORD:-ch-local-only}" \
  --query "SELECT service, name, round(duration_ms,2) FROM obs.spans WHERE trace_id='$TID' ORDER BY ts FORMAT PrettyCompact" | tee /dev/stderr | grep -q api || { echo "FAIL: not in ClickHouse"; exit 1; }
echo "--- API"
curl -fsS "$API/v1/traces/$TID" | tee /dev/stderr | grep -q "$TID" || { echo "FAIL: not in API"; exit 1; }
echo
echo "PASS: trace $TID seen in collector log, ClickHouse and API"
