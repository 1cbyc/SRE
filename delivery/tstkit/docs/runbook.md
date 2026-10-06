# Runbook

## Adopt

Build `./bin/tstkit` from a reviewed commit and invoke the existing integration
test command after `--`. Keep schema migration and fixture ownership in the
consumer. Confirm the suite reads only `TSTKIT_DATABASE_URL`, then run it twice
to expose accidental dependence on retained state.

Use the pinned default image first. An image override is appropriate for a
documented compatibility matrix, not as an unreviewed permanent default. CI
runners need a working Docker daemon, enough storage for the image, and network
access when the pinned image is not cached.

## Verify

Run `make ci`. A successful gate proves formatting, static analysis,
race-enabled unit tests, locked dependencies, a trimmed CLI build, and all
three real PostgreSQL consumers. It does not prove behavior against a managed
database service or a production migration history.

For a consuming repository, also prove one expected database rejection and one
successful migration path. Preserve the child command's output as the primary
diagnostic evidence.

## Diagnose

- Exit `2`: correct the command boundary, image value, or timeout.
- Exit `124`: inspect the child output, then increase the timeout only after
  identifying expected work. A timeout still receives a bounded cleanup pass.
- Exit `130`: the parent canceled the run. Check CI cancellation or local
  signals rather than treating it as a database failure.
- Exit `1` before child output: check Docker access, image pull access, daemon
  capacity, and container logs.
- Child exit code: run the same command through `tstkit` with focused test
  selection. The code is preserved.
- Cleanup error: inspect stopped containers and daemon health. Do not accept a
  green suite with leaked infrastructure.

The connection URL contains test credentials. Do not print it or attach the
complete child environment to CI artifacts.

## Upgrade and rollback

Review release notes for PostgreSQL and Testcontainers before changing the
default digest. Run `make ci` from a clean Docker environment and confirm all
consumer scenarios. Consumers can test a candidate with `--image` before the
default changes.

To roll back the tool, restore the previously reviewed binary or commit. To
isolate an image regression without changing the binary, pass the prior pinned
image reference through `--image`. No database data migration is needed because
each invocation owns disposable state.
