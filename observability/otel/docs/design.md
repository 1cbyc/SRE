# Design notes

## Signal contract

Resource identity is shared across logs, metrics, and traces. A service name
alone cannot distinguish versions, replicas, or environments, so the checker
requires all four identity fields. Log trace fields follow the W3C identifier
widths and are paired to prevent incomplete correlation.

The checker accepts a deliberately narrow, stable application log envelope instead of
attempting to validate every OTLP representation. SDKs and Collectors handle
wire-format translation. The command checks the service-controlled boundary
before records enter that pipeline. Its consumer interface is the documented
NDJSON fields, `otelcheck [FILE]`, standard input, and exit codes. Go packages
under `internal` are not a public library interface.

## Redaction boundary

The application should avoid collecting sensitive values. The checker rejects
known sensitive keys, sensitive key segments, and risky complete URLs. The
Collector repeats deletion for signal and resource attributes as defense in
depth. Neither layer
parses arbitrary message text, and neither should be described as proof that a
record contains no secret.

New attributes should be allowlisted by the owning service and reviewed for
cardinality, privacy, and operational value. User IDs, session IDs, request
bodies, raw SQL, and request headers are excluded by default.

## Collector topology

The example uses one OTLP receiver, a memory limiter before batching, an
attribute deletion processor, and a debug exporter. It is suitable for local
inspection and contract smoke tests. A production deployment needs an
authenticated and encrypted backend exporter, retry and queue sizing based on
failure budgets, persistent buffering where loss is unacceptable, deployment
specific resource detection, and access controls around every listening port.

No sampling policy is included. Head or tail sampling changes evidence and cost
in workload-specific ways, so it requires an explicit decision supported by
traffic and incident requirements.

The local receiver binds all container interfaces so the host can reach it, but
Compose publishes the ports only on loopback. Production receivers require
network isolation, authentication, and TLS. The local debug exporter is not a
production backend and offers no durability guarantee.
