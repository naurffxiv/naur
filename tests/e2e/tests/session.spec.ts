import { test, expect, type Page } from "@playwright/test";

// #829: only staff and /auth pages wrap the next-auth SessionProvider, so
// public pages must not fetch /api/auth/session on load.

const SESSION_URL = /\/api\/auth\/session/;

function countSessionRequests(page: Page): () => number {
  let count = 0;
  page.on("request", (request) => {
    if (SESSION_URL.test(request.url())) count++;
  });
  return () => count;
}

for (const path of ["/", "/ultimate/kefka"]) {
  test(`public page ${path} does not fetch the session`, async ({ page }) => {
    const sessionRequests = countSessionRequests(page);

    const response = await page.goto(path);
    // A moved route would 404 and make no session request either.
    expect(response?.status()).toBe(200);
    // Absence can't be awaited: give hydration time to run any effects.
    await page.waitForTimeout(2000);

    expect(sessionRequests()).toBe(0);
  });
}

test("login page still fetches the session", async ({ page }) => {
  const sessionRequest = page.waitForRequest(SESSION_URL);

  await page.goto("/auth/login");

  await expect(sessionRequest).resolves.toBeTruthy();
});
