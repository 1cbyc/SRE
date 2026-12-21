# gokit

`gokit` is a compact foundation for a PostgreSQL-backed Go HTTP service. It provides operational behavior that is easy to keep while application-specific packages grow around it.

## Included

- validated environment configuration with conservative defaults
- structured JSON logging and bounded request IDs
- independent liveness and database-backed readiness endpoints
- stable JSON error responses that do not expose internal failures
- a provider-neutral bearer authentication and scope boundary
- graceful HTTP, database, and telemetry shutdown
- optional OTLP/HTTP traces and metrics
- reversible embedded PostgreSQL migration wiring
- race-tested handlers and real-database migration validation
- a static, non-root container image and SHA-pinned CI

Identity-provider selection, token parsing, business entities, cloud deployment, and a general application framework are deliberately outside this repository.

## Run locally

Requirements are Go 1.25 or newer with toolchain downloads enabled, Docker, and Make. The module selects Go 1.27.1.

```console
docker compose up -d postgres
export GOKIT_DATABASE_URL=postgresql://gokit:local-only@localhost:55433/gokit
go run ./cmd/migrate up
go run ./cmd/service
curl -i http://127.0.0.1:8080/health/ready
```

The service binds to loopback by default. Set `GOKIT_LISTEN_ADDRESS=0.0.0.0:8080` in a container.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `GOKIT_DATABASE_URL` | required | PostgreSQL connection URL |
| `GOKIT_LISTEN_ADDRESS` | `127.0.0.1:8080` | HTTP listen address |
| `GOKIT_SERVICE_NAME` | `gokit` | telemetry and log identity |
| `GOKIT_ENVIRONMENT` | `development` | deployment identity |
| `GOKIT_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |
| `GOKIT_STARTUP_TIMEOUT` | `10s` | initial database connection deadline |
| `GOKIT_SHUTDOWN_TIMEOUT` | `10s` | graceful shutdown deadline |
| `GOKIT_READINESS_TIMEOUT` | `1s` | database readiness deadline |
| `GOKIT_TELEMETRY_ENABLED` | `false` | enable OTLP/HTTP export |
| `GOKIT_OTLP_ENDPOINT` | empty | OTLP/HTTP collector base URL |

Invalid configuration stops the process before it listens. Secrets in the database URL are never logged.

## Validate

```console
make check test build
docker compose up -d postgres
GOKIT_TEST_DATABASE_URL=postgresql://gokit:local-only@localhost:55433/gokit make integration
govulncheck ./...
docker build -t gokit:local .
make image-smoke
```

See [docs/runbook.md](docs/runbook.md) for startup, migration, rollback, and incident procedures.

## Design notes

The service uses `net/http` routing so handlers remain standard middleware-compatible code. `pgxpool` owns runtime connections; the migration command uses one `pgx` connection and a transaction. Liveness reports only process health. Readiness performs a bounded database ping and returns 503 without disclosing its cause. Telemetry is optional so local startup never depends on a collector.

The embedded migration runner intentionally supports one foundation migration. Applications should adopt a versioned migration tool before adding concurrent or multi-version deployment workflows.

## Authentication adoption

Implement `auth.Authenticator` in the application. It receives one opaque bearer credential and returns an `auth.Principal`; JWT validation, session lookup, key rotation, issuer policy, and audit decisions stay with that implementation. Wrap protected handlers with `auth.Require`, pass the required scopes, and use `auth.PrincipalFromContext` inside the handler. `examples/catalog` is an executable consumer using the service error envelope.

The boundary rejects missing, duplicate, malformed, and oversized authorization headers with 401 and a bearer challenge. Rejected credentials also return 401. A valid principal without every required scope returns 403. Responses do not identify a missing scope or echo a credential. Scope maps returned to handlers are copied so authentication implementations cannot mutate request authorization concurrently.

## Compatibility and rollback

The optional fourth argument to `httpapi.New` mounts an application handler below `/api/`; route patterns should be written relative to that prefix. Existing three-argument calls retain the original health-only behavior.

To roll back application adoption, pass `nil` again and remove the protected route wiring before removing the `auth` package usage. Database schema and configuration are unchanged. Rolling the container back also removes its built-in readiness health check, so restore the previous platform health configuration at the same time.
