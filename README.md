# SRE

A platform engineering suite: the service foundations, infrastructure modules, delivery tooling, and operational checks I use to take a small service from first commit to a production it can survive.

Each kit was built to stand alone, and each one still does. They live together here because they were designed against the same contract: digest-pinned images, non-root and read-only containers, separate liveness and readiness, structured logs with trace correlation, least-privilege CI, and reviewable plans before anything changes. Seeing them side by side makes that contract easier to follow.

## Kits

| Area | Kit | What it gives you |
| --- | --- | --- |
| Services | [`gokit`](services/gokit) | PostgreSQL-backed Go HTTP service foundation: validated config, JSON logs, request IDs, liveness and readiness, migrations, auth boundary. |
| | [`pykit`](services/pykit) | The same foundation in Python: typed config, Alembic migrations, JSON logs, database-backed readiness. |
| | [`tskit`](services/tskit) | The same foundation in strict TypeScript: startup validation, redacted logs, stable JSON errors, runtime body validation. |
| Infrastructure | [`tfkit`](infra/tfkit) | Terraform review gates (`tfcheck`, `tfplan`) and an identity module for names and required tags. |
| | [`awsbox`](infra/awsbox) | Terraform for one private ECS Fargate workload with ECR, IAM, logs, and an encrypted RDS PostgreSQL boundary. |
| | [`gcpbox`](infra/gcpbox) | Terraform for one private Cloud Run service with Artifact Registry and Cloud SQL using IAM database auth. |
| | [`k8kit`](infra/k8kit) | Kustomize base for a stateless HTTP workload: rollout, probes, resources, identity, disruption, and network policy. |
| Delivery | [`cikit`](delivery/cikit) | Reusable GitHub Actions workflows for Go, Python, Node.js, containers, and Terraform, plus `cicheck` to enforce their security properties. |
| | [`dockit`](delivery/dockit) | Hardened container patterns for Go, Python, and Node.js, with `dockcheck` to enforce Dockerfile structure. |
| | [`tstkit`](delivery/tstkit) | Runs a test command against a fresh, throwaway PostgreSQL container and always cleans up. |
| Security | [`secbox`](security/secbox) | Fast repository control scanner: workflow permissions, timeouts, pinned actions, and more, with SARIF output. |
| Observability | [`otel`](observability/otel) | Executable logging contract checker and a local OpenTelemetry Collector pipeline for logs, metrics, and traces. |
| Operations | [`runbk`](operations/runbk) | Creates and checks operational runbooks: deploys, incidents, migrations, restores, rollback, teardown. |
| | [`plat`](operations/plat) | Plans which kits a new repository adopts and checks that the evidence for each one is present. |

## How they fit together

```
plat: plans adoption
  ├─ services/       gokit | pykit | tskit       the application foundation
  ├─ delivery/       dockit, cikit, tstkit       image, CI, integration tests
  ├─ infra/          tfkit, awsbox | gcpbox | k8kit
  ├─ security/       secbox                      a gate on every change
  ├─ observability/  otel                        the telemetry contract
  └─ operations/     runbk                       what to do when it breaks
```

## Working in this repository

Every kit keeps its own `Makefile`, README, docs, and examples. Work from the kit's folder:

```console
cd services/gokit
make ci
```

CI lives in [`.github/workflows`](.github/workflows). Each kit has one workflow, named after it, that runs only when that kit's folder changes.

### Reusable workflows

`cikit`'s workflows are served from this repository's root:

```yaml
jobs:
  go:
    uses: 1cbyc/SRE/.github/workflows/go.yml@FULL_COMMIT_SHA
```

### Go modules

Go modules use the path `github.com/1cbyc/SRE/<area>/<kit>`, for example `github.com/1cbyc/SRE/services/gokit`.

## History

Each kit started as its own repository. Their full commit history was brought in under their folders, so `git log -- services/gokit` shows the original work.

## License

Licenses are set per kit. Check the `LICENSE` file in each folder before reusing anything. Most kits are MIT. `tfkit`, `awsbox`, and `gcpbox` use the Nsisong Source-Available License.
