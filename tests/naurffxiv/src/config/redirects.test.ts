import { describe, expect, it, vi } from "vitest";

vi.mock("../../../../services/naurffxiv/src/markdown/redirects.json", () => ({
  default: { "/ultimate/old-guide": "/ultimate/new-guide" },
}));

const { default: nextConfig } =
  await import("../../../../services/naurffxiv/next.config.mjs");

describe("next.config redirects", () => {
  it("adds each redirects.json entry as a permanent redirect", async () => {
    const redirects = await nextConfig.redirects!();
    expect(redirects).toContainEqual({
      source: "/ultimate/old-guide",
      destination: "/ultimate/new-guide",
      permanent: true,
    });
  });

  it("keeps the hardcoded redirects", async () => {
    const redirects = await nextConfig.redirects!();
    expect(redirects).toContainEqual({
      source: "/ultimate/dmu",
      destination: "/ultimate/kefka",
      permanent: true,
    });
  });
});
