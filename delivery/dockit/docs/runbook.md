# Adoption and operations

## Adopt

1. Copy one language pattern and its `.dockerignore` rules.
2. Replace the example process with the application build and locked dependencies.
3. Preserve digest pins, numeric non-root identity, health behavior, and exec-form entrypoint.
4. Build and run with the same hardening flags used by `make image-smoke`.
5. Verify health, shutdown, writable paths, outbound certificates, and application-specific migrations before rollout.

## Update base images

Resolve the intended tag to its new multi-platform digest. Review the upstream image change, update tag and digest together, then run `make ci` and `make image-smoke`. Scan the resulting application image with the organization's supported scanner. A scanner result is time-sensitive and does not replace later rebuilds.

## Failure diagnosis

If a read-only container fails, inspect its logs and identify the exact mutable path. Prefer a bounded temporary filesystem or persistent volume at that path over making the whole root writable. If health fails, run the health command inside the container and verify it has no external dependency unless readiness semantics are intentional. If a native Python or Node.js package fails on Alpine, use a compatible slim Debian runtime rather than adding an unreviewed compatibility layer.

## Rollback

Retain the previously validated image digest. Roll back the deployment reference, not the mutable tag, and repeat health and application smoke checks. Base image rollback does not roll back database changes. Handle those through the application's migration procedure.
