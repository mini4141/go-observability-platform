#!/usr/bin/env bash
# Capture proof for a phase: scripts/capture-proof.sh phase1-local | phase2-cloud
# phase2-cloud reads GRAFANA_URL, TEMPORAL_URL, API_URL and TRIGGER_URL from the environment.
set -euo pipefail
cd "$(dirname "$0")/.."
phase=${1:?usage: capture-proof.sh phase1-local|phase2-cloud}
out=proof/$phase
mkdir -p "$out/screenshots" "$out/logs" "$out/tests"
prefix=""; [ "$phase" = phase2-cloud ] && prefix="cloud-"
GRAFANA_URL=${GRAFANA_URL:-http://localhost:3000}
TEMPORAL_URL=${TEMPORAL_URL:-http://localhost:8233}
API_URL=${API_URL:-http://localhost:8080}
TRIGGER_URL=${TRIGGER_URL:-http://localhost:8081}
export API_URL TRIGGER_URL

(cd tools/proof && npm install --no-audit --no-fund --loglevel=error)

TID=$(curl -fsS "$TRIGGER_URL/trigger"); sleep 6
curl -fsS "$API_URL/v1/traces/$TID" | python -m json.tool > "$out/logs/${prefix}trace-$TID.json"
curl -fsS "$API_URL/v1/metrics" | python -m json.tool | head -60 > "$out/logs/${prefix}metrics.json"
python tools/py/svc_list.py > "$out/logs/${prefix}tools.txt"
node tools/ts/wf-start.ts RebuildIndex >> "$out/logs/${prefix}tools.txt"
node tools/ts/wf-start.ts BackupPostgres >> "$out/logs/${prefix}tools.txt"
sleep 8

# Selected API output is shown in the browser as a screenshot of the JSON.
node tools/proof/capture.mjs "$out/screenshots" \
  "${prefix}01-trace-through-api=$API_URL/v1/traces/$TID" \
  "${prefix}02-grafana=$GRAFANA_URL/d/obs/observability-platform?orgId=1&kiosk" \
  "${prefix}03-temporal=$TEMPORAL_URL/namespaces/default/workflows"
echo "$TID" > "$out/logs/${prefix}headline-trace-id.txt"
if [ "$phase" = phase1-local ]; then
  docker compose logs collector --no-log-prefix | grep "$TID" > "$out/logs/collector-trace.txt"
  docker compose exec -T clickhouse clickhouse-client --user obs --password "${CLICKHOUSE_PASSWORD:-ch-local-only}" \
    --query "SELECT service, name, round(duration_ms,2) AS ms, trace_id FROM obs.spans WHERE trace_id='$TID' ORDER BY ts FORMAT PrettyCompact" > "$out/logs/clickhouse-query.txt"
  docker compose logs collector --no-log-prefix | grep '"target check"' | tail -6 > "$out/logs/targets.txt"
  node tools/proof/capture.mjs "$out/screenshots" "04-prometheus-targets=http://localhost:9090/targets"
fi
echo "captured $out"
