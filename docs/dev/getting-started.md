# Getting started

For developers setting up the NAUR monorepo for the first time. Covers the tools you need, how to run a service, and the setup that commit hooks need.

## 1. Install the basics

- [Git](https://git-scm.com/downloads)
- [Docker Desktop](https://www.docker.com/products/docker-desktop/). Podman or Rancher Desktop also work for the Aspire path.

You don't need every language toolchain to work on one service. Install what that service's README asks for.

## 2. Run the service you're working on

Each service README leads with its main way to run it, usually Docker:

| Service                     | README                                                         |
| --------------------------- | -------------------------------------------------------------- |
| Website                     | [services/naurffxiv](../../services/naurffxiv/README.md)       |
| Moderation bot and API      | [services/moddingway](../../services/moddingway/README.md)     |
| Authentication              | [services/authingway](../../services/authingway/README.md)     |
| Party Finder bot            | [services/findingway](../../services/findingway/README.md)     |
| Clear roles bot             | [services/clearingway](../../services/clearingway/README.md)   |
| Clear roles bot (old)       | [services/clearingway_legacy](../../services/clearingway_legacy/README.md) |

`dotnet run --project services/apphost/Naur.AppHost.csproj` starts the .NET Aspire dashboard. Today it runs Postgres and authingway only; the other services are not wired into `services/apphost` yet.

## 3. Set up commit hooks

`pnpm install` at the repo root installs [prek](https://github.com/j178/prek), which runs the hooks in `.pre-commit-config.yaml` and in each service's own `.pre-commit-config.yaml`. A service's hooks call its toolchain directly, so committing to a service needs that toolchain installed locally:

| Service                                       | Hooks need                |
| --------------------------------------------- | ------------------------- |
| `naurffxiv`, `packages/shared`                | Node.js and pnpm          |
| `moddingway`                                  | Python and uv             |
| `authingway`                                  | .NET SDK                  |
| `findingway`, `clearingway`, `clearingway_legacy` | Go and golangci-lint  |

The hooks run on every commit and cover every service: linting for TypeScript, Python and Go, and a format check for C#. To run them on your staged files without committing, use `pnpm prek run`.

Versions are pinned in the repo, not here: `package.json` (`engines`) for Node and pnpm, `global.json` for the .NET SDK, each service's `go.mod` for Go, and `services/moddingway/pyproject.toml` for Python.

The `Makefile` (`make help`) wraps the scripts in `scripts/makefile/`. It is being replaced by Aspire, so this guide doesn't depend on it.

## Working from a fork

If your clone has a fork remote, create branches without tracking `origin/main`, so a plain `git push` can't target `main`:

```bash
git switch -c <you>/<branch> --no-track origin/main
```

Next: the README of the service you're working on, then the [PR process](workflow.md). To see how the services fit together, read [Architecture](architecture.md).
