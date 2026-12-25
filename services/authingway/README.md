# Authingway

Central authentication service for NAUR. It handles user management, and login for services outside Discord. This page covers running, configuring and testing it locally.

Run every command below from the repo root.

## Run with Aspire

You need:

- The [.NET SDK](https://dotnet.microsoft.com/en-us/download/dotnet) version set in [`global.json`](../../global.json)
- The [Aspire CLI](https://aspire.dev/get-started/install-cli/)
- [Docker Desktop](https://www.docker.com/products/docker-desktop/), [Podman Desktop](https://podman-desktop.io/) or [Rancher Desktop](https://rancherdesktop.io/), running
- Your own [Discord application](#create-your-discord-application)

Start authingway and its database:

```bash
aspire run
```

Then open:

- Aspire dashboard: <https://localhost:8440>. If it asks for a login, use the link printed in the terminal.
- Authingway: <https://localhost:8443>. This opens the API documentation.

On the first run, the dashboard shows **Unresolved parameters**. Select **Enter values**, fill in the [parameters](#parameters), and select **Save to user secret** so you're asked only once. Authingway starts after that.

Press `Ctrl+C` to stop. The database and pgAdmin containers keep running, and the data is kept.

## Parameters

| Parameter             | Value                                                        |
| --------------------- | ------------------------------------------------------------ |
| `DiscordToken`        | Token of your bot.                                           |
| `DiscordClientId`     | Application ID of your Discord application.                  |
| `DiscordClientSecret` | OAuth2 client secret of the same application. 32 characters. |

You can also set them from the terminal:

```bash
dotnet user-secrets set "Parameters:DiscordToken" "<value>" --id naur-apphost
```

User secrets are stored outside the repo. Never put these values in an `appsettings` file.

Authingway sends telemetry when `OTEL_EXPORTER_OTLP_ENDPOINT` is set. Aspire sets it for you. The certificate and Cloudflare parameters in [`AppHost.cs`](../apphost/AppHost.cs) are only used when deploying.

## Create your Discord application

Create your own application and test server; NAUR doesn't share development credentials.

1. Create a Discord server for testing, or use one you manage.
2. Open the [Discord Developer Portal](https://discord.com/developers/applications) and create an application. Its Application ID is `DiscordClientId`.
3. Under **OAuth2**, copy the client secret for `DiscordClientSecret` and add this redirect:

   ```text
   https://localhost:8443/callback/login/discord
   ```

4. Under **Bot**, reset the token and copy it for `DiscordToken`. Discord shows it only once.
5. Under **OAuth2**, use the URL generator with the `bot` and `applications.commands` scopes, then open the generated URL to add the bot to your server.

### Use your own server and roles

The IDs in [`appsettings.Development.json`](appsettings.Development.json) belong to an existing Discord server, not yours. The bot's `/client-*` commands work only in the configured server, for members with one of the configured roles.

To use the commands in your own server:

1. Create a role for `Admin` or `Developer` and give it to yourself.
2. In the Discord app, turn on **Developer Mode** in the advanced settings, then copy the server and role IDs.
3. In `appsettings.Development.json`, replace `GuildId` and the role's ID under `Roles`. Don't commit this change.

No command uses the `Channels` IDs yet, so you can leave them.

## Tests

The tests start the whole Aspire setup, so they need Docker and the three parameters saved as user secrets.

```bash
dotnet run --project tests/authingway/Naur.Authingway.Tests.csproj
```

The tests are in [`tests/authingway`](../../tests/authingway).

## Code checks

```bash
dotnet format services/authingway/Naur.Authingway.csproj
dotnet build services/authingway/Naur.Authingway.csproj /warnaserror
```
