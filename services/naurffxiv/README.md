# naurffxiv

The [naurffxiv.com](https://naurffxiv.com/) website and its raid guides. This page covers running, configuring and checking the site locally.

The site runs at `http://localhost:3000`. Run every command below from `services/naurffxiv` unless a step says otherwise.

## Run with Docker

Install [Docker Desktop](https://www.docker.com/products/docker-desktop/), or [Docker Engine](https://docs.docker.com/engine/install/) with the Compose plugin on Linux.

Start the development server:

```bash
docker compose --profile dev up
```

Code changes reload automatically. The public pages work without any setup. To log in, follow [Environment variables](#environment-variables) first.

Add `--build` after changing `package.json`:

```bash
docker compose --profile dev up --build
```

Stop it and remove its containers and volumes:

```bash
docker compose --profile dev down -v
```

To try the production build instead, use `--profile prod` in the same commands. Both profiles use port 3000, so stop one before starting the other.

Use the development server to test staff pages, such as `/dashboard`. The production build only accepts a login made over HTTPS, so on `http://localhost:3000` those pages always show an access denied error.

## Without Docker

You need Node.js and pnpm. The root [`package.json`](../../package.json) has the required versions under `engines`.

1. Install Node.js from [nodejs.org](https://nodejs.org/) or with a version manager such as [nvm](https://github.com/nvm-sh/nvm). The repo root has an `.nvmrc`.
2. Install pnpm:

   ```bash
   npm install -g pnpm
   ```

3. Install the dependencies from the repo root:

   ```bash
   pnpm install
   ```

4. Start the development server:

   ```bash
   pnpm dev
   ```

To run the production build (staff pages [don't work in it locally](#run-with-docker)):

```bash
pnpm build
pnpm start
```

## Environment variables

Copy the template, then fill it in:

```bash
cp .env.example .env.local
```

[`.env.example`](.env.example) describes every variable. Docker and `pnpm dev` both read `.env.local`; restart the server after changing it. Never commit it.

## Create your Discord application

Login needs a Discord application, a bot and a test server. Create your own; NAUR doesn't share development credentials.

1. Create a Discord server for testing, or use one you manage.
2. Open the [Discord Developer Portal](https://discord.com/developers/applications) and create an application. Its Application ID is `DISCORD_CLIENT_ID`.
3. Under **OAuth2**, copy the client secret into `DISCORD_CLIENT_SECRET` and add this redirect:

   ```text
   http://localhost:3000/api/auth/callback/discord
   ```

4. Under **Bot**, reset the token and copy it into `BOT_TOKEN`. Discord shows it only once.
5. On the same page, turn on **Server Members Intent**.
6. Under **OAuth2**, use the URL generator with the `bot` scope, then open the generated URL to add the bot to your server.
7. In the Discord app, turn on **Developer Mode** in the advanced settings. Right-click your server and copy its ID into `GUILD_ID`.
8. Create a role in your server for each role ID in `.env.example` that you want to test. Copy the IDs, and give yourself at least one of the roles. Login is refused without one.
9. Generate `NEXTAUTH_SECRET` with the command in `.env.example`.

Webhooks are optional. Create one in a channel's settings under **Integrations** and copy its URL.

Open `http://localhost:3000/auth/login` to check the login.

## Check your changes

```bash
pnpm prettier:check
pnpm lint
pnpm typecheck
pnpm test
```

`pnpm prettier:write` fixes formatting. The unit tests are in [`tests/naurffxiv`](../../tests/naurffxiv), and the browser tests are in [`tests/e2e`](../../tests/e2e).

## Guides and images

- [Guide pages](src/markdown/README.md): how guide files map to URLs and to the sidebar.
- [MDX components](src/components/Mdx/README.md): the components guides can use.
- [Image assets](IMAGE_ASSETS.md): where images go and how to name them.

## Contributing

See [CONTRIBUTING.md](../../CONTRIBUTING.md).
