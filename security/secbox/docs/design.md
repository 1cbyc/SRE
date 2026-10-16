# Design

## Problem and boundary

Repository security controls often exist as review guidance but are not checked until a remote workflow runs. secbox turns a small set of high-signal policies into one deterministic executable. It favors findings that identify a file, line, and direct repair.

The command reads a repository tree, applies built-in rules, sorts findings, renders one selected format, and exits. It makes no network requests. Symbolic links are not followed. Large and binary files are outside the source-policy boundary. Workflow structure is decoded with `go.yaml.in/yaml/v3`; this is the only non-standard-library runtime dependency.

## Rule decisions

`actions/permissions` requires a workflow-level declaration. Job-level permissions cannot substitute because another job could silently inherit broader defaults. An empty mapping and `read-all` are accepted; policy review can require narrower job grants where needed. `actions/write-all` rejects the broad write preset while allowing explicit grants required by release or deployment jobs.

`actions/unpinned-use` accepts local actions and Docker action references, then requires external actions and reusable workflows to end in a full commit SHA. A comment with a release tag can preserve upgrade context.

`actions/checkout-credentials` requires every checkout step to opt out of persisted credentials. A workflow that intentionally pushes can use a narrow rule exception after documenting its token boundary. `actions/job-timeout` requires each ordinary job to define `timeout-minutes`; secbox does not select the limit because suitable build and integration durations differ. Reusable-workflow caller jobs are exempt because GitHub does not allow `timeout-minutes` on them.

`actions/untrusted-interpolation` rejects direct `github.event` expressions inside a `run` value or block. Event values should enter through an environment variable and be handled as data. The rule does not attempt full YAML data-flow analysis.

`docker/mutable-base` requires a digest on each `FROM` instruction. `docker/nonroot-user` evaluates the last stage because that stage defines the shipped runtime user. It does not prove that numeric identity, filesystem permissions, capabilities, or runtime flags are safe.

The repository filename rules prevent committed shell scripts and common credential-bearing files. Content checks identify exact private-key markers and high-confidence AWS access-key and GitHub token shapes. Messages omit matched values. This narrow offline check does not replace provider-aware secret scanning, entropy analysis, revocation, or Git history inspection.

## Configuration and compatibility

The command-line flags, exit statuses, JSON finding fields, SARIF rule identifiers, and `.secbox.json` fields form the version 1 consumer interface. New rules may add findings in a minor release. Renaming rules, changing field meaning, or removing accepted configuration requires a major release.

Configuration decoding is strict. A typo fails with exit status `2` instead of silently disabling a control. Rule exceptions remain visible by rule and path. Broad generated or vendored trees belong in `exclude` only when scanning their source is not useful. Version 1.1 adds rules but does not remove or rename version 1 fields, flags, formats, or statuses. Consumers upgrading from 1.0 should first run text output, review new findings, and use exact rule-scoped exceptions only where the behavior is intentional.

## Non-goals

secbox is not a general secret detector, dependency scanner, container analyzer, Terraform policy engine, signing service, or GitHub settings manager. It does not mutate repositories, upload results, fetch advisory data, or make release decisions.
