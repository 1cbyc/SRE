# Runbook

## Triage a finding

Run the same pinned secbox revision locally with text output. Confirm the reported file and line still exist. Repair the unsafe source, then rerun the complete repository scan.

For an action reference, resolve the intended upstream release to its reviewed full commit SHA. Disable persisted checkout credentials unless a later step has a reviewed push requirement. Give each job a realistic timeout. Replace `write-all` with explicit grants. For event data in a run step, pass the value through `env` and quote its use in the invoked program. For container findings, pin every base digest and declare the final runtime user explicitly.

Treat a content credential finding as a possible exposure. Do not paste the value into logs or tickets. Identify its provider, revoke or rotate it, inspect relevant access records, and remove it from the current tree. History cleanup is a separate coordinated step.

Use an `ignore` entry only when the file is intentionally safe and the named rule cannot express that distinction. Keep the pattern exact. Record the reason in the change review. Do not exclude a whole source tree to clear one finding.

## Diagnose scan failure

Exit status `2` indicates an operational or configuration failure. Check the error on standard error, confirm the root is readable, validate `.secbox.json`, and confirm the output path is writable. Unknown configuration fields and rule names are rejected intentionally.

If a new scanner revision adds findings, compare its rule changes with the pinned prior revision. Fix valid findings first. A temporary narrow exception is acceptable only with an owner and removal condition. Version 1.1 can be rolled out in report-only CI by allowing exit status `1` temporarily; exit status `2` must remain a hard failure because it means the scan did not complete.

## Roll back an adoption

Revert the consumer workflow change and configuration together, or pin the previously reviewed secbox revision. Do not weaken repository permissions or switch action references back to movable tags. Keep local scanning available while diagnosing a CI-only problem.

Before rollback, preserve the JSON or SARIF report and the scanner revision. After rollback, run the prior revision against the same checkout to distinguish a rule change from a repository change.

## Security response

If a finding reveals committed credentials or a private key, treat repository removal as insufficient. Revoke or rotate the credential, inspect access logs where available, remove the material from current content, and follow the hosting provider's history-removal procedure. Coordinate history rewriting because it changes commit identities for every consumer.
