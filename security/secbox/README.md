# secbox

`secbox` checks repository controls that are easy to weaken during ordinary changes. It is intended for maintainers who want a fast local gate and a reviewable CI check before running broader security tools.

The scanner currently checks:

- GitHub Actions workflows declare top-level permissions
- workflows do not grant `write-all`, and every job has a timeout
- external actions and reusable workflows use a full 40-character commit SHA
- checkout steps set `persist-credentials: false`
- `run` steps do not interpolate `github.event` values directly
- Docker base images use a SHA-256 digest
- the final Docker stage declares a non-root user
- shell script files are absent
- common environment and private-key file names are absent
- high-confidence AWS and GitHub credential formats and private-key markers are absent from text content

These checks are deliberately narrow. They do not replace dependency review, secret scanning, static analysis, image scanning, infrastructure policy, provenance, or release signing.

## Use

Go 1.27 or later is required.

```text
go run ./cmd/secbox -root .
go run ./cmd/secbox -root . -format json
go run ./cmd/secbox -root . -format sarif -output secbox.sarif
```

Exit status `0` means no findings, `1` means policy findings exist, and `2` means the scan could not complete. Findings are sorted by path, line, and rule so repeated runs are stable.

Copy `.secbox.json` into a consumer repository when exclusions are necessary:

```json
{
  "exclude": ["third_party/**"],
  "ignore": {
    "repo/sensitive-file": ["examples/.env.example"]
  }
}
```

`exclude` skips matching paths for every rule. `ignore` is safer for exceptions because it names both a rule and a path. Patterns use Go path matching; a trailing `/**` includes the named directory tree. Unknown fields and rule names fail the scan.

The scanner parses workflow YAML instead of matching workflow lines. Malformed workflows fail the scan as an operational error. It skips `.git`, `node_modules`, and `vendor` directories, symbolic links, binary files, and files larger than 2 MiB. It reads source files only and does not invoke project code or follow links outside the repository. Credential findings never include the matched value.

## Adoption

Start with text output locally. Review every finding, fix the source where practical, and add the narrowest rule-specific exception only when the repository has a documented reason. Then run the binary in pull requests with read-only permissions. SARIF 2.1.0 output is available for systems that accept it, but upload availability depends on the GitHub plan and repository ownership.

Pin the secbox source revision when consuming it from another repository. Build from that reviewed revision rather than downloading an unverified binary. See [docs/design.md](docs/design.md) for rule boundaries and [docs/runbook.md](docs/runbook.md) for failures and rollback.

[`examples/consumer`](examples/consumer) is an executable adoption fixture. `make smoke` scans it as an independent repository and proves that its read-only workflow and immutable container inputs pass.

## Development

```text
make ci
```

This formats and vets the source, runs the race-enabled tests, builds a static binary, proves a clean fixture passes, proves an insecure fixture fails, and validates the emitted SARIF as JSON. No network service or credential is required.

## License

[MIT](LICENSE)
