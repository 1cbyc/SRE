# Design

## User and problem

This repository serves engineers maintaining private Go, Python, Node.js, container, and Terraform projects. Repeating setup, permissions, runner, timeout, and dependency-cache choices in every repository causes avoidable drift. Hiding project-specific checks in central workflows creates a different problem: reviewers cannot tell what a repository actually validates.

The shared workflow owns the execution boundary. The caller owns `make ci`, dependency locks, tests, lint configuration, and language-specific policy.

## Decisions

- Reusable workflows are used instead of composite actions because permissions and job deadlines belong at job level.
- Callers pin this repository to a commit. The workflows also pin every external action to a full commit.
- Language versions come from committed project files. Floating defaults from runner images are not accepted.
- The checkout token is removed after checkout. These validation jobs do not push or publish.
- Shell commands are fixed. The working directory is an input to workflow metadata, not interpolated into a script.
- Cache keys and restore behavior remain in the official language setup actions. Projects with unusual package layouts can keep local CI until a specific reusable contract is justified.
- Container and Terraform workflows install tooling but delegate every project-specific check to explicit Make targets. Terraform version selection is required at the caller so upgrades remain visible in consumer diffs.
- The fixed runner, absence of services and environments, inherited read-only permissions, and no continue-on-error behavior are part of the validation contract.

## Stable interface and compatibility

The stable interface is the workflow filename, `working-directory` input, documented Make target, and language version file. Terraform additionally requires `terraform-version`. Existing Go, Python, and Node.js callers need no changes after this upgrade. Removing an input, renaming a workflow or target, changing a required project file, or broadening permissions is incompatible and requires a new workflow filename or a coordinated consumer migration.

Consumers pin a full `cikit` commit, so a repository update does not change existing runs. Adoption consists of running the target locally, adding the pinned caller job, and reviewing the first GitHub run. Rollback changes only the caller pin to its last passing commit.

## Checker boundary

`cicheck` parses bounded regular files and reports every detected contract violation with a source location. It rejects duplicate keys, aliases, unsafe runners and job capabilities in addition to permissions, trigger, timeout, pin, credential, and script-expression violations. It is intentionally narrower than a general GitHub Actions linter. It does not prove that an action commit is trustworthy, inspect shell behavior, resolve called workflows, or validate GitHub's complete workflow schema. Review, action linting, and GitHub execution remain required.

## Non-goals

Deployments, releases, artifact attestations, matrices, service containers, self-hosted runners, Terraform plan and apply, and registry publication are outside this release. The workflows do not replace project tests, image scanning, infrastructure policy, or dependency review.
