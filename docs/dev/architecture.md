# Architecture

For developers who want to see how the NAUR services fit together. Covers what each service connects to, and where its code, tests and deployment are. How a service works inside is in its own README.

Every service uses Discord. They don't import each other's code, and today no service calls another one, so you can work on one without running the rest. For what isn't built yet, see [Planned changes](#planned-changes).

```mermaid
flowchart LR
    subgraph services[NAUR services]
        web[naurffxiv<br/>website]
        auth[authingway<br/>login]
        subgraph mod[moddingway]
            modbot[bot]
            modapi[API]
        end
        find[findingway<br/>bot]
        clear[clearingway<br/>bot]
        legacy[clearingway_legacy<br/>bot]
    end

    services -->|every service| discord[Discord]
    web --> github[GitHub API<br/>changelog]
    web --> content[Website content<br/>and stats]
    auth --> authdb[(authingway<br/>Postgres)]
    modbot --> moddb[(moddingway<br/>Postgres)]
    modapi --> moddb
    find --> redis[(Redis)]
    find --> xivpf[xivpf.com]
    clear --> fflogs[FFLogs]
    legacy --> fflogs
    legacy --> lodestone[Lodestone]
    clear --> lodestone
```

## Services

| Service | Written in | What it does | Tests |
| --- | --- | --- | --- |
| [naurffxiv](../../services/naurffxiv/README.md) | TypeScript | The website. Staff log in with Discord, and the site reads their roles from Discord. Guides load buff icons from XIVAPI and embed videos, raid plans and slides from other sites. The changelog page reads releases from GitHub. GoatCounter counts visits. | [Unit](../../tests/naurffxiv), [browser](../../tests/e2e) |
| [authingway](../../services/authingway/README.md) | C# | Login and user management. It signs people in through Discord. | [tests/authingway](../../tests/authingway) |
| [moddingway](../../services/moddingway/README.md) | Python | A bot and a REST API that share one database. The bot handles moderation in Discord. The API only calls Discord to ban and unban members. | [tests/moddingway](../../tests/moddingway) |
| [findingway](../../services/findingway/README.md) | Go | A bot that posts Party Finder listings from xivpf.com. | In the service |
| [clearingway](../../services/clearingway/README.md) | Go | A bot that looks up clears on FFLogs. It's the rewrite that will replace clearingway_legacy ([#873](https://github.com/naurffxiv/naur/issues/873)), and it doesn't assign roles yet. | In the service |
| [clearingway_legacy](../../services/clearingway_legacy/README.md) | Go | The older version, and the one running in Discord until the rewrite is ready. It gives roles based on FFLogs clears, and looks up characters on the Lodestone. | In the service |

[`packages/shared`](../../packages/shared) is for types that more than one TypeScript project needs, so each one is defined once and copies can't drift apart. Only the website uses it today, for Discord, login and React types. The planned [guide editor](#planned-changes) backend could share the login and role types. The other services aren't written in TypeScript, so they can't use it.

## Running services together

[`services/apphost`](../../services/apphost) is the .NET Aspire host, which is meant to run the services together. Today it only starts authingway and its Postgres database. moddingway, findingway and clearingway are planned to move to it in [#802](https://github.com/naurffxiv/naur/issues/802). Until then, run each one as its README describes.

## Deployment

- **Website:** hosted on Netlify, deployed by [`deploy-netlify.yml`](../../.github/workflows/deploy-netlify.yml).
- **authingway:** deployed with Aspire by [`deploy-aspire.yml`](../../.github/workflows/deploy-aspire.yml).
- **The bots:** deployed by hand for now. This repo has no deploy workflow for them or the moddingway API yet. Automatic deployment is planned as part of the move to Aspire, for moddingway ([#803](https://github.com/naurffxiv/naur/issues/803)), findingway ([#804](https://github.com/naurffxiv/naur/issues/804)) and clearingway ([#805](https://github.com/naurffxiv/naur/issues/805)).

## Planned changes

- **Staff login:** the website will log staff in through authingway instead of directly with Discord ([#835](https://github.com/naurffxiv/naur/issues/835)).
- **Mod portal:** the website's mod portal doesn't call the moddingway API yet. [#107](https://github.com/naurffxiv/naur/issues/107) covers ban appeals.
- **clearingway:** will also look up characters on the Lodestone, like the legacy version does ([#752](https://github.com/naurffxiv/naur/issues/752)).
- **Guide editor:** guides change through pull requests today. A browser editor is planned, with login through authingway and its backend on Cloudflare ([#42](https://github.com/naurffxiv/naur/issues/42)).
