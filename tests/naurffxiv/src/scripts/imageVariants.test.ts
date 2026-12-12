import { execFileSync } from "node:child_process";
import { createRequire } from "node:module";
import {
  copyFileSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
} from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { afterAll, beforeAll, expect, test } from "vitest";

// Runs scripts/image-variants.ts against a throwaway public/ folder.
const root = path.resolve(import.meta.dirname, "../../../..");
const site = path.join(root, "services/naurffxiv");
const tsx = path.join(site, "node_modules/tsx/dist/cli.mjs");
const script = path.join(site, "scripts/image-variants.ts");
const fixtures = path.join(root, "tests/naurffxiv/fixtures");
// sharp is installed in the site package, not in this test package
const sharp = createRequire(path.join(site, "package.json"))("sharp") as (
  input: Buffer,
) => { metadata(): Promise<{ width?: number }> };

let tmp: string;
const variant = (name: string, width: number) =>
  path.join(tmp, "public/_variants/images", `${name}.${width}.webp`);

beforeAll(() => {
  tmp = mkdtempSync(path.join(tmpdir(), "image-variants-"));
  mkdirSync(path.join(tmp, "public/images"), { recursive: true });
  copyFileSync(
    path.join(fixtures, "animated.webp"),
    path.join(tmp, "public/images/anim.webp"),
  );
  copyFileSync(
    path.join(fixtures, "small.png"),
    path.join(tmp, "public/images/small.png"),
  );
  copyFileSync(
    path.join(fixtures, "small.png"),
    path.join(tmp, "public/images/UPPER.PNG"),
  );
  execFileSync(process.execPath, [tsx, script], { cwd: tmp, stdio: "pipe" });
}, 60_000);

afterAll(() => {
  rmSync(tmp, { recursive: true, force: true });
});

test("animated WebP keeps its animation (#152)", () => {
  // animated WebP files carry an ANIM chunk
  expect(readFileSync(variant("anim.webp", 640)).includes("ANIM")).toBe(true);
});

test("images are never enlarged, but every width still gets a file", async () => {
  const { width } = await sharp(
    readFileSync(variant("small.png", 1200)),
  ).metadata();
  expect(width).toBe(300);
});

test("uppercase extensions are resized too (Linux CI is case-sensitive)", () => {
  expect(existsSync(variant("UPPER.PNG", 640))).toBe(true);
});

test("every next/image width is generated", () => {
  for (const width of [64, 128, 256, 384, 640, 828, 1200, 1920, 2560]) {
    expect(existsSync(variant("anim.webp", width))).toBe(true);
  }
});
