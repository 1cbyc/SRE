# tskit

`tskit` is a strict TypeScript foundation for small HTTP services that need predictable operational behavior from the first deployment.

It provides:

- startup validation for every environment boundary
- structured logs with authorization and cookie redaction
- bounded request IDs, stable JSON errors, and runtime body validation
- independent liveness and PostgreSQL-backed readiness
- signal-aware graceful shutdown with a hard deadline
- serialized, transactional PostgreSQL migrations
- optional OTLP/HTTP traces and metrics
- unit tests, a real PostgreSQL integration test, and a non-root container image

## Requirements

- Node.js 22 or 24 LTS
- npm
- PostgreSQL 17 for local integration testing
- Docker for the disposable database and image checks

## Use

Install and validate the repository:

```text
npm ci
npm run check
npm test
npm run build
```

Start PostgreSQL, apply migrations, and run the service:

```text
docker compose up -d --wait postgres
TSKIT_DATABASE_URL=postgresql://tskit:local-only-password@127.0.0.1:55434/tskit npm run migrate
TSKIT_DATABASE_URL=postgresql://tskit:local-only-password@127.0.0.1:55434/tskit npm start
```

Run the real-dependency test with `TSKIT_TEST_DATABASE_URL` set to a disposable database. The test drops only `service_meta` and `schema_migrations`, so never point it at a shared or production database.

## Configuration

`TSKIT_DATABASE_URL` is required. The service binds to `127.0.0.1:8080` by default. `TSKIT_HOST`, `TSKIT_PORT`, `TSKIT_LOG_LEVEL`, `TSKIT_DATABASE_POOL_MAX`, and `TSKIT_SHUTDOWN_TIMEOUT_MS` tune runtime behavior. Telemetry is disabled unless `TSKIT_OTEL_ENABLED=true`; `TSKIT_OTEL_ENDPOINT` then selects the OTLP/HTTP base endpoint.

## Design boundaries

Fastify owns HTTP lifecycle and JSON logging. Zod validates values that TypeScript cannot prove at runtime. PostgreSQL readiness has a two-second query deadline, while liveness never calls a dependency. Migration files are ordered, tracked, transactionally applied, and serialized with an advisory lock.

This repository intentionally does not define authentication policy, authorization rules, domain models, cloud resources, or deployment topology. Add those for the application using explicit hooks and modules. See [docs/runbook.md](docs/runbook.md) for operating procedures.
