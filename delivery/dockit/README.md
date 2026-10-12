# dockit

`dockit` provides small, executable container patterns for Go, Python, and Node.js HTTP services. It is for engineers who need consistent image boundaries without adopting a universal application framework.

Each example builds from a versioned, digest-pinned Docker Official Image, selects UID and GID 10001, exposes a real health check, and runs with a read-only root filesystem, no Linux capabilities, no privilege escalation, and a bounded process count in smoke tests. `dockcheck` enforces the essential Dockerfile structure before a build begins.

## Use a pattern

Copy the nearest `examples/<language>/Dockerfile`, then adapt its build inputs and process command. Keep the final-stage controls. Replace every digest only after reviewing the upstream change and running `make image-smoke`.

Run the fast validation suite with:

```text
make ci
```

Run all three image builds and hardened runtime checks with:

```text
make image-smoke
```

The smoke run verifies HTTP and container health, rejects a root-filesystem write, inspects the runtime controls, stops each service, restarts the same container, and waits for health again. Run the complete image and disposable-dependency acceptance path with `make acceptance`.

Start disposable local dependencies with `docker compose -f compose/dependencies.yml up --wait`. Docker assigns loopback-only host ports. Inspect them with `docker compose -f compose/dependencies.yml port postgres 5432`. Remove containers and volumes with `docker compose -f compose/dependencies.yml down --volumes` when the data is no longer needed.

`dockcheck DOCKERFILE...` remains the stable command interface. It returns 0 for clean files, 1 for findings or unreadable input, and 2 when no path is supplied. Files must be regular, no larger than 1 MiB, and use ordinary backslash continuations. The policy requires literal image digests, a literal non-zero numeric final UID:GID, exec-form health and process commands, and pinned external `COPY --from` images.

## Boundaries

This repository does not choose application frameworks, install production dependencies, publish images, provide a general Compose stack, or claim that one libc suits every workload. The Python pattern uses Debian slim for wheel compatibility. Go uses a static binary on Alpine. Node.js uses Alpine only because the example has no native add-ons.

See [docs/design.md](docs/design.md) for tradeoffs and [docs/runbook.md](docs/runbook.md) for adoption, verification, updates, and rollback.
