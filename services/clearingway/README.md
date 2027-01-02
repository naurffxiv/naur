# Clearingway

Discord bot that checks which fights a player has cleared, using FFLogs. It's a rewrite of [`clearingway_legacy`](../clearingway_legacy). The old version also assigns roles based on clears; this one doesn't yet. This page covers running, configuring and testing it locally.

Run every command below from `services/clearingway`.

## Run it

There is no Docker setup yet. You need:

- [Go](https://go.dev/doc/install), in the version set in [`go.mod`](go.mod) or newer
- Your own [Discord bot](#create-your-discord-bot) and [FFLogs client](#create-your-fflogs-client)

1. Create a file named `.env` with the [variables](#environment-variables) below, one `NAME=value` per line. Never commit it.
2. Start the bot:

   ```bash
   go run ./cmd/clearingway
   ```

The bot is running when the log says `Bot is now running`. Try `/ping` in your server. Press `Ctrl+C` to stop it.

## Environment variables

| Variable                | Required | Description                                                                                      |
| ----------------------- | -------- | ------------------------------------------------------------------------------------------------ |
| `ENV`                   | Yes      | `development` or `production`. Use `development` locally; it also adds the `/getclears` command. |
| `CONFIG_PATH`           | Yes      | Folder with the fight configs. Use `./configs`.                                                  |
| `DISCORD_TOKEN`         | Yes      | Token of your bot.                                                                               |
| `DISCORD_TEST_GUILD_ID` | No       | ID of your test server. Only used in `development`. If empty, commands go to every server.       |
| `FFLOGS_CLIENT_ID`      | Yes      | Client ID of your FFLogs client.                                                                 |
| `FFLOGS_CLIENT_SECRET`  | Yes      | Client secret of your FFLogs client.                                                             |

The bot exits at startup if a required variable is missing or FFLogs rejects the client ID and secret.

## Create your Discord bot

Create your own bot and test server; NAUR doesn't share development credentials.

1. Create a Discord server for testing, or use one you manage.
2. Open the [Discord Developer Portal](https://discord.com/developers/applications) and create an application.
3. Under **Bot**, reset the token and copy it into `DISCORD_TOKEN`. Discord shows it only once.
4. Under **OAuth2**, use the URL generator with the `bot` and `applications.commands` scopes, then open the generated URL to add the bot to your server.
5. In the Discord app, turn on **Developer Mode** in the advanced settings. Right-click your server and copy its ID into `DISCORD_TEST_GUILD_ID`.

## Create your FFLogs client

1. Log in to [FFLogs](https://www.fflogs.com/) and open the [API clients page](https://www.fflogs.com/api/clients/).
2. Create a client. Leave **Public Client** off, because a public client has no secret.
3. Copy the client ID into `FFLOGS_CLIENT_ID` and the secret into `FFLOGS_CLIENT_SECRET`.

## Tests

```bash
go test ./...
```

`make test` also checks for race conditions and measures coverage. It needs a C compiler, which Windows doesn't include.

## Make commands

| Command          | What it does                                                                                             |
| ---------------- | -------------------------------------------------------------------------------------------------------- |
| `make run`       | Builds the bot and runs it.                                                                              |
| `make build`     | Builds the bot into `bin/clearingway`.                                                                   |
| `make test`      | Runs the tests with race checks and coverage.                                                            |
| `make test-html` | The same, then opens the coverage report in your browser.                                                |
| `make format`    | Formats the code with [`goimports`](https://pkg.go.dev/golang.org/x/tools/cmd/goimports).                |
| `make lint`      | Checks the code with [`golangci-lint`](https://golangci-lint.run/docs/welcome/install/).                 |
| `make lint-fix`  | The same, and fixes what it can.                                                                         |
| `make precommit` | Runs `format` and `lint-fix`.                                                                            |

## Code layout

See [Directory structure](docs/README-Directory-Structure.md).
