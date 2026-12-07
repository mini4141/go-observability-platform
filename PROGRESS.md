# Progress

## Baseline (before the build, 2026-12-07)

- Free disk on C: 50814 MB (about 49.6 GB)
- Docker at baseline: 3 containers (roblox-trend-analytics-postgres-1, casebook-embeddings, casebook-vector-db), 3 images (pgvector, ollama, timescaledb), 10 volumes, networks bridge/host/none/kind/casebook_default/roblox-trend-analytics_default, no kind clusters. Lists saved in `.local/` (gitignored).
- Cache sizes: go-build 3990 MB, go mod 3541 MB, ms-playwright 5909 MB, npm-cache 1746 MB, npm global 2416 MB, pip 145 MB, ~/.terraform.d 808 MB.

## Requirement coverage (SPECS section 2)

- [x] Go services, concurrency, gRPC/REST
- [x] Kubernetes and Helm
- [x] Terraform on a cloud
- [x] Prometheus, Grafana, OpenTelemetry
- [x] ClickHouse and Postgres
- [x] MySQL and MongoDB monitoring
- [x] Temporal workflows
- [x] Lambda automation, AWS services
- [x] Python and TypeScript tooling
- [x] CI/CD

## Phase 0, scaffold
- [x] Layout, README, PROGRESS, DECISIONS, .gitignore, .gitattributes, .env.example, CI

## Phase 1, local
- [x] tests/ reports for every layer
- [x] logs/ headline check and requirement logs
- [x] screenshots 01 to 04
- [ ] CI green on main

## Phase 2, cloud
- [ ] screenshots/01-cloud-...png, logs/, resources.txt

## Phase 3, destroy
- [ ] destroy.sh, verify-destroyed.sh exit 0

## Phase 4, write-up
- [ ] docs/PORTFOLIO.md, README
