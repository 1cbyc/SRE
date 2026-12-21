# Consumer example

This directory represents a small repository that adopts secbox as a pull request gate. The workflow has read-only token access, a bounded job, immutable action input, and no persisted checkout credentials. Its container uses an immutable base and a non-root final user.

Build secbox from a reviewed revision, place the binary at the repository root, and run:

```text
./secbox -root .
```

The repository's normal dependency, source, and container scanners remain separate gates.
