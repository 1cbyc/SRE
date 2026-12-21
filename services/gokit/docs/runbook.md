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

`make image-smoke` builds the image, starts disposable PostgreSQL on an isolated network, applies the embedded migration, and proves database-backed readiness. It also checks numeric identity 10001, a read-only root filesystem, all capabilities dropped, and `no-new-privileges`. The command publishes only a random loopback port and removes its containers and network on exit.

## Authentication incident

1. Use the request ID to correlate the 401 or 403 with application-owned authentication logs. Never log the authorization header or raw credential.
2. For 401 responses, check issuer availability, validation keys, clock skew, token expiry, and credential revocation in the application authenticator.
3. For 403 responses, check the principal-to-scope mapping. The response intentionally does not disclose which scope is absent.
4. If the identity provider is degraded, fail closed. Do not bypass `auth.Require` or grant a default principal.
5. Roll back the protected route wiring if the new boundary itself is at fault. No migration or data rollback is required.
