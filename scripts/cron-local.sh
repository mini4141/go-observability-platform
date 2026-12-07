#!/usr/bin/env bash
# Local stand-in for the scheduled Lambda: run the Postgres backup workflow through the API.
set -euo pipefail
API_URL=${API_URL:-http://localhost:8080}
curl -fsS -X POST "$API_URL/v1/workflows/BackupPostgres/start"; echo
