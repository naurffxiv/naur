/**
 * Issue Auto-Labeler
 * Syncs GitHub Issue Form selections to labels.
 * Only manages labels defined in LABEL_MAPS; respects manual labels.
 */

const shared = require("../shared.js");

module.exports = async ({ github, context }) => {
  const body = context.payload.issue.body || "";
  const labels = [];

  // Parses the LABEL_MAPS input structured as:
  // { "Form Field Name": { "Option A": "Label A", "Option B": "Label B" } }
  const labelMaps = JSON.parse(process.env.LABEL_MAPS);

  // "Other" and "None" are dropdown options that carry no label.
  function getFormValue(label) {
    const value = shared.getFormValue(body, label);
    return value === "Other" || value === "None" ? null : value;
  }

  function getLabelsFromMap(map, rawValue) {
    if (!rawValue) return [];

    const foundLabels = [];

    for (const [key, label] of Object.entries(map)) {
      // Escape special characters in the key for regex
      const escapedKey = key.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
      // Match the key as a standalone segment delimited by start/end or commas, with optional whitespace
      const regex = new RegExp(`(^|,)\\s*${escapedKey}\\s*(,|$)`, "i");

      if (regex.test(rawValue)) {
        foundLabels.push(label);
      }
    }

    return foundLabels;
  }

  const allManagedLabels = new Set();

  for (const [fieldName, map] of Object.entries(labelMaps)) {
    Object.values(map).forEach((labelName) =>
      allManagedLabels.add(labelName.toLowerCase()),
    );

    const value = getFormValue(fieldName);
    const newLabels = getLabelsFromMap(map, value);
    labels.push(...newLabels);
  }

  const currentLabels = context.payload.issue.labels.map(
    (labelObj) => labelObj.name,
  );

  const toAdd = labels.filter(
    (labelName) =>
      !currentLabels.some((c) => c.toLowerCase() === labelName.toLowerCase()),
  );

  // Only remove labels we own that are no longer selected in the form
  const toRemove = currentLabels.filter((labelName) => {
    const lowerLabelName = labelName.toLowerCase();
    const isManaged = allManagedLabels.has(lowerLabelName);
    const isDesired = labels.some((d) => d.toLowerCase() === lowerLabelName);
    return isManaged && !isDesired;
  });

  if (toAdd.length > 0) {
    await github.rest.issues.addLabels({
      owner: context.repo.owner,
      repo: context.repo.repo,
      issue_number: context.payload.issue.number,
      labels: toAdd,
    });
    console.log("Added labels:", toAdd);
  }

  for (const label of toRemove) {
    try {
      await github.rest.issues.removeLabel({
        owner: context.repo.owner,
        repo: context.repo.repo,
        issue_number: context.payload.issue.number,
        name: label,
      });
      console.log("Removed stale label:", label);
    } catch (_e) {
      // Race condition
      console.log(`Label "${label}" already gone, skipping.`);
    }
  }

  if (toAdd.length === 0 && toRemove.length === 0) {
    console.log("No label changes required.");
  }
};
