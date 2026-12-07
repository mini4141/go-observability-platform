#!/usr/bin/env bash
# Send a little traffic so dashboards are never empty.
set -euo pipefail
for i in $(seq 1 10); do curl -fsS -X POST localhost:8081/trigger >/dev/null; echo -n .; sleep 0.5; done
echo
