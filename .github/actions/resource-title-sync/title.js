/**
 * Builds a Resource Request title: "[Resource] <fight> <rest>".
 * Pure so it can be unit tested with node --test (the ci-actions job in
 * .github/workflows/ci.yml shows the command).
 */

const PREFIX = "[Resource]";

// Drops `word` (case-insensitive) from the start of `text` if it is a whole word there.
function stripLeading(text, word) {
  const lower = text.toLowerCase();
  const target = word.toLowerCase();
  return lower === target || lower.startsWith(`${target} `)
    ? text.slice(word.length).trim()
    : text;
}

function buildResourceTitle({ title, fight, previousFight }) {
  let rest = stripLeading(title.trim(), PREFIX);
  if (previousFight) rest = stripLeading(rest, previousFight);
  rest = stripLeading(rest, fight);
  return [PREFIX, fight, rest].filter(Boolean).join(" ");
}

module.exports = { buildResourceTitle };
