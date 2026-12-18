const { test } = require("node:test");
const assert = require("node:assert/strict");
const postChecklist = require("./index");
const { BOT_MARKER } = require("../shared");

const QA_DOC =
  "<!-- QA Checklist Template Start -->\n- [ ] step\n<!-- QA Checklist Template End -->";

function run(comments) {
  const calls = { getContent: 0, created: [], failed: [] };
  const github = {
    paginate: async () => comments,
    rest: {
      issues: {
        listComments: () => {},
        createComment: async ({ body }) => calls.created.push(body),
        updateComment: async () => {},
      },
      repos: {
        getContent: async () => {
          calls.getContent++;
          if (!QA_DOC_PRESENT)
            throw Object.assign(new Error("x"), { status: 404 });
          return { data: { content: Buffer.from(QA_DOC).toString("base64") } };
        },
      },
    },
  };
  const context = {
    serverUrl: "https://github.com",
    repo: { owner: "naurffxiv", repo: "naur" },
    payload: {
      repository: { default_branch: "main" },
      pull_request: { number: 1, body: "- [x] Needs QA" },
    },
  };
  const core = { setFailed: (m) => calls.failed.push(m) };
  return postChecklist({ github, context, core }).then(() => calls);
}

let QA_DOC_PRESENT = true;

test("a live checklist is kept without reading qa.md, even if qa.md is broken", async () => {
  QA_DOC_PRESENT = false;
  const calls = await run([
    { id: 9, body: `my filled checklist ${BOT_MARKER}` },
  ]);
  assert.equal(calls.getContent, 0);
  assert.deepEqual(calls.failed, []);
});

test("a PR without a checklist gets one built from qa.md", async () => {
  QA_DOC_PRESENT = true;
  const calls = await run([]);
  assert.equal(calls.getContent, 1);
  assert.equal(calls.created.length, 1);
  assert.match(calls.created[0], /- \[ \] step/);
});
