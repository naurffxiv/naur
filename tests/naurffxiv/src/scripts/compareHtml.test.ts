import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { afterEach, beforeEach, expect, test } from "vitest";

// Runs scripts/compare-html.ts against two throwaway .next folders.
const root = path.resolve(import.meta.dirname, "../../../..");
const site = path.join(root, "services/naurffxiv");
const tsx = path.join(site, "node_modules/tsx/dist/cli.mjs");
const script = path.join(site, "scripts/compare-html.ts");

type Build = {
  id: string;
  css: string;
  js: string;
  moduleId: number;
  firstRow: number;
  metaFirst: boolean;
};

// the parts Next.js changes between builds, or after a component move
const before: Build = {
  id: "AAA",
  css: "0wb92mzo9yxc5",
  js: "0hgn_midtuzrj",
  moduleId: 40461,
  firstRow: 1,
  metaFirst: true,
};
const after: Build = {
  id: "BBB",
  css: "11rtpao16mc12",
  js: "0cz1d0mv5g_q7",
  moduleId: 99976,
  // hex row IDs that start with a letter, like a9
  firstRow: 0xa9,
  metaFirst: false,
};

type Content = {
  body?: string;
  payloadText?: string;
  goatcounter?: boolean;
  img?: string;
};

// markup copied from a real prerendered guide page, trimmed
function page(b: Build, c: Content = {}): string {
  const {
    body = "<p>Spread</p>",
    payloadText = "Lasts 10s",
    goatcounter = true,
    img = "a.640.webp",
  } = c;
  const meta = '<meta name="next-size-adjust" content=""/>';
  const r = (n: number) => (b.firstRow + n).toString(16);
  const payload =
    `0:{"b":"${b.id}"}\n` +
    `${r(0)}:"/_next/static/chunks/${b.js}.js"\n` +
    `${r(1)}:I[${b.moduleId},["$${r(0)}"],"Buff"]\n` +
    `${r(2)}:["$","p",null,{"children":"${payloadText}"}]\n` +
    // path reference into another row, as the buff appendix uses
    `${r(3)}:["$","div",null,{"style":"$${r(2)}:props:children"}]\n`;
  return [
    "<!DOCTYPE html><html><head>",
    `<link rel="stylesheet" href="/_next/static/chunks/${b.css}.css" data-precedence="next"/>`,
    `<link rel="preload" as="script" fetchPriority="low" href="/_next/static/chunks/${b.js}.js"/>`,
    goatcounter
      ? '<link rel="preload" href="https://gc.zgo.at/count.js" as="script"/>'
      : "",
    b.metaFirst ? meta : "",
    "<title>FRU</title>",
    b.metaFirst ? "" : meta,
    `<script src="/_next/static/chunks/${b.js}.js" async=""></script>`,
    `<script src="/_next/static/chunks/${b.js}x.js" noModule=""></script>`,
    "</head><body>",
    body,
    `<img alt="Vuln" src="/_variants/images/${img}"/>`,
    '<script id="_R_">(globalThis["TURBOPACK"] || (globalThis["TURBOPACK"] = [])).push({})</script>',
    "<script>(self.__next_f=self.__next_f||[]).push([0])</script>",
    `<script>self.__next_f.push([1,${JSON.stringify(payload)}])</script>`,
    "</body></html>",
  ].join("");
}

let tmp: string;

// writes a fake .next folder: server/app pages and the CSS they link to
function build(
  name: string,
  b: Build,
  pages: Record<string, Content>,
  css = ".a{color:red}",
) {
  const dir = path.join(tmp, name);
  for (const [file, content] of Object.entries(pages)) {
    const out = path.join(dir, "server/app", file);
    mkdirSync(path.dirname(out), { recursive: true });
    writeFileSync(out, page(b, content));
  }
  mkdirSync(path.join(dir, "static/chunks"), { recursive: true });
  writeFileSync(path.join(dir, "static/chunks", `${b.css}.css`), css);
  return dir;
}

function compare(a: string, b: string, env: NodeJS.ProcessEnv = {}) {
  return spawnSync(process.execPath, [tsx, script, a, b], {
    cwd: site,
    encoding: "utf8",
    env: { ...process.env, INIT_CWD: undefined, ...env },
  });
}

const twoPages = { "index.html": {}, "ultimate/fru.html": {} };

beforeEach(() => {
  tmp = mkdtempSync(path.join(tmpdir(), "compare-html-test-"));
});

afterEach(() => {
  rmSync(tmp, { recursive: true, force: true });
});

test("same pages from two builds report no changes", () => {
  const r = compare(
    build("before", before, twoPages),
    build("after", after, twoPages),
  );
  expect(r.stderr).toBe("");
  expect(r.status).toBe(0);
  expect(r.stdout).toContain("No changes in 2 pages.");
});

test("changed markup text is listed and shown", () => {
  const r = compare(
    build("before", before, twoPages),
    build("after", after, {
      "index.html": {},
      "ultimate/fru.html": { body: "<p>Stack</p>" },
    }),
  );
  expect(r.status).toBe(1);
  expect(r.stdout).toContain("ultimate/fru.html");
  expect(r.stdout).toMatch(/^-.*Spread/m);
  expect(r.stdout).toMatch(/^\+.*Stack/m);
});

test("changed CSS rule is shown", () => {
  const r = compare(
    build("before", before, twoPages),
    build("after", after, twoPages, ".a{color:blue}"),
  );
  expect(r.status).toBe(1);
  expect(r.stdout).toMatch(/^\+.*color:blue/m);
});

test("changed payload-only text is shown", () => {
  const r = compare(
    build("before", before, twoPages),
    build("after", after, {
      "index.html": {},
      "ultimate/fru.html": { payloadText: "Lasts 12s" },
    }),
  );
  expect(r.status).toBe(1);
  expect(r.stdout).toMatch(/^\+.*Lasts 12s/m);
});

test("page in only one build is listed", () => {
  const r = compare(
    build("before", before, twoPages),
    build("after", after, { ...twoPages, "savage/m1s.html": {} }),
  );
  expect(r.status).toBe(1);
  expect(r.stdout).toContain("savage/m1s.html");
});

test("folder without pages fails", () => {
  const empty = path.join(tmp, "empty");
  mkdirSync(empty);
  const r = compare(build("before", before, twoPages), empty);
  expect(r.status).toBe(2);
  expect(r.stderr).toContain("no pages");
  expect(r.stdout).not.toContain("No changes");
});

test("relative paths resolve from INIT_CWD", () => {
  build("before", before, twoPages);
  build("after", after, twoPages);
  const r = compare("before", "after", { INIT_CWD: tmp });
  expect(r.status).toBe(0);
});

test("goatcounter preload and image src stay in the output", () => {
  const r = compare(
    build("before", before, twoPages),
    build("after", after, {
      "index.html": {},
      "ultimate/fru.html": { goatcounter: false, img: "b.640.webp" },
    }),
  );
  expect(r.status).toBe(1);
  expect(r.stdout).toContain("gc.zgo.at");
  expect(r.stdout).toContain("b.640.webp");
});
