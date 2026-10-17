# Maintenance runbook

## Catalog update

1. Confirm the upstream repository is private and the proposed commit has a valid GitHub signature.
2. Inspect its consumer interface, compatibility notes, and validation evidence.
3. Update only the matching catalog commit and add or update a migration regression test.
4. Run `make ci`, including the old-consumer update acceptance path.
5. Review the diff and document any consumer action in the commit.

## Consumer check failure

Treat a changed reference as unreviewed dependency drift. Run `plat update` without `-write`, inspect every listed upstream commit and its compatibility notes, then use `plat update -write` only when the change is acceptable. Run the consumer's complete gates after adopting upstream changes. For missing evidence, either adopt the capability completely or remove it deliberately from the manifest. Never add an empty evidence file merely to pass the check.

## Rollback

Restore the last reviewed catalog and manifest commits together, then run the corresponding earlier `plat` version and the consumer's complete gate. `update` changes only `platform.json`; it does not change adopted files or external systems, so application rollback remains explicit.
