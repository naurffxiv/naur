# End-to-end tests

[Playwright](https://playwright.dev/) tests that open the website in a real browser. They cover the [`naurffxiv`](../../services/naurffxiv) site only, and need no environment variables or Discord setup.

Run every command below from the repo root.

## Run the tests

You need Node.js and pnpm. See [Without Docker](../../services/naurffxiv/README.md#without-docker) in the website README.

1. Install the dependencies, then the browser the tests use:

   ```bash
   pnpm install
   pnpm --filter e2e-tests exec playwright install chromium
   ```

2. Start the website and leave it running:

   ```bash
   pnpm dev:naur
   ```

3. When <http://localhost:3000> loads, run the tests in a second terminal:

   ```bash
   pnpm test:e2e
   ```

If the website isn't running, Playwright starts it and stops it afterwards. It gives up after 60 seconds, which can be too short for a first start: `Timed out waiting 60000ms from config.webServer`.

To run one file, or to watch the tests in a window:

```bash
pnpm --filter e2e-tests exec playwright test tests/health.spec.ts
pnpm --filter e2e-tests exec playwright test --ui
```

To open the report of the last run:

```bash
pnpm --filter e2e-tests exec playwright show-report
```

## Add a test

Add a `.spec.ts` file to [`tests/`](tests).

- Use paths such as `/auth/login`, not full URLs.
- Only read from the site. Don't submit forms or change data.
- To test that something doesn't happen, first check that the page loaded. Otherwise the test also passes on a 404. See [`session.spec.ts`](tests/session.spec.ts).

## Docker setup

`docker-compose.yml` and `.env.example` are for running the tests against every service in Docker. That doesn't work yet, because the Dockerfiles it points to don't all exist. [#7](https://github.com/naurffxiv/naur/issues/7) tracks it.
