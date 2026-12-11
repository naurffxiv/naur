/**
 * Resource Title Sync
 * Keeps Resource Request issue titles in the form "[Resource] <Fight> <title>",
 * swapping the fight when the "Target Fight / Page" answer is edited.
 */

const { getFormValue, repoParams } = require("../shared.js");
const { buildResourceTitle } = require("./title");

const FIGHT_FIELD = "Target Fight / Page";

module.exports = async ({ github, context }) => {
  const { issue, changes } = context.payload;

  const fight = getFormValue(issue.body, FIGHT_FIELD);
  if (!fight) {
    console.log(`No "${FIGHT_FIELD}" answer found, skipping.`);
    return;
  }

  const title = buildResourceTitle({
    title: issue.title,
    fight,
    previousFight: getFormValue(changes?.body?.from, FIGHT_FIELD),
  });

  if (title === issue.title) {
    console.log("Title already up to date.");
    return;
  }

  await github.rest.issues.update({
    ...repoParams(context),
    issue_number: issue.number,
    title,
  });
  console.log(`Title updated: "${issue.title}" -> "${title}"`);
};
