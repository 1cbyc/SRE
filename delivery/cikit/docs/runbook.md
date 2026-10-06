# Adoption and operations

## Adopt

1. Confirm the caller repository is private.
2. Give private repositories owned by `1cbyc` access to this repository's actions and reusable workflows.
3. Make the required `make ci`, `make container-ci`, or `make terraform-ci` target deterministic and non-interactive.
4. Add the caller workflow and pin `cikit` to a reviewed commit.
5. Open a pull request and inspect every executed command and check result.

Do not grant caller permissions beyond `contents: read` unless a later workflow documents why it needs them. Do not pass secrets to these workflows.

## Diagnose failures

- A setup failure usually means the committed language-version file is absent or names an unavailable version.
- A cache failure should be investigated, not bypassed with an unlocked install.
- A `make ci` failure belongs to the caller repository. Run the same target locally.
- A timeout means the project gate exceeded 20 minutes. Find the slow or blocked check before considering a separately reviewed workflow.
- A workflow access error means the private-repository Actions access policy or the caller's allowed-actions policy is incomplete.
- A container failure should be reproduced with `make container-ci`; inspect the built image configuration and runtime restrictions before changing the shared workflow.
- A Terraform setup failure usually means the caller requested an unavailable version. Validation must remain backend-free and must not require provider credentials.

## Upgrade a consumer

1. Review the commits between the current and proposed `cikit` pins.
2. Confirm the workflow filename, inputs, and Make target remain compatible.
3. Run the project target locally with the same tool version.
4. Update the full commit pin in a pull request and inspect the complete run.
5. Keep the previous passing pin available until the new run is accepted.

## Update pins

Review upstream release notes and the exact commit before changing an action pin. Run `make ci`, inspect the diff, and use a signed commit. Consumers remain on their existing `cikit` commit until they deliberately update it.

## Roll back

Change the caller's workflow reference back to the last reviewed `cikit` commit. If a tool version changed in the same pull request, revert that change as well. Re-run the caller target and GitHub workflow. No central force update or mutable tag is required.

## Incident boundary

Disable or remove only the affected caller job if an upstream action or runner incident makes validation unsafe. Do not replace full commit pins with branches or tags, grant write permissions, pass credentials, or bypass the project target. Restore the job after reviewing a fixed upstream commit and a passing local target.
