# SPECS.md: Go Observability Platform

## 1. Summary

Platform engineers watch services and databases through one Go API. A collector receives OpenTelemetry data and scrapes Prometheus endpoints, writes spans and metrics to ClickHouse and metadata to Postgres, and Grafana shows dashboards. Temporal runs maintenance workflows against the monitored databases.

**Demo story:**
1. Bring up the stack locally and send traffic to a sample app.
2. Open Grafana: service dashboard from Prometheus and a trace from ClickHouse.
3. Trigger the `BackupPostgres` workflow from the CLI and watch it in Temporal.
4. Run the Python tool to list services and the TypeScript CLI to start a workflow.
5. Repeat on EKS and show the same trace id end to end.

## 2. Requirement coverage matrix

Each row is a requirement found in the mapped jobs, in generic words (no company names). `Covered by` points to code or config. `Proof` points to a file in `proof/`.

| Requirement | Covered by | Proof |
|---|---|---|
| Go services, concurrency, gRPC/REST | `cmd/collector`, `cmd/api` | `tests/go-test.txt` |
| Kubernetes and Helm | `deploy/helm` | `phase2-cloud/logs/kubectl.txt` |
| Terraform on a cloud | `infra/` | `phase2-cloud/resources.txt` |
| Prometheus, Grafana, OpenTelemetry | `otel/`, `grafana/` | `screenshots/02-grafana.png` |
| ClickHouse and Postgres | `internal/store` | `logs/clickhouse-query.txt` |
| MySQL and MongoDB monitoring | `internal/targets` | `logs/targets.txt` |
| Temporal workflows | `workflows/` | `screenshots/03-temporal.png` |
| Lambda automation, AWS services | `infra/lambda` | `phase2-cloud/logs/lambda.txt` |
| Python and TypeScript tooling | `tools/py`, `tools/ts` | `logs/tools.txt` |
| CI/CD | `.github/workflows` | `phase1-local/tests/` |

Mapped jobs (internal, kept out of the repo): 14, 36, 46, 47, 40, 45. Headline items: Go, Kubernetes, Terraform, OpenTelemetry/Prometheus/Grafana, ClickHouse and Postgres, Temporal, AWS.

## 3. Architecture

```mermaid
flowchart LR
  A[Sample app] -->|OTLP| C[Go collector]
  C --> CH[(ClickHouse)]
  C --> PG[(Postgres)]
  API[Go API] --> CH
  API --> PG
  T[Temporal] --> W[Go workers]
  W --> PG
  W --> MY[(MySQL, Mongo targets)]
  G[Grafana] --> CH
  G --> P[Prometheus]
```

## 4. Repository layout

```
cmd/collector/  cmd/api/  cmd/worker/
internal/store/  internal/targets/  workflows/
tools/py/  tools/ts/
otel/  grafana/  deploy/helm/
infra/                 Terraform (EKS, ECR, RDS, Lambda, S3)
scripts/  docs/  tests/  proof/
```

## 5. Features (end-to-end)

### F1: Collector
- Receives OTLP over gRPC, writes spans and metrics to ClickHouse.
- **Accept:** A sample request shows up as spans in ClickHouse.

### F2: Query API
- `GET /v1/services`, `GET /v1/traces/{id}`, `GET /v1/metrics`.
- **Accept:** A trace id returns its spans.

### F3: Temporal maintenance
- `BackupPostgres` and `RebuildIndex` workflows with one activity each; start via API.
- **Accept:** A run is complete in the Temporal UI.

### F4: Dashboards
- Grafana provisioned from files: services, latency, database health.
- **Accept:** The dashboard screenshot shows live data.

### F5: Tools
- Python `svc-list` and TypeScript `wf-start` call the API.
- **Accept:** Both print real output.

## 6. Data model

- `services(id, name, env, last_seen)` in Postgres
- `spans(trace_id, span_id, service, name, duration_ms, ts)` in ClickHouse
- `metrics(service, name, value, ts)` in ClickHouse
- `maintenance_runs(id, workflow, status, started_at)` in Postgres

## 7. Interfaces

- **HTTP:** `/v1/services`, `/v1/traces/{id}`, `/v1/metrics`, `/v1/workflows/{name}/start`, `/healthz`.
- **gRPC:** OTLP ingest on the collector.

## 8. Test plan

| Layer | Test |
|---|---|
| unit | store queries with test containers |
| integration | collector to ClickHouse to API |
| headline | one trace id seen in collector log, ClickHouse and API |
| smoke (cloud) | traffic then query a trace on EKS |

## 9. Phase 1: Local

Docker Compose (kind optional) runs ClickHouse, Postgres, MySQL, MongoDB, Temporal, Prometheus, Grafana, the Go services and a sample app.

- [ ] `tests/`: test reports for every layer in §8
- [ ] `logs/`: output of the headline check and each requirement log named in §2
- [ ] `screenshots/01-...png` onward: one per screenshot named in §2, named NN-what-it-shows

## 10. Phase 2: Cloud (AWS)

| Local | AWS |
|---|---|
| kind / compose | EKS |
| Postgres container | RDS Postgres |
| local registry | ECR |
| local file bucket | S3 |
| cron script | Lambda (scheduled automation) |

`scripts/deploy.sh`:
1. `terraform apply` in `infra/`
2. push images to ECR and `helm upgrade`
3. seed the sample app and send traffic
4. query one trace and run one workflow on EKS

- [ ] `screenshots/01-cloud-....png` for the headline behaviour on the cloud
- [ ] `logs/` smoke output, `resources.txt`

## 11. Phase 3: Destroy

Run `scripts/destroy.sh` (scale deployments to 0, delete Helm releases and PVCs, empty ECR and S3, then `terraform destroy`). `verify-destroyed.sh` checks for no EKS clusters, load balancers, EBS volumes, RDS, ECR, Lambda and S3.

## 12. Out of scope

Alerting rules, multi-tenancy, long retention, auth.
