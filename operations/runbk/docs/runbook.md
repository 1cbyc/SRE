# Maintaining operational runbooks

## Ownership and review

The service owner sets a review interval based on change rate and risk. Review after an incident, failed exercise, architecture change, provider change, or access-control change. A review confirms that links resolve, access still works, thresholds match service objectives, artifacts are retained, and named recovery paths have recent evidence.

## Exercises

Use an isolated disposable environment where possible. Declare the exercise boundary, expected signals, abort conditions, and observer before starting. Test restoration and rollback separately from ordinary deployment. Record discrepancies as owned work rather than editing evidence after the fact.

## Checker failures

Exit status `1` identifies incomplete content. Restore the named heading, fill it with service-specific instructions, or resolve the printed placeholder. Do not insert filler solely to pass the checker.

Exit status `2` means the checker could not establish a result. Confirm the path, file type, permissions, size, and runbook type. The tool does not follow symbolic links. Treat an incomplete CI check as a failed gate.

## During an incident

Limit production changes to the coordinated operations role. Preserve facts, decisions, actors, and UTC timestamps. If the document is unavailable, keep the same information in the designated backup communication path and reconcile it afterward. Service restoration and prevention of further harm take priority over diagnosis, while volatile evidence should be preserved when that does not delay mitigation.

## Compatibility and rollback

Review catalog changes as operational policy changes. Validate existing consumer documents before upgrading. Keep the prior binary or source revision available until validation passes. Since generated files are Markdown, rollback requires no data conversion. If a new required section is introduced, update consumer runbooks deliberately and explain the operational reason.
