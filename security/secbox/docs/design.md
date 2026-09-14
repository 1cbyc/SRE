# Design

## Problem and boundary

Repository security controls often exist as review guidance but are not checked until a remote workflow runs. secbox turns a small set of high-signal policies into one deterministic executable. It favors findings that identify a file, line, and direct repair.

The command reads a repository tree, applies built-in rules, sorts findings, renders one selected format, and exits. It has no runtime dependencies and makes no network requests. Symbolic links are not followed. Large and binary files are outside the source-policy boundary.

## Rule decisions

`actions/permissions` requires a workflow-level declaration. Job-level permissions cannot substitute because another job could silently inherit broader defaults. An empty mapping and `read-all` are accepted; policy review can require narrower job grants where needed.

`actions/unpinned-use` accepts local actions and Docker action references, then requires other references to end in a full commit SHA. A comment with a release tag can preserve upgrade context.

`actions/untrusted-interpolation` rejects direct `github.event` expressions inside a `run` value or block. Event values should enter through an environment variable and be handled as data. The rule does not attempt full YAML data-flow analysis.

`docker/mutable-base` requires a digest on each `FROM` instruction. `docker/nonroot-user` evaluates the last stage because that stage defines the shipped runtime user. It does not prove that numeric identity, filesystem permissions, capabilities, or runtime flags are safe.

The repository filename rules prevent committed shell scripts and common credential-bearing files. They inspect the working tree rather than Git history and are not content-based secret detection.

## Configuration and compatibility

The command-line flags, exit statuses, JSON finding fields, SARIF rule identifiers, and `.secbox.json` fields form the version 1 consumer interface. New rules may add findings in a minor release. Renaming rules, changing field meaning, or removing accepted configuration requires a major release.

Configuration decoding is strict. A typo fails with exit status `2` instead of silently disabling a control. Rule exceptions remain visible by rule and path. Broad generated or vendored trees belong in `exclude` only when scanning their source is not useful.

## Non-goals

secbox is not a general YAML parser, secret detector, dependency scanner, container analyzer, Terraform policy engine, signing service, or GitHub settings manager. It does not mutate repositories, upload results, fetch advisory data, or make release decisions.
