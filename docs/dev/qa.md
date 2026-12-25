# QA process

For developers opening a PR that needs testing, code reviewers, and QA team members. Covers when QA applies, what the bot checks, and how a QA-gated PR gets approved.

## When QA applies

Check **Needs QA** in the PR description when the change has behaviour someone can test. Leave it unchecked for docs, typos and simple refactors. The `skip-qa-ci` label turns off all QA automation, including the `QA Approval Gate` job. That check is required, so a PR with the label can't merge without a ruleset bypass. To merge, remove the label, then push a commit or edit the PR description so the gate runs.

## The flow

1. Open the PR as a Draft and check **Needs QA**. The bot posts the QA checklist as a comment.
2. Replace the template examples with 1 to 3 steps specific to your change, and test them yourself.
3. Mark the PR ready for review. The bot validates the checklist.
4. A developer reviews the code. When they approve, the bot requests a review from the QA team.
5. A QA team member tests the change and approves.
6. Merge once the `QA Approval Gate` check passes and the other merge rules are met.

```mermaid
flowchart TD
    Open([Developer opens PR as Draft]) --> Needs{Needs QA<br/>checked?}
    Needs -->|No| Review
    Needs -->|Yes| Post[Bot posts QA checklist]
    Post --> Fill[Developer fills in checklist<br/>and tests the change]
    Fill --> Ready[Developer marks PR<br/>ready for review]
    Ready --> Validate[Bot validates checklist]
    Validate --> Valid{Checklist present,<br/>examples replaced,<br/>all boxes checked?}
    Valid -->|Yes| Review[Code review]
    Valid -->|No| HasApproval{PR already<br/>approved?}
    HasApproval -->|No| Draft[Bot comments and converts<br/>PR back to Draft]
    Draft --> Fill
    HasApproval -->|Yes| Fail[Bot comments and fails<br/>the check; PR stays ready]
    Fail --> Push[Developer fixes checklist, then pushes<br/>or edits the PR description]
    Push --> Validate
    Review -->|Changes requested| Fix[Developer pushes fixes]
    Fix --> Review
    Review -->|Approved| NeedsQA{Needs QA<br/>checked?}
    NeedsQA -->|No| Merge([Merge])
    NeedsQA -->|Yes| RequestQA[Bot requests<br/>QA team review]
    RequestQA --> QA{QA team tests}
    QA -->|Issues found| Fix
    QA -->|Approved| Merge
```

Pushing a commit while **Needs QA** is checked also re-runs validation. A merge still needs the other rules in the [PR process](workflow.md#merging).

## What the bot checks

When a PR with **Needs QA** checked is marked ready, validation fails if the checklist is missing, still holds the template examples, or has unchecked boxes. On failure the bot posts a "QA Validation Failed" comment and converts the PR back to Draft. If the PR already has an approval, it leaves the PR ready and fails the check instead, so an approved PR is never demoted.

Validation re-runs when you push a commit or edit the PR description while the PR is not a Draft. Editing only the checklist comment does not re-run it.

If you find a bug while testing your own change, convert the PR back to Draft, fix it, and comment on what broke.

## The QA Approval Gate

`QA Approval Gate` is a required status check on `main`. On a PR with **Needs QA** checked it passes only with both:

- an approval from a QA team member;
- an approval from a developer (the code review).

Approvals from QA or content-management team members never count as the developer approval, so two QA approvals do not pass it. On a PR without **Needs QA** it passes immediately. The logic is in `.github/actions/check-qa-approval/index.js`.

## For code reviewers

Before approving, check that:

- the test steps are specific, not "tested it, works";
- the edge cases make sense for this change.

If a scenario is missing, comment "Also test: X". Don't approve a vague checklist.

## For QA team members

### When Assigned to a PR

1. Check out the PR branch locally:

   **Option A, [GitHub CLI](https://cli.github.com/) (recommended)**:

   ```bash
   gh pr checkout <PR_NUMBER>
   ```

   <!-- markdownlint-disable MD033 -->
   <details>
   <summary>Option B, plain Git</summary>

   ```bash
   git fetch origin pull/<PR_NUMBER>/head:pr/<PR_NUMBER>
   git checkout pr/<PR_NUMBER>
   ```

   </details>
   <!-- markdownlint-enable MD033 -->

2. Review the developer's test checklist in the PR comments to understand:
   - What feature was implemented
   - How the developer tested it
   - What edge cases were considered

   > If the checklist is vague or missing steps, ping the developer before testing. Don't guess at intent.

3. Run your own tests based on the checklist:
   - Follow the developer's test steps
   - Test additional scenarios relevant to the feature
   - Test on the platforms listed below

4. Leave a detailed comment on the PR with:
   - What specific actions you performed
   - What platforms/environments you tested on
   - Any issues found, or confirmation that everything works

### Testing platforms

- `naurffxiv` (web): Chrome, Firefox, Safari.
- Discord bots (`moddingway`, `findingway`, `clearingway`): test in the testing Discord server.
- APIs (`moddingway_api`, `authingway`): test with API calls.

Approve if everything works. Otherwise request changes and say what failed.

## Checklist template

The QA checklist template lives in this document, in the section below. The QA bot copies it into every PR that has **Needs QA** checked.

In the raw file, the template sits between two comment lines, `QA Checklist Template Start` and `QA Checklist Template End`. They don't show on the rendered page; they tell the bot where the template starts and ends. To change the template, edit the text between them in a PR reviewed by the QA lead, and keep both lines. Without them, the bot falls back to the `## Test Checklist Template` heading and copies everything up to the next `##` heading. The bot reads this file from `main`, so a change takes effect once it is merged.

<!-- Keep the two marker lines below. Edit the template between them. -->
<!-- This template is used for the QA checklist posted in PRs when "Needs QA" is checked. -->

<!-- QA Checklist Template Start -->

## Test Checklist Template

**Feature**: [Name]
**Goal**: [One sentence: what user problem does this solve?]

### How to Test (Replace these examples with 1-3 specific steps)

1. [Example: "Run `/exile user:@Bad_User duration:1d reason:test` as a moderator"]
2. [Example: "Verify Bad_User now has the Exiled role"]
3. [Example: "Verify Bad_User received a DM from the bot"]

**Expected Result**: [What should happen?]

### Edge Cases to Verify (Pick 1-2 that matter for YOUR feature)

- [ ] [Example: "Non-moderator cannot run command (should show error)"]
- [ ] [Example: "Empty reason shows 'Please provide a reason' message"]
- [ ] [Delete examples above and add your own]

---

**Dev Self-Check**:

<!-- You NEED to check those for the checklist to pass -->

- [ ] I tested the happy path above
- [ ] I tested at least one edge case
- [ ] No console errors and/or warnings

<!-- QA Checklist Template End -->

## Troubleshooting

**I checked Needs QA but no checklist appeared.** Open the "Post QA Checklist" run in the PR's checks. It fails with a message naming this file if the file is missing on `main`, or if both the markers and the `## Test Checklist Template` heading are gone.

**Can I uncheck Needs QA?** Yes. The bot archives the checklist comment in place, and re-checking restores it. To start over instead, check "Request a fresh template" in the archived comment before re-checking **Needs QA**.

**QA found a bug.** Fix it, re-test, and update the checklist if needed. Once the code reviewer re-approves, the bot requests QA review again.

## Files

| Part              | File                                          |
| ----------------- | --------------------------------------------- |
| Workflow          | `.github/workflows/qa-checklist.yml`          |
| Checklist poster  | `.github/actions/post-qa-checklist/`          |
| Validator         | `.github/actions/validate-qa-checklist/`      |
| QA review request | `.github/actions/request-qa-review/index.js`  |
| Approval gate     | `.github/actions/check-qa-approval/index.js`  |
| Shared helpers    | `.github/actions/shared.js`                   |
| Board sync        | `.github/workflows/sync-pr-ticket-status.yml` |
| Needs QA checkbox | `.github/pull_request_template.md`            |
