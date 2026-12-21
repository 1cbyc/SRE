# orders operational runbook

Runbook type: incident
Owner: commerce-platform
Last reviewed: 2026-10-16

## Current state
Open the incident record, set severity from observed customer impact, and record the next update time in UTC.

## Roles
Assign one incident commander, one operations lead, one communications lead, and one recorder in the incident record.

## Impact
Compare checkout success rate and order creation latency with the previous 30-minute baseline. Record affected regions and confirmed data risk.

## Mitigation
Use the approved deployment workflow for changes. Record the actor, expected signal, result, and reversal path before starting another change.

## Communication
Post a factual update every 30 minutes while customer impact continues. Include impact, mitigation state, and the next update time.

## Handoff
Record active changes, current signals, unresolved risks, the next decision, and named owners. The incoming commander must acknowledge the handoff.

## Closure
Require 30 minutes of normal success rate and latency, reconcile temporary changes, retain the timeline, and assign follow-up work.
