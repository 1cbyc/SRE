# Operations runbook

## Adoption

Keep existing `buildApp(config, pool)` calls unchanged, or pass a Fastify plugin as the third argument to mount application routes below `/api`. Implement `Authenticator` with the chosen identity provider and return an object containing a non-empty subject and validated scopes. The foundation rejects malformed or duplicate bearer headers before invoking that provider.

Start with one protected route and prove missing, rejected, under-scoped, and accepted credentials in tests. Keep resource ownership and other domain decisions in the route or domain service. Never log the credential or return provider failure details to callers.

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

The optional routing argument is backward compatible. To roll back authentication adoption without reverting the foundation, stop passing the consumer plugin and remove traffic to its `/api` routes. A principal or scope naming change is an API compatibility change: accept old and new values during migration, update issuers and consumers, then remove the old value after its maximum credential lifetime.
