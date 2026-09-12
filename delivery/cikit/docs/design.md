# Design

## User and problem

This repository serves engineers maintaining private Go, Python, and Node.js projects. Repeating setup, permissions, runner, timeout, and dependency-cache choices in every repository causes avoidable drift. Hiding project-specific checks in central automation creates a different problem: reviewers cannot tell what a repository actually validates.

The shared workflow owns the execution boundary. The caller owns `make ci`, dependency locks, tests, lint configuration, and language-specific policy.

## Decisions

- Reusable workflows are used instead of composite actions because permissions and job deadlines belong at job level.
- Callers pin this repository to a commit. The workflows also pin every external action to a full commit.
- Language versions come from committed project files. Floating defaults from runner images are not accepted.
- The checkout token is removed after checkout. These validation jobs do not push or publish.
- Shell commands are fixed. The working directory is an input to workflow metadata, not interpolated into a script.
- Cache keys and restore behavior remain in the official language setup actions. Projects with unusual package layouts can keep local CI until a specific reusable contract is justified.

## Checker boundary

`cicheck` parses YAML and reports every detected contract violation with a source location. It is intentionally narrower than a general GitHub Actions linter. It does not prove that an action commit is trustworthy, inspect shell behavior, resolve called workflows, or validate GitHub's complete workflow schema. Review and GitHub execution remain required.

## Non-goals

Container builds, Terraform, deployments, releases, artifact attestations, matrices, service containers, and self-hosted runners are outside this release. The workflows do not replace project tests or dependency review.
