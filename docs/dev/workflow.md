# PR process

For anyone opening or reviewing a pull request. Covers what a PR needs before it can merge and where each rule is enforced.

## Taking work

Whoever wants a ticket takes it. NAUR is run by volunteers, so there are no availability or response-time expectations. Be honest about your workload: if you can't keep working on something, that's fine, just tell a lead so someone else can pick it up.

## Branch

Name your branch `username/branch-name`. The `main` ruleset rejects branches without a `/`.

## Opening a PR

- Link a ticket on its own line in the PR description: `Fixes #123`, `Ticket #123`, or `Ticket NA` when there is none. `Closes`, `Resolves` and `Refs` also work. The Ticket Check job fails without one (`.github/actions/extract-pr-ticket/extract.sh`). Dependabot PRs skip it.
- CI runs only the pipelines for the services you changed. See [CI](ci.md).
- Check **Needs QA** if the change has behaviour someone can test, and open the PR as a Draft so you can fill in the checklist first. See [QA process](qa.md).
- Unit tests for new features are encouraged.
- Update the docs for anything you change in the same PR. The PR template has a box for it.

## Merging

The `main` ruleset requires:

- 1 approving review;
- all review threads resolved;
- the `QA Approval Gate` check passing, with the branch up to date with `main`;
- no error-level findings from GitHub code quality;
- a rebase or squash merge (merge commits are not allowed).

`QA Approval Gate` passes straight away on PRs without **Needs QA**. With it, the gate needs a QA team approval as well as a developer's. See [The QA Approval Gate](qa.md#the-qa-approval-gate).

The other CI jobs (lint, type check, build, tests) are not required checks. Their results appear in the PR report comment.

Next: [QA process](qa.md)
