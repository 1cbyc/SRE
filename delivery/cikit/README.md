# cikit

`cikit` provides reusable GitHub Actions workflows for Go, Python, and Node.js validation. It gives small service repositories one reviewable CI boundary while leaving their actual quality gates in a project-native `make ci` target.

Each workflow:

- uses a fixed Ubuntu runner and a 20-minute deadline;
- grants only read access to repository contents;
- disables persisted checkout credentials;
- pins third-party actions to complete commit identifiers;
- reads the language version from the project; and
- runs the repository's own `make ci` target.

The included `cicheck` command validates those security properties for reusable workflow files. It rejects broader triggers, write permissions, missing or unbounded job deadlines, mutable action and container references, persisted checkout credentials, and direct expression interpolation in shell scripts.

## Use a workflow

A caller must be private because this repository is private. Configure this repository's Actions access policy for private repositories owned by `1cbyc`, then pin the call to a reviewed commit:

```yaml
name: CI
on:
  pull_request:
  push:
    branches: [main]
permissions:
  contents: read
jobs:
  validate:
    uses: 1cbyc/cikit/.github/workflows/go.yml@FULL_COMMIT_SHA
```

Python callers need `.python-version`; Node.js callers need `.node-version` and `package-lock.json`; Go callers need `go.mod`. Every caller needs a `Makefile` with a `ci` target. For a project in a monorepo, pass `working-directory` with a static repository-relative path.

## Check workflows locally

```text
go run ./cmd/cicheck .github/workflows/go.yml .github/workflows/python.yml .github/workflows/node.yml
make ci
```

Exit status 1 means a workflow parsed successfully but violated the contract, or could not be read. Exit status 2 means no workflow path was supplied.

## Scope

This initial release covers language validation. It does not publish artifacts, accept secrets, deploy software, build containers, validate Terraform, or produce release evidence. Those concerns require separate permissions and failure models.

See `docs/design.md` for tradeoffs and `docs/runbook.md` for adoption and failure handling.
