package runbook

const header = `# {{SERVICE}} operational runbook

Runbook type: %s
Owner: {{OWNER}}
Last reviewed: {{REVIEW_DATE}}

Use UTC timestamps. Record commands and results in the change or incident record. Never paste credentials into this document.

`

const deployment = `## Context
State the release identifier, environment, expected user effect, change record, and dashboard links.

## Preconditions
- Confirm the approver and operator are different people where policy requires it.
- Confirm current health, capacity, active incidents, backup status, and rollback artifact.
- Verify credentials through the approved access path without copying them into a terminal history.

## Change plan
Deploy to the smallest safe slice. Hold expansion until the verification window passes. Record each stage and actor.

## Verification
Check readiness, request success and latency, saturation, dependency errors, logs, traces, and one representative user flow. Compare with the pre-change baseline.

## Abort criteria
Stop expansion on health failure, sustained error or latency regression, unexpected data change, exhausted capacity, or missing telemetry. Name numeric service thresholds before execution.

## Rollback
Restore the last verified artifact and configuration. Do not roll back a schema change until its compatibility and data implications are understood. Re-run verification after rollback.

## Evidence
Link the approval, release digest, stage timestamps, observations, final decision, and any follow-up work.
`

const incident = `## Current state
Record severity, start time, affected service, incident channel, document link, and next update time at the top.

## Roles
Name the incident commander, operations lead, communications lead, and recorder. One operations lead coordinates production changes.

## Impact
Describe observed user impact, affected regions or tenants, data risk, and the evidence supporting the assessment. Separate facts from hypotheses.

## Mitigation
Prioritize limiting harm and restoring service. Timestamp each action, actor, expected result, actual result, and reversal path. Preserve relevant evidence.

## Communication
Publish scoped factual updates at the stated interval. Include impact, mitigation status, and next update time. Avoid unsupported recovery estimates.

## Handoff
The outgoing commander states current impact, actions in flight, risks, next decision, and owners. The incoming commander explicitly accepts the role.

## Closure
Confirm stable service signals, reconcile temporary changes, retain the timeline, assign follow-up owners, and schedule a review when required.
`

const migration = `## Context
Record migration identifier, schema versions, environment, expected duration, locking behavior, and compatibility window.

## Preconditions
Confirm application compatibility, tested duration, available capacity, monitoring, approver, and a quiet period appropriate to the workload.

## Backup
Record the recovery point, retention, encryption, restore location, and the last successful restore exercise. A backup without restore evidence is not a rollback plan.

## Execution
Use the reviewed migration entry point. Record start time, progress checkpoints, lock or replication impact, and operator. Do not improvise destructive statements.

## Verification
Verify schema state, application reads and writes, row or object counts, constraints, replication health, error rate, and a representative workflow.

## Abort criteria
Pause on exceeded duration, blocking, replication lag, integrity mismatch, elevated errors, or loss of observability. Define thresholds before starting.

## Recovery
Prefer a compatible application rollback when data has changed. State whether reversal, roll-forward repair, or point-in-time restore applies and who authorizes it.
`

const restore = `## Context
State the recovery objective, affected data, isolation boundary, incident or exercise record, and allowed service impact.

## Authorization
Name the operator and approver. Confirm access is time-bound and the destination cannot overwrite the source unexpectedly.

## Recovery point
Select a backup and timestamp that meet the recovery objective. Verify identity, integrity metadata, encryption access, retention, and source environment.

## Restore
Restore into an isolated destination first. Record tool version, parameters excluding secrets, timestamps, warnings, and resulting identifiers.

## Integrity checks
Verify checksums where available, schema, constraints, representative records, counts, application reads, and the documented business invariants.

## Service return
Plan the cutover, write fencing, client reconnection, monitoring window, and reversal path. Obtain approval before replacing a serving data source.

## Evidence
Retain recovery point identity, logs with secrets removed, validation results, achieved recovery time and point, decisions, and follow-up work.
`

const rollback = `## Trigger
Record the failed signal, affected users, release or configuration identifier, start time, and the threshold that authorized rollback.

## Authority
Name the decision maker and operator. Declare any concurrent incident and pause unrelated production changes.

## Preserve evidence
Capture relevant logs, traces, metrics, configuration diff, artifact digest, and timestamps before volatile evidence disappears. Do not delay urgent mitigation.

## Rollback
Use the reviewed deployment mechanism to select the last verified artifact and compatible configuration. Record each action and result.

## Verification
Confirm readiness, errors, latency, saturation, dependency health, data integrity, and a representative user flow against the pre-change baseline.

## Escalation
Stop and escalate if rollback fails, compatibility is uncertain, data changed irreversibly, or health does not recover within the declared window.

## Follow-up
Reconcile temporary controls, retain evidence, notify stakeholders, prevent automatic redeployment of the rejected artifact, and assign investigation work.
`

const cost = `## Scope
Record account or project, environment, currency, review period, owners, budget, and approved forecast.

## Inputs
Use billing exports, service usage, committed-spend coverage, unit demand, tags or labels, and the previous comparable period. Record data freshness.

## Review
Compare actual cost with budget, forecast, demand, and prior periods. Inspect idle capacity, storage growth, egress, logs, backups, and expiring commitments.

## Anomalies
For each material variance, record amount, first occurrence, affected resource, likely cause, confidence, and whether security or reliability may be involved.

## Actions
Assign an owner, due date, expected tradeoff, verification method, and rollback for every accepted change. Do not trade away resilience without explicit approval.

## Approvals
Record accepted exceptions, budget changes, deletion decisions, and approval links. Separate estimates from billed amounts.

## Evidence
Retain queries or report links, comparison dates, decisions, completed actions, and the next review date without exporting sensitive billing data.
`

const teardown = `## Scope
List the exact environment, owning system, resource identifiers, dependencies, shared boundaries, data classification, and reason for removal.

## Authorization
Record owner, approver, change window, retention obligations, and confirmation that the target is not production or shared unexpectedly.

## Inventory
Capture provider inventory, state backend, DNS, identities, secrets, certificates, data stores, backups, observability, queues, and external integrations.

## Preservation
Export required records, verify backup integrity and retention, preserve audit evidence, and transfer anything still needed. Never store credentials in the evidence.

## Destruction
Disable traffic and writers first. Remove resources in reviewed dependency order using the owning infrastructure workflow. Require a fresh confirmation for destructive commands.

## Verification
Confirm resources, access paths, credentials, DNS records, schedules, alerts, and billable dependencies are absent. Check that shared and retained resources still work.

## Evidence
Retain approvals, before and after inventory, workflow results, backup locations, exceptions, cost follow-up, and completion time.
`
