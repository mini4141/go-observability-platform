# Decisions

One line each: date, decision, reason.

- 2026-12-07 Go toolchain on the host is 1.27.4, module targets the `go` line in `go.mod`; reason: host already has it, no install needed.
- 2026-12-07 Proof screenshots use `playwright-core` driving the system Edge/Chrome; reason: avoids a 150 MB browser download that would have to be cleaned up.
- 2026-12-07 TypeScript CLI runs with Node's built-in type stripping (no build step, no dependencies); reason: keeps the CLI a thin wrapper.
- 2026-12-07 One Docker image holds all Go binaries (`collector`, `api`, `worker`, `sampleapp`); reason: one build, one ECR repo.
- 2026-12-07 Postgres is published on host port 56432; reason: 5432 and 55432 are used by another project's container on this PC.
- 2026-12-07 EKS uses two t3.medium nodes, not one t3.small; reason: ClickHouse, Temporal, Grafana, Prometheus, MySQL, MongoDB and four Go services do not fit in 2 GB.
- 2026-12-07 RDS parameter group sets rds.force_ssl=0; reason: Temporal auto-setup connects without TLS. The database is private to the cluster security group.
- 2026-12-07 ClickHouse and the sample targets use emptyDir on EKS instead of a PVC; reason: avoids the EBS CSI add-on and its IAM for a 35-minute showcase.
- 2026-12-07 Node role (launch template with metadata hop limit 2) gives the worker S3 access instead of IRSA; reason: simpler, scoped to one bucket.
- 2026-12-07 Cloud UIs are reached with kubectl port-forward, no load balancers; reason: nothing public to forget in destroy.
- 2026-12-07 Helm chart files for Grafana and Prometheus are copied from otel/ and grafana/ by scripts/deploy.sh (gitignored copy); reason: single source of truth.
