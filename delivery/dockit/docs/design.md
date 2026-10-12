# Design

## Guarantees

The patterns separate build tools from runtime content where compilation is required, use explicit upstream versions and digests, run as numeric non-root identities, provide application health checks, and prove operation under a read-only root filesystem with all capabilities dropped.

`dockcheck` deliberately enforces only properties visible in a Dockerfile: literal digest-pinned bases and external copy sources, a numeric non-root final identity, exec-form health and process commands, and avoidance of `ADD` for local inputs. It joins ordinary backslash continuations and bounds input before parsing. Runtime properties belong in image smoke tests because Dockerfile text alone cannot prove them.

The checker is a narrow policy gate, not a complete Dockerfile frontend. Consumers using heredocs, alternative escape directives, generated Dockerfiles, or experimental syntax should validate the rendered build with a full parser and retain image-level tests. Passing the checker does not establish provenance, vulnerability status, correct application behavior, or safe orchestration configuration.

## Tradeoffs

Digest pins make builds repeatable but also stop automatic security refreshes. Review update pull requests promptly and rebuild regularly. A health check in the image is a useful default, but orchestration platforms may override it. Numeric identity 10001 avoids name and allocation ambiguity, though consumers that mount host files must align permissions.

The examples contain minimal standard-library services so image behavior is executable. They are not application foundations. Consumers should keep their own dependency locks, tests, graceful shutdown, and observability.

## Compose boundary

The dependency file supplies isolated PostgreSQL and Redis services with readiness checks, named database storage, and loopback-only random host ports. `make compose-smoke` waits for both services, performs real SQL and Redis queries, inspects health and port bindings, and removes its project and volume. It contains a local-only database password and is not a production deployment. Consumers select services explicitly and should not expose their ports on external interfaces.
