# Design

## Problem and users

Service engineers need integration tests that exercise PostgreSQL behavior,
including SQL syntax, transactions, constraints, and driver behavior. A mock
cannot establish those properties. Repeating container lifecycle code in each
language also creates inconsistent timeouts and cleanup behavior.

## Scope

The first release provides one process boundary:

1. Parse a bounded image and deadline configuration.
2. Start one PostgreSQL container with a module-level readiness strategy.
3. Resolve its random host port and inject a connection URL.
4. Run one command directly, without shell expansion.
5. Return the command's exit code and stop the container.

The examples are executable evidence for Go, Python, and Node.js. They are not
application templates.

## Decisions

The CLI owns one container per invocation. This costs startup time but gives
strong isolation and makes ownership unambiguous. Parallel invocations remain
safe because Docker assigns host ports.

The child owns schema creation, migrations, fixtures, and assertions. Keeping
those application concerns outside this tool makes failures visible and avoids
a migration abstraction that would fit only one stack.

The URL is passed in an environment variable because database libraries across
the supported runtimes understand PostgreSQL URLs. It is never written to
standard output by the CLI. Test output remains attached to the caller's
terminal or CI log.

The child runs without a shell. Arguments are preserved exactly, and shell
expansion or pipelines occur only if a caller explicitly invokes a shell.

Cleanup uses a fresh 30-second context after the run context is canceled. This
allows removal after a timeout while keeping teardown bounded. A cleanup error
changes a successful run into failure because leaked infrastructure is a test
failure. A prior child failure keeps its exit code while the cleanup error is
still returned for diagnosis.

## Non-goals

This release does not manage production databases, reuse database state, run
application migrations, coordinate multiple dependencies, hide Docker, or
publish packages. Redis and queue patterns should be added only when their
lifecycle and failure behavior have focused tests.

## Extension points

`Provisioner`, `Database`, and `Process` are narrow internal boundaries used to
test failure behavior deterministically. New dependency types should expose a
distinct command and environment contract rather than overloading the
PostgreSQL URL.
