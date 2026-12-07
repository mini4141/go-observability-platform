#!/usr/bin/env bash
# Start the whole stack locally and seed it.
set -euo pipefail
cd "$(dirname "$0")/.."
docker compose build collector
docker compose up -d --wait --wait-timeout 300
scripts/seed.sh
echo "Grafana http://localhost:3000  Temporal http://localhost:8233  API http://localhost:8080"
