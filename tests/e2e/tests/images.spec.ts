import { test, expect } from "@playwright/test";

// #868: guide images show the file the guide links, not an .avif with the
// same name, so an image with no .avif next to it still shows.

test("guide image shows the file the guide links", async ({ page }) => {
  const response = await page.goto("/ultimate/dsr");
  expect(response?.status()).toBe(200);

  const image = page.getByRole("img", { name: "DotH Quake Dodge Image" });
  await expect(image).toHaveAttribute("src", /doth-quake\.png/);
  // next/image lazy-loads, so bring it on screen before checking it loaded
  await image.scrollIntoViewIfNeeded();
  await expect
    .poll(() => image.evaluate((img: HTMLImageElement) => img.naturalWidth))
    .toBeGreaterThan(0);
});
