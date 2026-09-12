# Adoption and operations

## Adopt

1. Confirm the caller repository is private.
2. Give private repositories owned by `1cbyc` access to this repository's actions and reusable workflows.
3. Make the project's `make ci` target deterministic and non-interactive.
4. Add the caller workflow and pin `cikit` to a reviewed commit.
5. Open a pull request and inspect every executed command and check result.

Do not grant caller permissions beyond `contents: read` unless a later workflow documents why it needs them. Do not pass secrets to these workflows.

## Diagnose failures

- A setup failure usually means the committed language-version file is absent or names an unavailable version.
- A cache failure should be investigated, not bypassed with an unlocked install.
- A `make ci` failure belongs to the caller repository. Run the same target locally.
- A timeout means the project gate exceeded 20 minutes. Find the slow or blocked check before considering a separately reviewed workflow.
- A workflow access error means the private-repository Actions access policy or the caller's allowed-actions policy is incomplete.

## Update pins

Review upstream release notes and the exact commit before changing an action pin. Run `make ci`, inspect the diff, and use a signed commit. Consumers remain on their existing `cikit` commit until they deliberately update it.

## Roll back

Change the caller's workflow reference back to the last reviewed `cikit` commit. No central force update or mutable tag is required.
