# plat

`plat` creates a reviewable adoption manifest for the reusable engineering assets maintained by `1cbyc`, then checks that a repository contains the evidence it selected. It does not fetch, execute, or silently copy upstream code.

## Intended use

Use `plan` before creating files:

```text
go run ./cmd/plat plan -name billing -stack go -capabilities api,containers,database,observability,operations,security
```

Create `platform.json` and `PLATFORM.md` only after reviewing that plan:

```text
go run ./cmd/plat init -name billing -stack go -capabilities api,containers,database,observability,operations,security -dir ../billing
```

`init` uses exclusive file creation and rolls back files it created if any target already exists. It never overwrites project content. The manifest pins immutable source commits and exposes every selected upstream repository.

After adopting and reviewing the relevant files, check the repository:

```text
go run ./cmd/plat check -dir ../billing
```

The check validates the manifest strictly, rejects changed catalog references, and requires concrete evidence for each selected capability. Evidence is intentionally structural. It cannot prove that a workflow passes, a runbook is correct, or a service is secure.

## Capability evidence

| Capability | Required evidence |
| --- | --- |
| API | `openapi.yaml` or `openapi.yml` |
| Containers | non-empty `Dockerfile` |
| Database | `migrations/` |
| Observability | non-empty `docs/observability.md` |
| Operations | non-empty `RUNBOOK.md` or `docs/runbook.md` |
| Security | non-empty `SECURITY.md` |

Every selection also requires `.github/workflows/` and `PLATFORM.md`. Go selects `gokit`, Python selects `pykit`, and TypeScript selects `tskit`; all stacks select `cikit`.

## Compatibility and rollback

Schema version 1 is the stable consumer interface. Unknown fields, unknown capabilities, duplicate capabilities, unsupported schemas, and catalog drift fail closed. Review a manifest change like a dependency update. To roll back, restore the previous manifest and adopted project files together, then rerun the full project gates and `plat check`.

`plat` writes metadata only. Removing it does not reverse copied code or infrastructure changes. Use the selected asset's own adoption and rollback guidance for those changes.

## Development

```text
make check test build acceptance
```

The command uses the Go standard library and makes no network calls.
