# pykit

`pykit` is a compact foundation for a PostgreSQL-backed Python HTTP service. It provides operational behavior that is easy to verify and leaves product-specific code out.

## Included

- Typed environment configuration that fails at startup on invalid values
- JSON logs and bounded, validated `X-Request-ID` propagation
- Separate liveness and database-backed readiness endpoints
- A stable error envelope with request metadata
- A narrow bearer-authentication interface with explicit scope checks
- Graceful database pool and telemetry shutdown through the application lifespan
- Alembic migration wiring with a reversible example migration
- Optional OTLP/HTTP trace export with service resource identity
- Unit tests and an opt-in real PostgreSQL integration test
- A locked Python environment, multi-stage non-root image, CI, and an operations runbook

Token verification, role modelling, domain models, deployment infrastructure, and a generic repository layer are intentionally not included. Those choices belong to the service using this foundation.

## Local use

Requirements are Python 3.12, `uv`, Docker with Compose, and Make.

```console
uv sync --frozen
docker compose up -d --wait postgres
export PYKIT_DATABASE_URL=postgresql://pykit:pykit-local@localhost:55432/pykit
export PYKIT_TEST_DATABASE_URL=$PYKIT_DATABASE_URL
uv run alembic upgrade head
make check test integration
uv run pykit
```

The service listens on `http://localhost:8000`. Configuration uses the `PYKIT_` prefix. See [the runbook](docs/runbook.md) before adapting the service for deployment.

## Validation

`make check` runs formatting, lint, and strict type checks. `make test` runs isolated unit tests, including the consumer in `examples/catalog.py`. `make integration` requires `PYKIT_TEST_DATABASE_URL` and executes against PostgreSQL. `make build` creates the wheel and source distribution. `make audit` checks locked runtime dependencies for known vulnerabilities. `make image-smoke` builds the image, connects it to disposable PostgreSQL, waits for readiness, and verifies the non-root and read-only runtime controls.

The container expects its database URL at runtime:

```console
docker build -t pykit:local .
docker run --rm --read-only --tmpfs /tmp:rw,noexec,nosuid,size=16m \
  --user 10001:10001 -e PYKIT_DATABASE_URL pykit:local
```

## Design notes

The application factory accepts a database boundary so health behavior and lifecycle cleanup can be tested without a network. The production implementation uses a bounded asyncpg pool. Readiness performs a fresh query with an application-level timeout. A caller-provided request ID is used only when it matches a restricted character set and length; otherwise a UUID is generated.

Telemetry is optional because a service should remain usable without a collector during local development. When enabled, configuration requires an endpoint and shutdown flushes the batch span processor. Logs are emitted to standard output for collection by the runtime.

`RequirePrincipal` is the stable authentication extension point. A service supplies an asynchronous verifier that returns a subject and scopes. The foundation parses the HTTP bearer boundary, rejects duplicate or malformed credentials, emits a consistent error envelope, and enforces required scopes. It does not prescribe tokens, identity providers, or domain roles.

## Compatibility and rollback

Version 0.2 adds error-envelope handling for framework validation and HTTP errors. Consumers that asserted FastAPI's default validation body must update those assertions before adopting it. Existing application factories and health endpoints remain compatible. The new authentication classes are additive.

Pin a reviewed commit when adopting this repository. To roll back, restore the earlier pin and redeploy the previous immutable image. No schema change is required for this upgrade. If an application has adopted the new error envelope, roll back its clients and service together.

## License

MIT
