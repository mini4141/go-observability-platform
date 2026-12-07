# Go Observability Platform

## The problem

Platform teams need to see what their services and databases are doing without stitching together five tools by hand.
This project is a small, working observability platform: a Go collector receives OpenTelemetry traces, a Go API serves them back, ClickHouse and Postgres store them, Grafana draws them, and Temporal runs maintenance jobs against the monitored data.
The one behaviour it proves end to end: **one request produces one trace id that is visible in the collector log, the ClickHouse `spans` table, the API and the Grafana trace panel**, locally and on Amazon EKS.

## Architecture

```mermaid
flowchart LR
  A[Sample app] -->|HTTP + traceparent| API[Go API chi]
  A -->|OTLP gRPC| C[Go collector]
  API -->|OTLP gRPC| C
  C --> CH[(ClickHouse)]
  C --> PG[(Postgres / RDS)]
  API --> CH
  API --> PG
  API -->|start workflow| T[Temporal]
  T --> W[Go worker]
  W --> PG
  W --> S3[(S3)]
  C -->|health queries| MY[(MySQL)]
  C -->|health queries| MO[(MongoDB)]
  P[Prometheus] --> C
  P --> API
  G[Grafana] --> CH
  G --> P
  L[Lambda + EventBridge] --> S3
```

## Stack and what each part does

| Technology | Where it is used |
|---|---|
| Go, chi, gRPC, OpenAPI | `cmd/collector` (OTLP gRPC ingest), `cmd/api` (REST, `/openapi.yaml`) |
| OpenTelemetry SDK | every Go service exports spans to the collector; trace context flows through HTTP |
| ClickHouse | spans and metrics tables, written by the collector, read by the API and Grafana |
| PostgreSQL (pgx) / RDS | service registry and maintenance runs; also Temporal's store on AWS |
| MySQL, MongoDB | sample targets the collector health-checks every 15 s |
| Temporal (Go SDK) | `BackupPostgres` and `RebuildIndex`, one activity each, started through the API |
| Prometheus, Grafana | scrape collector, API and sample app; provisioned dashboard with a ClickHouse trace panel |
| Docker, Compose | local stack of 12 containers |
| Kubernetes (EKS), Helm | `deploy/helm/obs`, one chart for every component |
| Terraform | `infra/`: EKS, node group, RDS, ECR, S3, Lambda, EventBridge, CloudWatch Logs, IAM |
| Lambda, S3, CloudWatch | scheduled heartbeat function; backups bucket; 1-day log retention |
| Python, TypeScript | `tools/py/svc_list.py`, `tools/ts/wf-start.ts` call the API |
| GitHub Actions | build, vet, tests, tools against a mock API, Terraform and Helm validation |

## Proof

Local (Docker Compose):

![Grafana, local](../proof/phase1-local/screenshots/02-grafana.png)
![Temporal, local](../proof/phase1-local/screenshots/03-temporal.png)

On EKS (same trace, same dashboard):

![Grafana, EKS](../proof/phase2-cloud/screenshots/cloud-02-grafana.png)
![Temporal, EKS](../proof/phase2-cloud/screenshots/cloud-03-temporal.png)

Every artifact is listed in [proof/README.md](../proof/README.md). The destroy check is in `proof/phase3-destroy/verify-destroyed.txt`.

## What was hard

- Pods started before ClickHouse and Temporal were ready and restarted a few times on EKS. Kubernetes retries made it converge, which is acceptable for a showcase but a readiness gate would be cleaner.
- Pods reach the node's S3 permissions only if the instance metadata hop limit is 2, so the node group uses a launch template.
- RDS for Postgres 16 forces SSL by default, which Temporal's auto-setup image does not use; a parameter group turns it off (the database is private to the cluster).
- The Temporal UI sets a strict Content-Security-Policy that blocks headless Edge, so the screenshot script bypasses CSP for that page.
- Port clashes on a shared dev PC: Postgres is published on 56432.

## Approximate cost

One run of about 35 minutes: EKS control plane about $0.06, two t3.medium nodes about $0.06, RDS db.t4g.micro about $0.01, Lambda, S3 and logs a few cents at most. Total under $0.25. Everything was destroyed and verified.

## Reproduce

```bash
scripts/dev-up.sh && scripts/test-all.sh && scripts/capture-proof.sh phase1-local   # local
scripts/deploy.sh && scripts/smoke-cloud.sh                                        # AWS
scripts/destroy.sh && scripts/verify-destroyed.sh
```

Needs Docker Desktop, Go, Terraform, kubectl, Helm, AWS CLI with the profile `go-observability-platform-deployer`, Python 3 and Node 24.
