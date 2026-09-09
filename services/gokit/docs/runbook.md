# Operations runbook

## Startup verification

1. Apply migrations with `migrate up` as a separate deployment step.
2. Start `service` with `GOKIT_DATABASE_URL` supplied through the runtime secret store.
3. Confirm `/health/live` returns 200.
4. Confirm `/health/ready` returns 200 and includes an `X-Request-ID` header.
5. Confirm JSON logs contain the expected service and environment identity.

Liveness does not query PostgreSQL. Readiness uses a one-second default deadline and returns 503 when PostgreSQL is unavailable.

## Shutdown

Send SIGTERM and allow at least `GOKIT_SHUTDOWN_TIMEOUT` before forcing termination. The service stops accepting work, drains HTTP requests, flushes telemetry, and closes the database pool. A non-zero exit means at least one shutdown operation failed or timed out.

## Migration and rollback

Back up production data before schema changes. Run `migrate up` once from a controlled deployment job, not from every service replica. This foundation migration creates only `service_meta`.

`migrate down` drops `service_meta` and destroys its rows. Confirm the table is unused and preserve its data before rollback. Application migrations should be forward-compatible across the versions that can run during a rollout.

## Readiness incident

1. Correlate the request ID with the `readiness check failed` log.
2. Check PostgreSQL reachability, credentials, connection limits, and query latency.
3. Confirm the configured URL names the intended database without printing its password.
4. Restore the dependency or configuration. Do not route traffic by changing liveness.

## Telemetry incident

OTLP export is disabled by default. When enabled, confirm the configured base URL accepts `/v1/traces` and `/v1/metrics`. An unavailable collector must not be treated as proof that application requests failed.

## Container expectations

The image runs as numeric UID and GID 10001. It needs no writable root paths and can run with a read-only root filesystem. The runtime requires outbound access to PostgreSQL and, when enabled, the OTLP endpoint. It should receive no Linux capabilities.
