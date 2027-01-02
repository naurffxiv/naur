# CI

For anyone reading a PR's checks or editing a workflow. Covers what runs on a PR, how results reach the PR, and the traps in the workflow files.

## What runs on a PR

`.github/workflows/ci.yml` is the entry point. Its first job checks which paths changed (`dorny/paths-filter`) and only calls the pipelines for those services:

| Pipeline              | Services                                       | Checks                                                       |
| --------------------- | ---------------------------------------------- | ------------------------------------------------------------ |
| `pipeline-node.yml`   | `naurffxiv`                                    | Prettier, TypeScript, ESLint, build, unit tests              |
| `pipeline-python.yml` | `moddingway`                                   | Ruff format, Ruff lint, type check, unit tests, API image smoke test |
| `pipeline-dotnet.yml` | `authingway`, `apphost`                        | Format, lint, build, unit tests                              |
| `pipeline-go.yml`     | `findingway`, `clearingway`, `clearingway_legacy` | Format, golangci-lint, build, unit tests                  |
| `pipeline-ticket.yml` | every PR                                       | Ticket link in the PR description                            |

A change to `ci.yml` itself runs every pipeline. Pushes to `main` run them all too.

Other workflows that run on PRs:

- `qa-checklist.yml`: the QA checklist and the `QA Approval Gate` check. See [QA process](qa.md).
- `deploy-pr-netlify.yml`: a Netlify preview of `naurffxiv`, called from `ci.yml` when the site changes. Fork and Dependabot PRs get no preview.
- `security.yml`: Gitleaks and Trivy scans, also run weekly.

Only `QA Approval Gate` is a required check. See [PR process](workflow.md#merging).

## End-to-end tests

The Playwright tests in `tests/e2e` do not run in CI. The `Check E2E Status` step in `ci.yml` always sets `run_e2e=false`; the detection logic below it is commented out.

This changes when [PR #876](https://github.com/naurffxiv/naur/pull/876) merges ([#875](https://github.com/naurffxiv/naur/issues/875)): it runs the Playwright tests against the Netlify preview.

## The PR report comment

Each pipeline job writes its result with `.github/scripts/save_report.sh` and uploads it as a `report-*` artifact. `report.yml` downloads them all and posts one sticky comment on the PR. Two entries with the same service and check name overwrite each other. The E2E column only shows when `ci.yml` passes `run_e2e: 'true'` to `report.yml`.

## Editing workflows

- Every action is pinned to a commit SHA with the version in a comment. Copy the pin from an existing workflow so all files use the same one.
- Dependabot opens security updates only. Version updates are off (`open-pull-requests-limit: 0` in `.github/dependabot.yml`), so nothing bumps actions automatically.
- [actionlint](https://github.com/rhysd/actionlint) catches type mismatches, such as passing a boolean to a reusable workflow's `string` input. It does not run in CI: `go run github.com/rhysd/actionlint/cmd/actionlint@latest <files>`.
- `continue-on-error: true` hides a failure from `failure()`: the step's `outcome` is `failure` but its `conclusion` is `success`. Check `steps.<id>.outcome == 'failure'` instead.
- A `run:` step without `shell:` runs as `bash -e` with no `pipefail`, so `cmd | tee log` reports `tee`'s exit code. Add `set -o pipefail`. `pipeline-e2e.yml` does not have it yet.
