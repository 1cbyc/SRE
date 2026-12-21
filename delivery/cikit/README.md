# cikit

`cikit` provides reusable GitHub Actions workflows for Go, Python, Node.js, container, and Terraform validation. It gives small repositories one reviewable CI boundary while leaving their actual quality gates in project-native Make targets.

Each workflow:

- uses a fixed Ubuntu runner and a 20-minute deadline;
- grants only read access to repository contents;
- disables persisted checkout credentials;
- pins third-party actions to complete commit identifiers;
- reads each tool version from a committed file or required input; and
- runs a fixed project-native Make target.

Language workflows run `make ci`. The container workflow runs `make container-ci` after installing Buildx. The Terraform workflow installs the caller's exact requested Terraform version and runs `make terraform-ci`. None of the workflows accept secrets, upload artifacts, publish, plan against a remote backend, or deploy.

The included `cicheck` command validates those security properties for reusable workflow files. It rejects broader triggers, write permissions, unsafe runners and job capabilities, missing or unbounded job deadlines, mutable action and container references, persisted checkout credentials, direct expression interpolation in shell scripts, ambiguous YAML, links, and oversized files.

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
    uses: 1cbyc/SRE/.github/workflows/go.yml@FULL_COMMIT_SHA
```

Python callers need `.python-version`; Node.js callers need `.node-version` and `package-lock.json`; Go callers need `go.mod`. These callers need a `Makefile` with a `ci` target. Container callers provide `container-ci`; Terraform callers provide `terraform-ci` and must pass an exact `terraform-version`. For a project in a monorepo, pass `working-directory` with a static repository-relative path.

```yaml
jobs:
  terraform:
    uses: 1cbyc/SRE/.github/workflows/terraform.yml@FULL_COMMIT_SHA
    with:
      terraform-version: 1.16.2
```

The executable examples in `examples/` prove a non-root, read-only container smoke test and backend-free Terraform initialization and validation. The repository's own CI consumes both reusable workflows.

## Check workflows locally

```text
go run ./cmd/cicheck ../../.github/workflows/go.yml ../../.github/workflows/python.yml ../../.github/workflows/node.yml ../../.github/workflows/container.yml ../../.github/workflows/terraform.yml
make ci
make container-ci
make terraform-ci
```

Exit status 1 means a workflow parsed successfully but violated the contract, or could not be read. Exit status 2 means no workflow path was supplied.

## Scope

This release covers validation only. It does not publish images or packages, accept secrets, deploy software, run Terraform plan or apply, attest artifacts, or create releases. Those concerns require separate permissions and failure models.

See `docs/design.md` for tradeoffs and `docs/runbook.md` for adoption and failure handling.
