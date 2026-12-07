#!/usr/bin/env bash
# Stop the stack. Pass --purge to delete this project's volumes and images too.
set -euo pipefail
cd "$(dirname "$0")/.."
if [ "${1:-}" = "--purge" ]; then
  docker compose down -v --rmi all --remove-orphans
else
  docker compose down --remove-orphans
fi
