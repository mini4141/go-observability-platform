#!/usr/bin/env bash
# Phase 3: remove everything the deploy created. Safe to re-run.
set -uo pipefail
cd "$(dirname "$0")/.."
. scripts/aws-env.sh
CLUSTER=go-observability-platform
if aws eks describe-cluster --name "$CLUSTER" >/dev/null 2>&1; then
  aws eks update-kubeconfig --name "$CLUSTER" --kubeconfig "$KUBECONFIG" >/dev/null 2>&1
  kubectl scale deployment --all --replicas=0 2>&1 || true
  helm uninstall obs --wait 2>&1 || true
  kubectl delete pvc --all 2>&1 || true
fi
BUCKET=$(terraform -chdir=infra output -raw bucket 2>/dev/null || true)
[ -n "$BUCKET" ] && aws s3 rm "s3://$BUCKET" --recursive 2>&1 | tail -2
aws ecr batch-delete-image --repository-name "$CLUSTER" \
  --image-ids "$(aws ecr list-images --repository-name "$CLUSTER" --query 'imageIds[*]' --output json 2>/dev/null || echo '[]')" >/dev/null 2>&1 || true
terraform -chdir=infra destroy -auto-approve -input=false
rc=$?
docker logout "$(aws sts get-caller-identity --query Account --output text 2>/dev/null).dkr.ecr.$AWS_REGION.amazonaws.com" >/dev/null 2>&1 || true
[ $rc -eq 0 ] && date -u +%FT%TZ > .local/cloud-end
exit $rc
