# How to file and track Resource Requests on GitHub

## What this guide covers

To ask for a guide or resource page to be added, updated, or fixed, you fill in a **Resource Request** form on GitHub. Your request then shows up on the **NAUR CM** board, where the team tracks it until it's done.

You don't need to know git, code, or the command line. Everything here happens in your web browser on github.com.

This guide is for anyone on the content (CM) side who wants to request a change, or pick one up and track it to the end.

## Before you start

You need a free GitHub account and access to the NAUR organization and its CM board. You only set this up once.

1. **Make a GitHub account.** Go to [github.com/signup](https://github.com/signup) and follow the steps. Pick a username people on the team will recognize.
2. **Send your GitHub username to a CM lead.** Ask them to add you to the [naurffxiv](https://github.com/naurffxiv) organization and give you write access to the [NAUR CM board](https://github.com/orgs/naurffxiv/projects/13).
3. **Accept the invite.** GitHub emails you an invitation to join naurffxiv. Click the link in it and choose **Join**. It also appears at [github.com/notifications](https://github.com/notifications).
4. **Check you can see the board.** Open the [NAUR CM board](https://github.com/orgs/naurffxiv/projects/13). If it says the page isn't found, you aren't added yet: go back to your CM lead.

Step 2 matters. Without write access to the board, you can still file a request, but it may not appear on the board.

## Filing a Resource Request

One request is one change, for one fight. If you want three separate things done, file three requests.

1. Go to [github.com/naurffxiv/naur/issues/new/choose](https://github.com/naurffxiv/naur/issues/new/choose).
2. Find **Resource Request** in the list and click **Get started**.
3. Fill in the **title**. It already starts with `[Resource]`. After that, type a short summary of the change, e.g. `Update tower strat`. Don't type the fight name: it's added for you (see the next section).
4. Fill in the fields described in the table below.
5. Click **Create** at the bottom. If you can't click it, a required field is still empty.

| Field | Required | What to put |
| --- | --- | --- |
| Request Type | Yes | **New**: a page or guide that doesn't exist yet. **Update**: refresh content, new strats, new images. **Fix**: a typo, a broken link, or wrong information. **Other**: none of these. |
| Format | Yes | **Website Quick Guide**: the fight's main page on the site. **Website Written Guide**: a long, step-by-step guide. **Discord Quick Guide**: the fight's main guide on Discord. **Visual Guide**: videos, raidplans, slides, cheat sheets or strategy boards. |
| Content Category | Yes | The kind of content: Ultimate, Savage, Savage Alliance, Extreme, Criterion, Chaotic, Quantum, or Other. |
| Target Fight / Page | Yes | The fight's short name, e.g. `M4S`, `DSR`, `UWU`. Use the name people on the team already use. |
| Task Description | Yes | What should change, and where. Paste links to the page, your source (a video, a raidplan, a Discord message), and any images. You can drag and drop screenshots into this box. |
| Task Difficulty | No | Your best guess at the effort. **Easy**: under an hour, text or link changes. **Medium**: rework a section or add images. **Hard**: a whole new page or written guide. Leave it blank if you aren't sure. |

A good Task Description lets someone else do the work without asking you questions. Say exactly which section is wrong, what it should say instead, and link your source.

## What happens after you submit

Within about a minute, GitHub does three things for you. You don't need to do any of them by hand.

- **The fight is added to the title.** `[Resource] Update tower strat` becomes `[Resource] M4S Update tower strat`, using what you put in Target Fight / Page. Refresh the page to see it.
- **Labels are added.** Labels are the colored tags on the right side of the request. Your dropdown answers each become one: for example `Resource: Update`, `Resource: Website Quick Guide`, `Content: Savage` and `Task Difficulty: Easy`. Every request also gets `Resource Updates`. An answer of Other, or a blank Task Difficulty, adds no label.
- **It's added to the NAUR CM board.** It shows up on the [NAUR CM board](https://github.com/orgs/naurffxiv/projects/13), where the team picks up work.

The title and labels are updated by small automatic scripts called **workflows**. They run every time a request is created or edited.

## The NAUR CM board

The [NAUR CM board](https://github.com/orgs/naurffxiv/projects/13) shows every resource request as a card in a column. The column is the card's **Status**: where the work is right now. On this board, cards are moved by hand: drag a card to another column, or open it and change Status on the right.

| Status | Meaning | Who moves it here |
| --- | --- | --- |
| Backlog | Filed, not yet looked at or planned. | The board, for new requests (to confirm with a CM lead) |
| To do | Accepted and ready for someone to pick up. | A CM lead |
| In progress | Someone is working on it. | Whoever picked it up |
| In review | The work is done and waiting for someone to check it. | Whoever did the work |
| Change requested | The reviewer wants changes before it's accepted. | The reviewer |
| Approved | The reviewer is happy; it's ready to go live. | The reviewer |
| Done | Live on the site or on Discord. | Whoever published it |

```mermaid
flowchart LR
    Backlog --> todo["To do"] --> prog["In progress"] --> review["In review"] --> Approved --> Done
    review -- "reviewer asks for changes" --> changes["Change requested"]
    changes -- "changes made" --> review
```

Most requests go straight along the top row. Only a reviewer's request for changes sends one down to Change requested, and from there it goes back to In review.

Each card also has **Priority** (Blocker, High, Medium, Low) and **Size** (XS, S, M, L, XL). A CM lead usually sets these when planning.

### Finding your request

- On the board, type the fight name (e.g. `M4S`) in the **Filter** box at the top.
- Or open the [list of resource requests](https://github.com/naurffxiv/naur/issues?q=is%3Aissue+label%3A%22Resource+Updates%22) in the repository.
- Click a card to open the full request: description, labels, and comments.

### Picking up a request

1. Open the card and click **Assignees**, then pick yourself. This tells everyone it's yours.
2. Move the card to **In progress**.
3. Post progress, questions and links as comments on the request, so they're all in one place.
4. When you're done, move it to **In review** and leave a comment saying what to check.
5. If changes are requested, make them and move it back to **In review**.
6. Once it's approved and live, move it to **Done** and click **Close issue** at the bottom of the request.

## Editing a request

You can change a request after submitting it. Open it, click the **…** menu at the top right of the first post, and choose **Edit**.

The form turns into plain text when you edit it. Each answer sits under a heading that starts with `###`, like this:

```markdown
### Target Fight / Page

M4S
```

- **Change only the line under the heading.** Don't change or delete the `###` heading lines. The automations look for them by name.
- **Changing the fight:** replace the fight under `### Target Fight / Page` and save. The title updates to the new fight, e.g. `[Resource] M4S …` becomes `[Resource] M3S …`.
- **Changing a dropdown answer:** type one of the options from the form exactly, e.g. `Fix` or `Website Written Guide`. The labels update to match.
- **Changing the title:** click **Edit** next to the title. Keep `[Resource] <fight>` at the start; if you delete it, it's put back.

For new information, such as a better source or an extra screenshot, a comment is usually better than editing the first post. Everyone watching the request gets notified of it.

## Troubleshooting

Most problems come from missing access or from editing the `###` headings. If nothing here helps, comment on the request and mention a CM lead by typing `@` and their GitHub username.

| Problem | What to do |
| --- | --- |
| The NAUR CM board says the page isn't found. | You haven't been added yet, or haven't accepted the invite. See [Before you start](#before-you-start). |
| Resource Request isn't in the list of forms. | Make sure you're on [the naurffxiv/naur new issue page](https://github.com/naurffxiv/naur/issues/new/choose). If it's still missing, tell a CM lead. |
| The **Create** button is greyed out. | A required field is empty. Scroll up and look for a field marked in red. |
| The fight wasn't added to the title. | Wait a minute and refresh. If it's still missing, check that the request has the `Resource Updates` label and that the `### Target Fight / Page` heading is there with an answer under it. You can also fix the title by hand. |
| The title shows the old fight after an edit. | Fix the title by hand: click **Edit** next to it. |
| Labels don't match the answers. | Check the answer under each `###` heading is spelled exactly as one of the form's options. |
| A label you added by hand disappeared. | Labels that come from the form follow the form's answers, and are reset when the request is edited. Change the answer in the form text instead. |
| The request isn't on the board. | Ask a CM lead to add it, and check you have write access to the board. |
| You picked the wrong form. | Close the request with a comment saying so, and file a new Resource Request. |

## Glossary

| Term | Meaning |
| --- | --- |
| Assignee | The person working on a request. Shown on the right of the request and on its card. |
| Board / Project | A page of cards in columns for tracking work. Ours is the NAUR CM board. |
| Card | One request as it appears on the board. Clicking it opens the request. |
| Close | Mark a request finished. A closed request stays searchable and can be reopened. |
| Comment | A message under a request. Use comments for updates and questions. |
| Form / Template | The page of fields you fill in to file a request. Ours is Resource Request. |
| Issue | GitHub's name for a request or ticket. A Resource Request is an issue. |
| Label | A colored tag on a request, used to filter and sort. Most are added for you. |
| Mention | Typing `@` and a username in a comment to notify that person. |
| Pull request (PR) | A proposed change to the site's files, reviewed before it goes live. Usually made by whoever does the work, not the requester. |
| Repository (repo) | The project's home on GitHub: [naurffxiv/naur](https://github.com/naurffxiv/naur). Requests are filed here. |
| Status | Which column a card is in on the board, e.g. In progress. |
| Workflow | An automatic script on GitHub, e.g. the one that adds the fight to the title. |
