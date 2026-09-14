# runbk

`runbk` creates and checks concise operational runbooks. It gives an operator a reviewed starting point while keeping service-specific commands, thresholds, links, and approvals visible.

The catalog covers deployment verification, incidents, migrations, backup restoration, rollback, cost review, and safe teardown. The CLI is a single dependency-free Go binary.

## Quick start

```console
go build -o runbk ./cmd/runbk
./runbk list
./runbk new incident --service checkout --owner payments --review-date 2026-12-01 --out incident.md
./runbk check incident.md
```

`new` requires all metadata, writes a new file with mode `0600`, and refuses to overwrite a file. `check` returns `0` for a valid document, `1` for content findings, and `2` when validation could not complete. It rejects symbolic links and inputs larger than 1 MiB. A valid file has a known type, owner and review metadata, every required section with content, and no unresolved `{{FIELD}}` placeholders.

Run `make check test acceptance` before adopting a change. The acceptance target creates and checks a deployment runbook through the built binary.

## Adoption

Copy the generated Markdown file into the service repository, then replace general guidance with exact commands, observable thresholds, access paths, and links. Review it with the people who will execute and approve it. Exercise risky recovery paths against an isolated disposable environment before relying on them.

Add `runbk check docs/runbooks/*.md` to the repository's normal validation. Pin a reviewed source commit if another repository builds this tool. Existing runbooks remain plain Markdown and do not depend on the CLI at execution time.

## Design boundaries

The templates emphasize authorization, evidence, abort conditions, verification, and recovery. They deliberately do not embed provider commands because an inaccurate generic command is dangerous. The checker validates structure, not operational truth. It cannot prove that a command is safe, a backup is restorable, an approver is authorized, or a threshold is appropriate.

The file format is the stable interface: metadata labels and second-level headings identify required content. New optional prose is compatible. Removing or renaming required headings is not. To roll back a tool update, use the prior binary; generated Markdown remains readable and editable.

See [docs/runbook.md](docs/runbook.md) for maintenance and failure handling.
