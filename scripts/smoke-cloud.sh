#!/usr/bin/env bash
# Phase 2 smoke test and proof capture against EKS (through kubectl port-forward).
set -euo pipefail
cd "$(dirname "$0")/.."
. scripts/aws-env.sh
out=proof/phase2-cloud
mkdir -p "$out/logs" "$out/tests" "$out/screenshots"
redact() { sed -E 's/[0-9]{12}/<account>/g; s/([0-9]{1,3}\.){3}[0-9]{1,3}/<ip>/g'; }
tf() { terraform -chdir=infra output -raw "$1"; }

kubectl port-forward svc/api 18080:8080 >/dev/null 2>&1 &
kubectl port-forward svc/sampleapp 18081:8081 >/dev/null 2>&1 &
kubectl port-forward svc/grafana 13000:3000 >/dev/null 2>&1 &
kubectl port-forward svc/temporal-ui 18233:8080 >/dev/null 2>&1 &
trap 'kill $(jobs -p) 2>/dev/null || true' EXIT
for i in $(seq 1 30); do curl -fsS localhost:18080/healthz >/dev/null 2>&1 && curl -fsS localhost:18081/healthz >/dev/null 2>&1 && break; sleep 2; done

export API_URL=http://localhost:18080 TRIGGER_URL=http://localhost:18081
{
  echo "== trace through EKS"
  TID=$(curl -fsS "$TRIGGER_URL/trigger"); echo "trace id: $TID"; sleep 8
  curl -fsS "$API_URL/v1/traces/$TID" | python -m json.tool | head -40
  curl -fsS "$API_URL/v1/traces/$TID" | grep -q "$TID" && echo "PASS: trace $TID returned by the API on EKS"
  echo "== workflow on EKS"
  curl -fsS -X POST "$API_URL/v1/workflows/BackupPostgres/start"; echo
  sleep 8
  echo "== backup object in S3"
  aws s3 ls "s3://$(tf bucket)/backups/" | redact
} 2>&1 | tee "$out/tests/smoke.txt"

kubectl get nodes,pods -o wide 2>&1 | redact > "$out/logs/kubectl.txt"
kubectl logs deploy/collector --tail=20 2>&1 | redact > "$out/logs/cloud-collector.txt"
aws lambda invoke --function-name "$(tf lambda_name)" "$out/logs/.lambda-out.json" --log-type Tail --query LogResult --output text | base64 -d | redact > "$out/logs/lambda.txt" || true
cat "$out/logs/.lambda-out.json" >> "$out/logs/lambda.txt"; rm -f "$out/logs/.lambda-out.json"
sleep 5
aws logs tail "/aws/lambda/go-observability-platform-automation" --since 10m 2>&1 | redact >> "$out/logs/lambda.txt" || true
{
  echo "# Cloud resources (account id and IPs redacted)"
  terraform -chdir=infra state list
  echo; echo "# Tagged Project=go-observability-platform"
  aws resourcegroupstaggingapi get-resources --tag-filters Key=Project,Values=go-observability-platform --query 'ResourceTagMappingList[].ResourceARN' --output text | tr '\t' '\n' | sort
  echo; echo "# Started: $(cat .local/cloud-start)"
} 2>&1 | redact > "$out/resources.txt"

GRAFANA_URL=http://localhost:13000 TEMPORAL_URL=http://localhost:18233 scripts/capture-proof.sh phase2-cloud
