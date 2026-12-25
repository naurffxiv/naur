# Setting Up and Running the Project

This repository powers [naurffxiv.com](https://naurffxiv.com/).

## Getting Started

You can run this project using either **Docker** (recommended for consistency) or a **local Node.js setup**.

Both approaches will serve the application at `http://localhost:3000`

---

## Option A: Docker Setup (Recommended)

Docker provides a consistent development environment across all machines.

### Prerequisites

You need **Docker** and **Docker Compose** installed.

#### Check Installed Versions

```bash
docker --version
docker compose version
```

#### Installation

If you don't have Docker installed:

- **Linux**: Follow the [official Docker installation guide](https://docs.docker.com/engine/install/)
- **macOS/Windows**: Download [Docker Desktop](https://www.docker.com/products/docker-desktop/)

### Running with Docker

#### Development Mode (with hot-reloading)

```bash
docker compose --profile dev up
```

Changes to code will automatically reload.

#### Production Preview

To test the production build locally:

```bash
docker compose --profile prod up -d
```

#### Rebuilding After Changes

If you add new packages (modify `package.json`) or want to ensure a fresh build, append `--build` to your command:

```bash
# For Development
docker compose --profile dev up --build

# For Production
docker compose --profile prod up --build
```

---

## Option B: Local Node.js Setup

If you prefer to run the project directly on your machine without Docker.

### Prerequisites

You need **Node.js v22+** and **pnpm v11+**.

#### Check Installed Versions

```bash
node -v
pnpm -v
```

Expected output:

```bash
❯ node -v
v22.6.0

❯ pnpm -v
11.20.0
```

### Installation

### Install or Upgrade pnpm

If you need to install or update **pnpm**, run:

```bash
npm install -g pnpm
```

Or use [Corepack](https://nodejs.org/api/corepack.html) (recommended):

```bash
corepack enable
corepack prepare pnpm@latest --activate
```

#### Install Node.js Using nvm

If you need to install or update **Node.js**, use [nvm (Node Version Manager)](https://github.com/nvm-sh/nvm):

1. Install nvm:

   ```bash
   curl -o- [https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.0/install.sh](https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.0/install.sh) | bash
   ```

2. Restart your terminal or run:

   ```bash
   source ~/.bashrc
   ```

3. Install the required Node.js version:

   ```bash
   nvm install 22
   ```

4. Install dependencies (including Next.js):

   ```bash
   pnpm install
   ```

## Environment Setup

This project uses Discord OAuth via NextAuth.js. Before running the app, you need to configure environment variables.

### Set Up Your Environment File

Copy the `.env.example` template to `.env.local`:

```bash
cp .env.example .env.local
```

Then fill in the required values in your `.env.local` file. See `.env.example` in the repo for all available options and documentation.

For detailed setup instructions and explanations of each variable, including Discord OAuth and webhook configuration, check our [Environment Setup Guide](https://github.com/naurffxiv/naurffxiv/wiki/Environment-Setup) on the Wiki.

### Developer Setup Notes

For instructions on running a local HTTPS server to test secure cookies and OAuth redirects in production mode, see the wiki guide:
[Local HTTPS Setup for Production Build](https://github.com/naurffxiv/naurffxiv/wiki/Local-HTTPS-Setup-for-Production-Build)

## Running the Development Server

#### Development Server

```bash
pnpm dev
```

#### Production Build

To build and test what the website will be like in production, run:

```bash
pnpm build
pnpm start
```

## Comparing Built HTML

To prove a refactor doesn't change any page, compare your branch with `main` and paste the result in your PR. Merge the latest `main` into your branch first, or changes merged since you branched show up as yours. From the repo root, on your branch:

```bash
pnpm --filter naurffxiv compare:html
```

This builds `origin/main` in a temporary worktree, installs and builds your branch, then compares every prerendered page, including the CSS it loads and its tooltip content. JavaScript isn't compared, so check client behavior yourself. It takes a few minutes.

To compare two builds you already have, pass their `.next` folders:

```bash
pnpm --filter naurffxiv compare:html <before .next folder> <after .next folder>
```

It exits with 0 when nothing changed, 1 when something changed (the changed pages, then the diff), and 2 on bad input or a failed build. The `<!-- -->` comments in the diff are React text separators, not visible content.

---

## Formatting and Linting

To merge into the repository, the code must pass the pipelines. Here are some commands to run the linter and formatter

## Prettier Formatting

```bash
# Installation
pnpm add -D prettier

# Running the check
pnpm exec prettier --check .

# Automatically fix formatting issues
pnpm exec prettier --write .
```

## ESLint

```bash
# Installation
pnpm add -D eslint

# Run the linter
pnpm exec eslint . --ext .js,.jsx,.ts,.tsx
```

## Image Assets

See [IMAGE_ASSETS.md](IMAGE_ASSETS.md) for the `public/images/` folder structure, naming convention, and the `public/` vs `src/assets/` rules.

## Contributing

If you would like to contribute, please take a look over at our [Wiki](https://github.com/naurffxiv/naurffxiv/wiki) on certain processes.
