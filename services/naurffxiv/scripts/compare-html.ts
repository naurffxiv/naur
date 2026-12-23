import { spawnSync } from "child_process";
import fs from "fs";
import os from "os";
import path from "path";

/*
  compares every prerendered page between two builds, to prove a refactor
  doesn't change what readers get. See README "Comparing Built HTML".

  CSS is inlined because a class can stay in the markup while its CSS
  disappears; the hydration payload is kept because tooltips only exist there
*/

class InputError extends Error {}

const CHUNK = /\/_next\/static\/chunks\/[\w-]+\.(\w+)/g;

function attr(tag: string, name: string): string | undefined {
  return tag.match(new RegExp(`\\s${name}="([^"]*)"`))?.[1];
}

// the payload is a list of rows ("<hex id>:<value>"); module and row IDs
// are renumbered when code moves, so they're dropped or replaced
function cleanPayload(chunks: string[]): string {
  return chunks
    .join("")
    .split("\n")
    .map((row) => row.replace(/^[0-9a-f]*:/, ""))
    .filter(
      (row) =>
        !row.startsWith('"/_next/static/chunks/') &&
        !row.startsWith("I[") &&
        !row.startsWith("HL["),
    )
    .map((row) =>
      row
        .replace(/"b":"[^"]*"/g, '"b":"[build]"')
        // "$<id>" or "$<id>:<path>"; a prefix (L, @...) is never a hex digit
        .replace(/"\$([@A-Zg-z]?)[0-9a-f]+(?=[":])/g, '"$$$1#')
        .replace(CHUNK, "/_next/static/chunks/[hash].$1")
        .replaceAll('["$",', '\n["$",'),
    )
    .join("\n");
}

function cleanPage(html: string, nextDir: string): string {
  const payload: string[] = [];

  const markup = html
    .replace(/<script\b([^>]*)>([\s\S]*?)<\/script>/g, (tag, attrs, body) => {
      const push = body.match(/^self\.__next_f\.push\(([\s\S]*)\)$/);
      if (push) {
        const [type, chunk] = JSON.parse(push[1]) as [number, string?];
        if (type === 1 && chunk) payload.push(chunk);
        return "";
      }
      if (
        body.startsWith("(self.__next_f") ||
        body.startsWith('(globalThis["TURBOPACK"]') ||
        attr(` ${attrs}`, "src")?.startsWith("/_next/static/")
      ) {
        return "";
      }
      return tag;
    })
    .replace(/<link\b[^>]*>/g, (tag) => {
      const href = attr(tag, "href");
      if (!href?.startsWith("/_next/static/")) return tag;
      const rel = attr(tag, "rel");
      const as = attr(tag, "as");
      if (as === "script" || as === "style" || rel === "modulepreload") {
        return "";
      }
      if (rel === "stylesheet") {
        const file = path.join(nextDir, href.slice("/_next/".length));
        if (!fs.existsSync(file)) throw new InputError(`missing ${file}`);
        return `<style data-file="[css]">${fs.readFileSync(file, "utf8")}</style>`;
      }
      return tag;
    })
    .replace('<meta name="next-size-adjust" content=""/>', "")
    .replace(CHUNK, "/_next/static/chunks/[hash].$1");

  const lines = (s: string): string =>
    s.replace(/>/g, ">\n").replace(/}/g, "}\n");
  return `${lines(markup)}\n<!-- payload -->\n${cleanPayload(payload)}\n`;
}

function pages(nextDir: string): string[] {
  const app = path.join(nextDir, "server/app");
  const found = fs.existsSync(app)
    ? fs
        .readdirSync(app, { recursive: true, encoding: "utf8" })
        .filter((f) => f.endsWith(".html"))
        .map((f) => f.split(path.sep).join("/"))
    : [];
  if (found.length === 0) {
    throw new InputError(`${nextDir}: no pages in server/app`);
  }
  return found;
}

function compare(dirs: string[]): number {
  const lists = dirs.map(pages);

  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), "compare-html-"));
  try {
    ["before", "after"].forEach((side, i) => {
      for (const page of lists[i]) {
        const out = path.join(tmp, side, page);
        fs.mkdirSync(path.dirname(out), { recursive: true });
        const html = fs.readFileSync(path.join(dirs[i], "server/app", page));
        fs.writeFileSync(out, cleanPage(html.toString("utf8"), dirs[i]));
      }
    });

    const git = spawnSync(
      "git",
      [
        "-c",
        "core.autocrlf=false",
        "diff",
        "--no-index",
        "--no-renames",
        "--no-ext-diff",
        "--stat",
        "-p",
        "before",
        "after",
      ],
      { cwd: tmp, stdio: "inherit" },
    );
    // both folders are ours, so exit 1 always means differences
    if (git.status === 0) {
      console.log(`No changes in ${new Set(lists.flat()).size} pages.`);
      return 0;
    }
    if (git.status === 1) return 1;
    throw new InputError(`git diff failed (${git.error ?? git.status})`);
  } finally {
    fs.rmSync(tmp, { recursive: true, force: true });
  }
}

function run(cmd: string, args: string[]): void {
  const r = spawnSync(cmd, args, { stdio: "inherit" });
  if (r.status !== 0) {
    throw new InputError(`${cmd} ${args.join(" ")} failed`);
  }
}

// with no folders: build origin/main in a temporary worktree, build this
// branch, compare, then remove the worktree
function compareWithMain(): number {
  // pnpm sets npm_execpath to its own script; pnpm.cmd can't be spawned on
  // Windows without a shell
  const pnpmJs = process.env["npm_execpath"];
  if (!pnpmJs) throw new InputError("run this through pnpm compare:html");
  const pnpm = (...args: string[]): void =>
    run(process.execPath, [pnpmJs, ...args]);
  const root = spawnSync("git", ["rev-parse", "--show-toplevel"], {
    encoding: "utf8",
  }).stdout.trim();
  const main = fs.mkdtempSync(path.join(os.tmpdir(), "compare-html-main-"));

  run("git", ["fetch", "origin"]);
  run("git", ["worktree", "add", "--detach", main, "origin/main"]);
  try {
    // next build directly, so turbo can't replay a cached build
    pnpm("-C", main, "install", "--frozen-lockfile");
    pnpm("-C", main, "--filter", "naurffxiv", "exec", "next", "build");
    pnpm("-C", root, "install");
    pnpm("-C", root, "--filter", "naurffxiv", "exec", "next", "build");
    const site = "services/naurffxiv/.next";
    return compare([path.join(main, site), path.join(root, site)]);
  } finally {
    spawnSync("git", ["worktree", "remove", "--force", main]);
    fs.rmSync(main, { recursive: true, force: true });
  }
}

function main(args: string[]): number {
  if (args.length === 0) return compareWithMain();
  if (args.length !== 2) {
    throw new InputError(
      "usage: pnpm compare:html [<before .next folder> <after .next folder>]",
    );
  }
  // pnpm sets INIT_CWD to the folder the command was run from
  const base = process.env["INIT_CWD"] ?? process.cwd();
  return compare(args.map((a) => path.resolve(base, a)));
}

try {
  process.exitCode = main(process.argv.slice(2));
} catch (e) {
  if (!(e instanceof InputError) && !(e instanceof SyntaxError)) throw e;
  console.error(e.message);
  process.exitCode = 2;
}
