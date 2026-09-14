# Maintenance runbook

## Catalog update

1. Confirm the upstream repository is private and the proposed commit has a valid GitHub signature.
2. Inspect its consumer interface, compatibility notes, and validation evidence.
3. Update only the matching catalog commit and add or update a regression test.
4. Run `make check test build acceptance`.
5. Review the diff and document any consumer action in the commit.

## Consumer check failure

Treat a changed reference as unreviewed dependency drift. Compare the manifest with the embedded catalog and inspect repository history before editing it. For missing evidence, either adopt the capability completely or remove it deliberately from the manifest. Never add an empty evidence file merely to pass the check.

## Rollback

Restore the last reviewed catalog and manifest commits. Rerun the complete gate. The CLI does not change adopted files or external systems, so no runtime rollback is performed by `plat`.
