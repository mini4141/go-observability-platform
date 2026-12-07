#!/usr/bin/env bash
# Phase 2: create the AWS infrastructure, push the image, install the chart.
set -euo pipefail
cd "$(dirname "$0")/.."
. scripts/aws-env.sh
aws sts get-caller-identity --query Arn --output text >/dev/null
[ -f .local/cloud-start ] || date -u +%FT%TZ > .local/cloud-start
echo "cloud window started: $(cat .local/cloud-start)"

terraform -chdir=infra init -input=false
terraform -chdir=infra apply -auto-approve -input=false
out() { terraform -chdir=infra output -raw "$1"; }

aws eks update-kubeconfig --name "$(out cluster_name)" --kubeconfig "$KUBECONFIG" >/dev/null
REPO=$(out ecr_repository_url)
aws ecr get-login-password | docker login --username AWS --password-stdin "$(out ecr_registry)" >/dev/null
docker build -q -t "$REPO:cloud" .
docker push -q "$REPO:cloud"

# Chart input files are single-sourced from otel/ and grafana/.
mkdir -p deploy/helm/obs/files
cp otel/prometheus.yml grafana/provisioning/datasources/datasources.yml grafana/provisioning/dashboards/dashboards.yml grafana/dashboards/obs.json deploy/helm/obs/files/

[ -f .local/cloud-secrets ] || { echo "CH_PW=$(openssl rand -hex 12)"; echo "MYSQL_PW=$(openssl rand -hex 12)"; } > .local/cloud-secrets
. .local/cloud-secrets
helm upgrade --install obs deploy/helm/obs --wait --timeout 15m \
  --set-string image.repository="$REPO" --set-string image.tag=cloud \
  --set-string db.host="$(out rds_address)" --set-string db.password="$(out db_password)" \
  --set-string backupBucket="$(out bucket)" \
  --set-string passwords.clickhouse="$CH_PW" --set-string passwords.mysql="$MYSQL_PW"
kubectl get pods -o wide
echo "deployed"
