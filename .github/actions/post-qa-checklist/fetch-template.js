const QA_DOC_PATH = "docs/dev/qa.md";

const TEMPLATE_MARKER_RE =
  /^<!-- QA Checklist Template Start -->([\s\S]*?)^<!-- QA Checklist Template End -->/im;
const TEMPLATE_HEADER_RE =
  /## Test Checklist Template\s*\n([\s\S]*?)(?=\n## |$)/;

function extractTemplate(content) {
  const template =
    content.match(TEMPLATE_MARKER_RE)?.[1]?.trim() ||
    content.match(TEMPLATE_HEADER_RE)?.[1]?.trim();
  if (!template) {
    throw new Error(
      `Could not find the QA template in ${QA_DOC_PATH}. It needs <!-- QA Checklist Template Start --> and <!-- QA Checklist Template End --> markers, or a '## Test Checklist Template' section.`,
    );
  }
  return template;
}

function qaDocUrl(context) {
  const { owner, repo } = context.repo;
  const branch = context.payload.repository.default_branch;
  return `${context.serverUrl}/${owner}/${repo}/blob/${branch}/${QA_DOC_PATH}`;
}

/**
 * Reads the QA checklist template from docs/dev/qa.md on the default branch,
 * so checklist edits take effect once they are merged.
 */
async function fetchTemplate(github, context) {
  const { owner, repo } = context.repo;
  const ref = context.payload.repository.default_branch;
  let data;
  try {
    ({ data } = await github.rest.repos.getContent({
      owner,
      repo,
      path: QA_DOC_PATH,
      ref,
    }));
  } catch (err) {
    if (err.status === 404) {
      throw new Error(`${QA_DOC_PATH} not found on ${ref}.`);
    }
    throw err;
  }
  return extractTemplate(Buffer.from(data.content, "base64").toString());
}

module.exports = { QA_DOC_PATH, extractTemplate, qaDocUrl, fetchTemplate };
