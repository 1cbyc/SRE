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

When `check` reports catalog drift, preview the exact immutable reference changes:

```text
go run ./cmd/plat update -dir ../billing
```

Inspect the listed upstream commits and their compatibility guidance. Apply only the manifest change when it is acceptable, then adopt and validate the selected asset changes:

```text
go run ./cmd/plat update -write -dir ../billing
go run ./cmd/plat check -dir ../billing
```

`update` accepts only schema 1 manifests with the exact selected asset names and repository URLs. Preview mode never writes. Write mode replaces only `platform.json`, preserves its permission bits, and leaves application files untouched.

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

Schema version 1 is the stable consumer interface. The existing `plan`, `init`, and `check` commands and their exit behavior remain compatible. Unknown fields, unknown capabilities, duplicate capabilities, unsupported schemas, malformed references, and catalog drift fail closed. Review a manifest update like a dependency update. To roll back, restore the previous manifest and adopted project files together, then use the earlier `plat` commit to check that catalog generation. Rerun the full project gates after either direction.

`plat` writes metadata only. Removing it does not reverse copied code or infrastructure changes. Use the selected asset's own adoption and rollback guidance for those changes.

## Development

```text
make ci
```

The command uses the Go standard library and makes no network calls.
