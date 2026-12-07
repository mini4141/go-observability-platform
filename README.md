# Go Observability Platform

![ci](https://github.com/mini4141/go-observability-platform/actions/workflows/ci.yml/badge.svg)

Go services that collect telemetry into ClickHouse and Postgres, run on Kubernetes with Terraform, and use Temporal for maintenance workflows.
One request produces one trace id that shows up in the collector log, the ClickHouse `spans` table, the API and the Grafana trace panel.

```mermaid
flowchart LR
  A[Sample app] -->|OTLP| C[Go collector]
  A -->|HTTP + traceparent| API[Go API]
  API -->|OTLP| C
  C --> CH[(ClickHouse)]
  C --> PG[(Postgres)]
  API --> CH
  API --> PG
  API -->|start| T[Temporal]
  T --> W[Go worker]
  W --> PG
  W --> S3[(S3 or local folder)]
  C --> MY[(MySQL target)]
  C --> MO[(MongoDB target)]
  G[Grafana] --> CH
  G --> P[Prometheus]
  P --> C
  P --> API
```

## Quickstart (Docker Desktop, Git Bash)

```bash
scripts/dev-up.sh        # build and start everything, then send seed traffic
scripts/test-all.sh      # unit, integration, headline trace, tools
scripts/capture-proof.sh phase1-local
scripts/dev-down.sh      # stop (add --purge to delete volumes and images)
```

| UI | URL |
|---|---|
| Grafana dashboard | http://localhost:3000/d/obs |
| Temporal | http://localhost:8233 |
| Prometheus | http://localhost:9090 |
| API | http://localhost:8080/v1/services, `/openapi.yaml` |

Tools: `python tools/py/svc_list.py` and `node tools/ts/wf-start.ts BackupPostgres` (set `API_URL` for another host).

## Deploy to AWS and destroy

```bash
scripts/deploy.sh    # Terraform (EKS, RDS, ECR, S3, Lambda), push images, helm install, smoke test
scripts/destroy.sh   # empty ECR and S3, helm uninstall, terraform destroy
scripts/verify-destroyed.sh
```

Uses the AWS profile `go-observability-platform-deployer` in `ap-southeast-2`. Everything is tagged `Project=go-observability-platform` and `Ephemeral=true`.

## More

- Proof of every phase: [proof/README.md](proof/README.md)
- Write-up: [docs/PORTFOLIO.md](docs/PORTFOLIO.md)
- Decisions: [docs/DECISIONS.md](docs/DECISIONS.md)
