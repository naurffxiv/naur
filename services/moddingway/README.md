# Moddingway

Discord moderation bot for NAUR, plus a REST API for its moderation data. This page covers running, configuring and testing both locally.

The bot (`moddingway/`) and the API (`moddingway_api/`) are separate processes that share one PostgreSQL database.

Run every command below from `services/moddingway`.

## Run with Docker

You need [Docker Desktop](https://www.docker.com/products/docker-desktop/) and your own [Discord bot](#create-your-discord-bot).

1. Copy the environment template and fill it in. [`.env_example`](.env_example) describes every variable.

   ```bash
   cp .env_example .env
   ```

2. Start the bot and its database:

   ```bash
   docker compose up python-app-local --build
   ```

The bot is running when the log says `Logged in as` and the bot shows as online in your server. It creates the database tables itself.

To run the API instead:

```bash
docker compose up python-api-local --build
```

Its documentation is at `http://localhost:8000/docs`, and `http://localhost:8000/health` returns its status.

The API starts with only the database variables. Banning, unbanning and approving a ban form also need `DISCORD_TOKEN` and `GUILD_ID`. `docker-compose.yml` doesn't pass those to the API, so run it [without Docker](#without-docker) to work on them.

Stop everything:

```bash
docker compose down
```

Add `-v` to also delete the local database.

## Create your Discord bot

Create your own bot and test server; NAUR doesn't share development credentials.

1. Create a Discord server for testing, or use one you manage.
2. In the server, create these roles with exactly these names: `Mod`, `Verified`, `Non-Verified` and `Exiled`. Give yourself `Mod`, which the moderation commands need. The announcement commands need a role named `Admin`.
3. Open the [Discord Developer Portal](https://discord.com/developers/applications) and create an application.
4. Under **Bot**, reset the token and copy it into `DISCORD_TOKEN`. Discord shows it only once.
5. On the same page, turn on **Server Members Intent** and **Message Content Intent**. The bot can't start without them.
6. Under **OAuth2**, use the URL generator with the `bot` and `applications.commands` scopes and the **Administrator** permission. Open the generated URL to add the bot to your test server. Use this permission only on a test server.
7. In the server's role settings, move the bot's role above the roles from step 2. Otherwise it can't assign them.
8. In the Discord app, turn on **Developer Mode** in the advanced settings. Right-click your server and copy its ID into `GUILD_ID`, then do the same with a text channel for `MOD_LOGGING_CHANNEL_ID`.

## Without Docker

The database still runs in Docker.

1. Install [uv](https://docs.astral.sh/uv/getting-started/installation/) in the version set by `required-version` in [`pyproject.toml`](pyproject.toml). uv refuses to run in another version. It downloads the right Python itself.

   On macOS and Linux you also need a C compiler and the PostgreSQL client headers, because `psycopg2` is built from source there. On Debian or Ubuntu, run `sudo apt install gcc libpq-dev`.

2. Copy and fill in `.env` as above.
3. Install the dependencies, start the database, then start the bot or the API:

   ```bash
   make sync
   make database-run
   make python-run     # the bot
   make api-reload     # or the API, restarting on code changes
   ```

## Tests

```bash
docker compose run --rm --build python-test
```

The results and the coverage summary are printed in the terminal. The tests are in [`tests/moddingway`](../../tests/moddingway).

## Code checks

```bash
make format    # Ruff format and lint fixes
make lint      # the same, then the ty type check
```

## Dependencies

Dependencies are in `pyproject.toml` and `uv.lock`; there is no `requirements.txt`. Change them with uv, and commit both files together:

```bash
uv add <package>
uv add --dev <package>
uv remove <package>
```

After editing `pyproject.toml` by hand, run `make lock`.

## Make commands

| Command                         | What it does                                                                       |
| ------------------------------- | ---------------------------------------------------------------------------------- |
| `make run`                      | Restarts the bot and its database in Docker.                                       |
| `make api-run`                  | Restarts the API and its database in Docker.                                       |
| `make build`, `make api-build`  | Builds the bot or API image without starting it.                                   |
| `make stop`                     | Stops the containers.                                                              |
| `make test`                     | Runs the tests in Docker.                                                          |
| `make sync`                     | Updates `uv.lock`, then installs the dependencies into `.venv`.                    |
| `make lock`                     | Updates `uv.lock` from `pyproject.toml`.                                           |
| `make python-run`               | Runs the bot without Docker.                                                       |
| `make api`, `make api-reload`   | Runs the API without Docker. `api-reload` restarts it on code changes.             |
| `make format`, `make lint`      | See [Code checks](#code-checks).                                                   |
| `make ty`                       | Runs only the type check.                                                          |
| `make database-run`             | Starts the database. Its data is kept between restarts.                            |
| `make database-run-ephemeral`   | Starts a temporary database. Its data is lost when it stops.                       |
| `make database-clean`           | Deletes all data in the running database, then loads the seed data.                |
| `make database-clean-ephemeral` | The same for the temporary database.                                               |
| `make clean-venv`               | Recreates an empty `.venv`.                                                        |
| `make clean-docker`             | Deletes every Docker image on your machine that no container uses, not just NAUR's. |
| `make clean`                    | Runs `clean-docker` and `clean-venv`.                                              |

## Troubleshooting

- **`uv.lock` is out of date:** run `make sync`.
- **The virtual environment is broken:** run `make clean-venv`, then `make sync`.
- **`pg_config executable not found`:** install the PostgreSQL client headers. See [Without Docker](#without-docker).
- **uv can't find Python:** run `uv python install` in this folder.
- **The database rejects the password after you changed `.env`:** Postgres only reads those values when it creates the database. Run `docker compose down -v`, which deletes the local data, then start again.
