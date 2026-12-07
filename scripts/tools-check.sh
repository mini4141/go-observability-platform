#!/usr/bin/env bash
# Run the Python and TypeScript tools against the API.
set -euo pipefail
cd "$(dirname "$0")/.."
export API_URL=${API_URL:-http://localhost:8080}
echo "--- python tools/py/svc_list.py"
python tools/py/svc_list.py
echo "--- node tools/ts/wf-start.ts BackupPostgres"
node tools/ts/wf-start.ts BackupPostgres
