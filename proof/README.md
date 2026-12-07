# Proof index

## Phase 1, local (Docker Compose)

| File | What it proves |
|---|---|
| phase1-local/tests/go-vet.txt, go-test.txt | Go vet and unit tests pass |
| phase1-local/tests/go-integration.txt | ClickHouse and Postgres round trips against the running stack |
| phase1-local/tests/headline.txt | One trace id seen in the collector log, ClickHouse and the API |
| phase1-local/tests/tools.txt | Python and TypeScript tools call the API |
| phase1-local/logs/collector-trace.txt | Collector log lines for the headline trace |
| phase1-local/logs/clickhouse-query.txt | The same trace in the ClickHouse spans table |
| phase1-local/logs/targets.txt | MySQL and MongoDB health checks from the collector |
| phase1-local/logs/tools.txt | Output of the Python and TypeScript tools |
| phase1-local/logs/trace-*.json, metrics.json | API responses for the trace and metrics |
| phase1-local/screenshots/01-trace-through-api.png | `GET /v1/traces/{id}` returns the spans |
| phase1-local/screenshots/02-grafana.png | Grafana: Prometheus panels, ClickHouse table, trace panel |
| phase1-local/screenshots/03-temporal.png | Completed BackupPostgres and RebuildIndex runs |
| phase1-local/screenshots/04-prometheus-targets.png | Prometheus scraping collector, API and sample app |

## Phase 2, cloud (Amazon EKS, ap-southeast-2)

| File | What it proves |
|---|---|
| phase2-cloud/resources.txt | Terraform-managed resources and tagged ARNs (account id redacted) |
| phase2-cloud/tests/smoke.txt | Trace returned by the API on EKS, workflow started, backup object written to S3 |
| phase2-cloud/logs/kubectl.txt | Nodes and pods running on EKS |
| phase2-cloud/logs/cloud-collector.txt | Collector log on EKS |
| phase2-cloud/logs/lambda.txt | Lambda invoked and the scheduled runs in CloudWatch Logs |
| phase2-cloud/logs/cloud-tools.txt, cloud-trace-*.json, cloud-metrics.json | Tools and API output against EKS |
| phase2-cloud/screenshots/cloud-01-trace-through-api.png | `GET /v1/traces/{id}` on EKS |
| phase2-cloud/screenshots/cloud-02-grafana.png | Grafana on EKS with the trace panel |
| phase2-cloud/screenshots/cloud-03-temporal.png | Temporal on EKS with completed runs |

## Phase 3, destroy

| File | What it proves |
|---|---|
| phase3-destroy/verify-destroyed.txt | No EKS, RDS, ECR, Lambda, S3, load balancer, volume, instance, NAT or log group left |
