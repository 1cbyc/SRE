# otel

`otel` makes a small observability contract executable. It checks structured
application logs before they reach a backend and provides a local
OpenTelemetry Collector pipeline for inspecting logs, metrics, and traces.

The intended user is a service engineer who needs consistent resource identity,
trace correlation, and redaction without adopting a vendor-specific SDK wrapper.

## Contract

Each newline-delimited JSON log must contain:

- an RFC3339 `timestamp`, one of four normalized `severity` values, and a
  non-empty `message`;
- `service.name`, `service.version`, `service.instance.id`, and
  `deployment.environment.name` in `resource`;
- both `trace_id` and `span_id`, or neither, using lowercase non-zero W3C
  hexadecimal identifiers;
- no known credential, session, personal identifier, or database connection
  keys in resource or record attributes.

Attribute counts, keys, string values, and complete URLs are bounded. Complete
URLs with user information or query strings are rejected because they commonly
carry credentials and personal data. This is a guardrail, not a general secret
scanner. Producers must still allowlist attributes and avoid putting sensitive
values in messages.

Sensitive key segments are rejected, so names such as `auth.token`,
`app_secret`, and `database-password` cannot bypass the exact-key rules.
Resource attributes are bounded separately. JSON numbers remain numbers without
being rounded through a floating-point representation.

## Use

```console
$ go build -o bin/otelcheck ./cmd/otelcheck
$ bin/otelcheck testdata/valid.ndjson
validated 2 record(s)
```

The executable consumer example emits one correlated request record and checks
it through the public command interface:

```console
$ make consumer
validated 1 record(s)
```

Input defaults to standard input. Invalid input exits 1. File and argument
errors exit 2. Validation stops at the first invalid record and reports its
line number. A line is limited to 256 KiB.

Run the local pipeline:

```console
$ make smoke
$ docker compose logs collector
```

OTLP/gRPC, OTLP/HTTP, and Collector health ports are published only on host
loopback. The example exporter writes detailed telemetry to Collector output.
Do not use the debug exporter for production volume or sensitive workloads.
`make smoke` runs the Collector as the invoking non-root UID and GID, including
on hosts that create checkout files with restrictive permissions.

## Validation

```console
$ make ci
$ go mod verify
```

See [the design notes](docs/design.md) for tradeoffs and extension boundaries,
and [the runbook](docs/runbook.md) for adoption, diagnosis, upgrades, and
rollback.
