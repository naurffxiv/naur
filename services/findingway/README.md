# findingway

Discord bot that posts Party Finder listings. Every three minutes it reads the listings on [xivpf.com](https://xivpf.com/listings), then replaces its messages in each configured Discord channel with the current ones. The listings aren't always accurate, and they include private parties.

It also counts the words used in Dancing Mad (Ultimate) listings, stores the counts in Redis, and posts a summary about once an hour.

[Originally written](https://github.com/joshsymonds/findingway) by Josh Symonds, and inspired by the Rust project of the same name by [epitaque](https://github.com/epitaque).

Run every command below from `services/findingway`.

## Running

> [!IMPORTANT]
> You can't run findingway with only your own accounts yet. It needs certificate files and a login for NAUR's Redis server, which you can't create yourself. You can still [run the tests](#tests) and work on the code without them.

With those files and values in place, start it with Docker:

```bash
docker compose up --build
```

It's running when the log says `Starting findingway...`. Stop it with `docker compose down`.

### Environment variables

Docker reads these from a `.env` file in this folder. Never commit it.

| Variable         | Required | Description                                                                                        |
| ---------------- | -------- | -------------------------------------------------------------------------------------------------- |
| `DISCORD_TOKEN`  | Yes      | Token of your [Discord bot](https://discord.com/developers/applications).                          |
| `REDIS_USER`     | Yes      | Redis username.                                                                                    |
| `REDIS_PASSWORD` | Yes      | Redis password.                                                                                    |
| `ONCE`           | No       | Set it to `true` to post once and exit. Leave it unset to keep running.                            |
| `TOKENS_ONLY`    | No       | Set it to any value, even `false`, to print the word counts and exit. Doesn't use `DISCORD_TOKEN`. |

`docker-compose.yml` doesn't pass `ONCE` or `TOKENS_ONLY` from `.env`. Set them on the command line:

```bash
docker compose run --rm --build -e ONCE=true findingway
docker compose run --rm --build -e TOKENS_ONLY=true findingway
```

### Files

| File                         | In the repo | Description                                                   |
| ---------------------------- | ----------- | ------------------------------------------------------------- |
| [`config.yaml`](config.yaml) | Yes         | The channels to post in, each with its duty and data centres. |
| `naur.crt`, `naur.key`       | No          | Client certificate and key for Redis.                         |
| `hyddwn-ca.crt`              | No          | Certificate authority of the Redis server.                    |

To post in your own server, replace the channel IDs in `config.yaml` with yours and don't commit the change. Two things are set in the code instead: the channel for the word counts (`tokenChannelId` in [`main.go`](main.go)) and the emoji IDs (in [`internal/ffxiv`](internal/ffxiv)). The emojis belong to NAUR's Findingway application, so they won't show from your own bot.

## Tests

You need [Go](https://go.dev/doc/install), in the version set in [`go.mod`](go.mod) or newer.

```bash
go test ./...
```

The tests use a built-in fake Redis. Leave `DISCORD_TOKEN` unset: with it, some tests connect to Discord.

`make test` also checks for race conditions and measures coverage. It needs a C compiler, which Windows doesn't include.

## Make commands

| Command             | What it does                                                                                                            |
| ------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| `make test`         | Runs the tests with race checks and coverage.                                                                           |
| `make build`        | Builds a Linux program.                                                                                                 |
| `make format`       | Formats the code with [`goimports`](https://pkg.go.dev/golang.org/x/tools/cmd/goimports).                               |
| `make lint`         | Checks the code with [`golangci-lint`](https://golangci-lint.run/docs/welcome/install/).                                |
| `make lint-fix`     | The same, and fixes what it can.                                                                                        |
| `make tokens`       | Doesn't work: `docker compose run` has no `--env-file` option. Use the [`TOKENS_ONLY` command](#environment-variables). |
| `make redis-docker` | Starts a local Redis container. findingway can't use it: its Redis address is in the code.                              |
