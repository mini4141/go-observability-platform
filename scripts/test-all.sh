#!/usr/bin/env bash
# Run every local test layer. Output goes to proof/phase1-local/tests/ (or $OUT).
set -uo pipefail
cd "$(dirname "$0")/.."
OUT=${OUT:-proof/phase1-local/tests}
mkdir -p "$OUT"
fail=0
run() { name=$1; shift; echo "== $name"; if "$@" >"$OUT/$name.txt" 2>&1; then echo "PASS $name"; else echo "FAIL $name"; tail -20 "$OUT/$name.txt"; fail=1; fi; }
run go-vet go vet ./...
run go-test go test -v ./...
run go-integration env INTEGRATION=1 go test -v -tags integration -count=1 ./tests/...
run headline scripts/headline.sh
run tools scripts/tools-check.sh
exit $fail
