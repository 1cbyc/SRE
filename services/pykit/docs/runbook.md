# Operations runbook

## Configuration

The process refuses to start without `PYKIT_DATABASE_URL`. Use a PostgreSQL URL from a secret store. Set `PYKIT_ENVIRONMENT` to `production`, `staging`, `test`, or `development`. Enable trace export only when `PYKIT_OTEL_ENABLED=true` and set `PYKIT_OTEL_ENDPOINT` to the collector HTTP endpoint.

Do not put credentials in command history, image layers, or repository files.

## Deployment checks

1. Run migrations as a separate, single-owner deployment step with `uv run alembic upgrade head`.
2. Start the service and wait for `GET /health/ready` to return 200.
3. Confirm `GET /health/live` returns 200 and both endpoints return `X-Request-ID`.
4. Confirm logs contain the expected service and environment and do not contain credentials.
5. Send a known request and confirm its trace reaches the configured collector when telemetry is enabled.
6. Exercise one protected endpoint with a valid credential, a missing credential, and a credential without the required scope.

The liveness endpoint tests only the process. Readiness tests a live database query and returns 503 when the dependency is unavailable. Do not route traffic to an instance that is not ready.

## Failure response

- Readiness 503: verify database reachability, credentials, pool exhaustion, and migration state. Do not restart repeatedly when the database is the failing dependency.
- Startup failure: read the validation error, correct the named setting, and redeploy. The service deliberately fails closed on invalid configuration.
- Elevated 500 responses: group structured logs by `request_id`, inspect matching traces, and roll back if the failure began with the deployment.
- Shutdown delay: allow the process termination grace period to exceed active request duration and database pool closure time.
- Authentication failures: distinguish 401 credential rejection from 403 scope rejection. Check identity-provider health and policy changes without recording bearer values.

## Migration rollback

Review every migration before deployment and back up state according to the database policy. Test both directions locally. Use `uv run alembic downgrade <revision>` only after confirming that the downgrade preserves required data. Prefer a forward repair when a downgrade would discard data.

## Rollback

Restore the previous immutable image, wait for readiness, then verify one known request. Do not reverse a schema migration until its data implications have been reviewed. Record the image digest, migration revision, time, and operator.
