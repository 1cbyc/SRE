# tstkit

`tstkit` runs a test command with a fresh PostgreSQL database. It owns the
container lifecycle, waits for PostgreSQL to accept connections, passes the
connection URL through `TSTKIT_DATABASE_URL`, preserves the command's exit
status, and removes the container after success, failure, timeout, or a signal.

This is useful for integration and contract suites that must exercise a real
database but should remain ordinary commands in Go, Python, Node.js, or another
runtime.

## Requirements

- Go 1.26 or newer to build the CLI
- Docker with permission to start and remove containers
- The runtime and locked dependencies required by the child test command

Build and run a suite:

```text
make build
./bin/tstkit -- go test ./integration/...
./bin/tstkit --timeout 5m -- uv run pytest tests/integration
./bin/tstkit -- npm run integration
```

The separator is required. Options before it configure `tstkit`; everything
after it is executed without a shell. The default deadline is two minutes and
the accepted range is greater than zero through 30 minutes. The default image
is PostgreSQL 18.6 on Alpine 3.24, pinned to its multi-platform image digest;
`--image` permits a deliberate override.

The child process must read `TSTKIT_DATABASE_URL`. The value replaces any
inherited value of the same name and must not be logged. Each invocation gets a
new database container, so tests cannot accidentally depend on an earlier run.
Exit code `2` means the CLI arguments were invalid, `124` means the configured
deadline expired, and `130` means the run was canceled. Other nonzero child
exit codes pass through unchanged.

## Validation

```text
make ci
```

`make examples` starts three separate disposable databases. The Go consumer
proves migration and transaction rollback, Python proves a check constraint
and recovery from a rejected write, and strict TypeScript proves a JSONB outbox
transaction. It requires Docker.
Unit tests use fakes only at the lifecycle boundary and cover configuration,
environment replacement, startup and URL failures, child exit propagation,
real process deadline handling, cancellation, and cleanup failures.

See [docs/design.md](docs/design.md) for tradeoffs and extension guidance, and
[docs/runbook.md](docs/runbook.md) for adoption, diagnosis, and rollback.

## Security boundary

The database password is local test data, not a production secret. PostgreSQL
is published on a random host port by Testcontainers. The CLI does not print
the connection URL. A child command is trusted code supplied by the caller and
inherits the caller's environment plus the test URL.

The pinned default makes test runs repeatable. It also means security updates
are deliberate dependency changes that must pass `make ci`; they are not
silently inherited from a mutable tag.

## License

MIT
