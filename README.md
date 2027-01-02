# NAUR

[![Ask DeepWiki](https://deepwiki.com/badge.svg)](https://deepwiki.com/naurffxiv/naur)

The code behind the NAUR Final Fantasy XIV community: the [naurffxiv.com](https://naurffxiv.com/) raid guide site and the community's Discord bots. Join us on [Discord](https://discord.gg/naurffxiv).

## Services

| Directory                     | What it is                                                                 |
| ----------------------------- | -------------------------------------------------------------------------- |
| [`services/naurffxiv`](services/naurffxiv)          | The naurffxiv.com website and its raid guides.               |
| [`services/moddingway`](services/moddingway)         | Discord moderation bot, plus a REST API for its moderation data.        |
| [`services/authingway`](services/authingway)         | Central auth service: user management, and login for NAUR services outside Discord.                                                    |
| [`services/findingway`](services/findingway)         | Discord bot that posts Party Finder listings.                              |
| [`services/clearingway`](services/clearingway)        | Discord bot that checks FFLogs clears. A rewrite of `clearingway_legacy`; it doesn't assign roles yet. |
| [`services/clearingway_legacy`](services/clearingway_legacy) | Discord bot that gives roles based on FFLogs clears (legacy version).                                       |
| [`services/apphost`](services/apphost)            | .NET Aspire host that runs the services together locally. |
| [`packages/shared`](packages/shared)             | TypeScript types shared by the website.                                    |

## Where to start

- **Setting up to develop:** [Getting started](docs/dev/getting-started.md)
- **Opening a PR:** [PR process](docs/dev/workflow.md)
- **Asking for a guide to be added or fixed:** [Resource requests](docs/content/resource-requests.md)

## All docs

Docs live in `docs/dev/` for developers, `docs/content/` for the content team, and each service's README for that service.

- [Getting started](docs/dev/getting-started.md)
- [PR process](docs/dev/workflow.md)
- [QA process](docs/dev/qa.md)
- [CI](docs/dev/ci.md)
- [Architecture](docs/dev/architecture.md)
- [Resource requests](docs/content/resource-requests.md)
- [Contributing](CONTRIBUTING.md)
- [Security policy](SECURITY.md)
- [Code of Conduct](CODE_OF_CONDUCT.md)
