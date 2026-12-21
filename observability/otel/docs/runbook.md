# Runbook

## Adopt the contract

1. Map the service logger to the NDJSON fields documented in the README.
2. Set stable `service.name` and `service.version` values. Generate a distinct
   `service.instance.id` for each running instance and use a recognized
   deployment environment where it fits.
3. Pipe representative records through `otelcheck` in a test. Include one
   traced request and one expected rejection for a sensitive attribute.
4. Run `make consumer` and `make smoke` before adapting the Collector config.
5. Replace the debug exporter with an authenticated, encrypted backend exporter
   and size its queue from an explicit loss and outage budget.

Do not send production telemetry to the example debug exporter. Do not expose
the example receiver ports beyond loopback.

## Diagnose a rejected record

`otelcheck` reports the first rejected record and its non-blank line number.
Exit 1 means the telemetry contract failed. Exit 2 means arguments or the input
file failed. Correct the producer rather than dropping the validation rule.

For a redaction failure, stop forwarding the affected telemetry, remove the
field at its source, rotate any exposed credential, and check downstream
retention. Collector deletion is defense in depth and does not make collection
of secrets safe.

## Upgrade the Collector

Review upstream breaking changes, resolve the multi-platform image digest, and
update the digest in both `compose.yaml` and `Makefile`. Run `make ci`. Confirm
that all three signal markers and the service identity remain visible while
both record and resource secret markers remain absent. Production rollout must
use a canary and watch rejected, dropped, and queued telemetry.

## Roll back

Restore the previous reviewed config and image digest, then rerun `make
collector-validate smoke`. The application log contract is independent of the
Collector image, so do not roll back producer validation to recover a Collector
failure. If an upstream backend is unavailable, follow the deployment's stated
buffer and loss policy instead of enabling the debug exporter.
