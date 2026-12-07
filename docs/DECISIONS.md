# Decisions

One line each: date, decision, reason.

- 2026-12-07 Go toolchain on the host is 1.27.4, module targets the `go` line in `go.mod`; reason: host already has it, no install needed.
- 2026-12-07 Proof screenshots use `playwright-core` driving the system Edge/Chrome; reason: avoids a 150 MB browser download that would have to be cleaned up.
- 2026-12-07 TypeScript CLI runs with Node's built-in type stripping (no build step, no dependencies); reason: keeps the CLI a thin wrapper.
- 2026-12-07 One Docker image holds all Go binaries (`collector`, `api`, `worker`, `sampleapp`); reason: one build, one ECR repo.
- 2026-12-07 Postgres is published on host port 56432; reason: 5432 and 55432 are used by another project's container on this PC.
