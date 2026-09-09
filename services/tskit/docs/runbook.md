# Operations runbook

## Startup and verification

Apply migrations as a separate pre-deployment step. Start the service only after migration success. Verify `/health/live` returns 200, then verify `/health/ready` returns 200. A readiness failure means PostgreSQL is unavailable or the query deadline was exceeded.

## Configuration failure

The process exits before listening when required configuration is absent or invalid. Read the `invalid configuration` error, correct the named variable, and restart. Do not substitute a production database URL into local test commands.

## Database failure

Confirm network reachability, credentials, TLS policy, database capacity, and connection limits. Readiness returns 503 while liveness remains 200. This allows an orchestrator to stop new traffic without restarting a process that may recover when PostgreSQL does.

## Migration failure

Migrations use one transaction per file and an advisory lock. A failed file rolls back. Correct the migration or restore from the established backup procedure before retrying. Never edit a migration already applied to a shared environment. Add a new forward migration instead.

## Shutdown

SIGTERM and SIGINT stop new connections, drain Fastify, close the database pool, and flush telemetry. The process exits unsuccessfully if the configured shutdown deadline expires. Set the platform termination grace period longer than `TSKIT_SHUTDOWN_TIMEOUT_MS`.

## Telemetry

When enabled, traces and metrics are sent via OTLP/HTTP. Collector failure must not change health semantics. Logs remain structured JSON on standard output and redact authorization and cookie headers. Do not log request bodies or credentials.

## Rollback

Deploy the previous immutable image after confirming its database compatibility. Migrations are forward-only because destructive automatic downgrades are unsafe. If a schema change is incompatible, use a reviewed forward repair migration and the service-specific restoration plan.
