# Adoption and operations

## Adopt

1. Copy one language pattern and its `.dockerignore` rules.
2. Replace the example process with the application build and locked dependencies.
3. Preserve digest pins, numeric non-root identity, health behavior, and exec-form entrypoint.
4. Build and run with the same hardening flags used by `make image-smoke`.
5. Verify health, shutdown, writable paths, outbound certificates, and application-specific migrations before rollout.
6. Record the adopted base tag and digest so updates and rollback remain reviewable.

## Update base images

Resolve the intended tag to its new multi-platform digest. Review the upstream image change, update tag and digest together, then run `make ci` and `make image-smoke`. Scan the resulting application image with the organization's supported scanner. A scanner result is time-sensitive and does not replace later rebuilds.

For Compose dependencies, read the official image upgrade notes before changing a major version or data mount. PostgreSQL 18 stores data beneath a major-version directory and the supplied volume therefore mounts at `/var/lib/postgresql`. Do not point an existing PostgreSQL 17 data volume at this pattern. Export or back up the old database, rehearse the documented major-version upgrade, and prove restoration before replacing it.

## Failure diagnosis

If a read-only container fails, inspect its logs and identify the exact mutable path. Prefer a bounded temporary filesystem or persistent volume at that path over making the whole root writable. If health fails, inspect `.State.Health.Log`, run the health command inside the container, and verify it has no external dependency unless readiness semantics are intentional. If restart health fails, confirm the application handles the configured stop signal and does not depend on startup-only writable state. If a native Python or Node.js package fails on Alpine, use a compatible slim Debian runtime rather than adding an unreviewed compatibility layer.

## Rollback

Retain the previously validated image digest. Roll back the deployment reference, not the mutable tag, and repeat health and application smoke checks. Base image rollback does not roll back database changes. Handle those through the application's migration procedure. For a failed Compose dependency update, stop the new project and restore the prior file and its compatible volume backup. Never attach a newer-format data volume to an older database image as a rollback shortcut.
