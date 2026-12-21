# checkout operational runbook

Runbook type: deployment
Owner: payments
Last reviewed: 2026-09-14

All observations use UTC. The change record is the source of truth for approvals and timestamps.

## Context
Deploy the checkout API image selected in the change record to the staging environment. Record the immutable image digest, Git commit, dashboard link, and expected API behavior before starting.

## Preconditions
- A second payments maintainer approved the change record.
- The prior image digest is available and schema compatibility is documented.
- Readiness is green, no incident is active, and the five-minute request error ratio is below 0.5 percent.
- The operator can use the documented deployment identity without exporting credentials.

## Change plan
Update one staging instance through the service's reviewed deployment workflow. Wait ten minutes before expanding. Record the workflow run, start time, image digest, and instance identity.

## Verification
Confirm readiness and one test checkout with the designated test account. Compare request count, p95 latency, five-minute error ratio, database errors, and dependency spans with the ten minutes before deployment. Search structured logs by the test request ID.

## Abort criteria
Stop if readiness fails twice, the five-minute error ratio reaches 1 percent, p95 latency grows by 20 percent, a new database error appears, or required telemetry is absent. Do not expand while a signal is unexplained.

## Rollback
Select the recorded prior image digest through the same deployment workflow. Do not reverse a migration unless its reviewed recovery plan authorizes it. Repeat the full verification window and retain evidence from the rejected release.

## Evidence
Attach approval, workflow run, image digests, UTC stage times, dashboard snapshots or durable queries, test request ID, final decision, and owned follow-up items to the change record.
