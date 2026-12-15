import { defineConfig, devices } from "@playwright/test";

// The Netlify preview URL in CI. Unset locally, so the tests start the dev server
const deployedUrl = process.env["PLAYWRIGHT_TEST_BASE_URL"] || undefined;

export default defineConfig({
  testDir: "./tests",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : undefined,
  reporter: "html",
  use: {
    baseURL: deployedUrl ?? "http://localhost:3000",
    trace: "on-first-retry",
  },
  projects: [
    {
      name: "chromium",
      use: { ...devices["Desktop Chrome"] },
    },
  ],
  webServer: deployedUrl
    ? undefined
    : {
        command: "pnpm --filter naurffxiv dev",
        url: "http://localhost:3000",
        reuseExistingServer: !process.env.CI,
        stdout: "ignore",
        stderr: "pipe",
      },
});
