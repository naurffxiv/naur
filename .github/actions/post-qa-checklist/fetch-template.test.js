const { test } = require("node:test");
const assert = require("node:assert/strict");
const {
  extractTemplate,
  qaDocUrl,
  fetchTemplate,
} = require("./fetch-template");

const MARKED =
  "intro\n<!-- QA Checklist Template Start -->\n- [ ] step\n<!-- QA Checklist Template End -->\nafter";

const context = {
  serverUrl: "https://github.com",
  repo: { owner: "naurffxiv", repo: "naur" },
  payload: { repository: { default_branch: "main" } },
};

test("extractTemplate returns the text between the markers", () => {
  assert.equal(extractTemplate(MARKED), "- [ ] step");
});

test("extractTemplate handles CRLF line endings", () => {
  const result = extractTemplate(MARKED.replace(/\n/g, "\r\n"));
  assert.equal(result.replace(/\r/g, ""), "- [ ] step");
});

test("extractTemplate falls back to the Test Checklist Template heading", () => {
  assert.equal(
    extractTemplate("## Test Checklist Template\n- [ ] a\n## Next"),
    "- [ ] a",
  );
});

test("extractTemplate names the file when markers are missing", () => {
  assert.throws(() => extractTemplate("no markers"), /docs\/dev\/qa\.md/);
});

test("qaDocUrl builds the rendered default-branch link", () => {
  assert.equal(
    qaDocUrl(context),
    "https://github.com/naurffxiv/naur/blob/main/docs/dev/qa.md",
  );
});

test("fetchTemplate reads docs/dev/qa.md from the default branch", async () => {
  let args;
  const github = {
    rest: {
      repos: {
        getContent: async (a) => {
          args = a;
          return {
            data: { content: Buffer.from(MARKED).toString("base64") },
          };
        },
      },
    },
  };
  assert.equal(await fetchTemplate(github, context), "- [ ] step");
  assert.deepEqual(args, {
    owner: "naurffxiv",
    repo: "naur",
    path: "docs/dev/qa.md",
    ref: "main",
  });
});

test("fetchTemplate explains a missing file", async () => {
  const github = {
    rest: {
      repos: {
        getContent: async () => {
          throw Object.assign(new Error("Not Found"), { status: 404 });
        },
      },
    },
  };
  await assert.rejects(
    fetchTemplate(github, context),
    /docs\/dev\/qa\.md.*main|main.*docs\/dev\/qa\.md/,
  );
});
