# Privacy Policy

_Last updated: November 29, 2026_

This policy explains what data the NAUR FFXIV community collects through its Discord bots and services, and how we use it. It covers **Moddingway**, **Clearingway**, **Findingway**, and **Authingway** (the login service behind naurffxiv.com).

## Who we are

These bots and services are built and run by the volunteer staff of the NAUR FFXIV community. They are private tools that only operate in the NAUR Discord server and on naurffxiv.com. They are not offered to other servers.

## What we never collect

None of our bots or services collect your email address, password, IP address for tracking, payment information, presence or activity status, or the content of your Discord messages. We do not sell, rent, or share your data with anyone, and we do not use it for advertising.

---

## Moddingway (moderation bot)

**What it collects**

- **Your Discord user ID**, so moderation records can be linked to your account.
- **Join information**: when you join, the bot assigns the "non-verified" role and posts a message in a private staff log channel with your account creation date and account age.
- **Moderation records**: warnings, strikes, staff notes, temporary exiles, and ban status, along with the moderator who issued them and the reason given.
- **Ban appeal / ban form submissions**, if you submit one.

**Why**: only to moderate the NAUR Discord server, keep the community safe, and prevent spam and ban evasion.

**How long**: moderation records are kept for as long as they are useful for moderating the server. Strikes decay automatically over time, and temporary exiles are lifted automatically when they expire.

## Clearingway (clear and parse roles)

**What it collects**

- **The character name and world you enter** when you use `/clears` or the "Verify your clears" menu.
- **Public game data about that character**, looked up from [The Lodestone](https://na.finalfantasyxiv.com/lodestone/) and [FFLogs](https://www.fflogs.com/): encounter clears, parse percentiles, and achievements.

**Why**: to give you Discord roles for the content you have cleared and your parse results.

**How long**: Clearingway does not keep a database. It looks up your character at the moment you ask, assigns roles, and moves on. The roles stay on your Discord account until you remove them (for example with the "Remove" menu) or leave the server. Lookups may appear briefly in our server logs.

## Findingway (Party Finder listings)

**What it collects**

- **Public Party Finder listings** from [xivpf.com](https://xivpf.com/listings): the listing creator's character name and world, the duty, the party composition, and the listing description.

Findingway does not collect anything from Discord users. It only reposts listings that are already public.

**Why**: to post current Party Finder listings for high-end duties into NAUR Discord channels, and to produce aggregate statistics about common keywords in listing descriptions.

**How long**: listings shown in Discord are replaced every few minutes. Listing IDs and descriptions are kept for keyword statistics for about 32 days and then deleted automatically.

## Authingway (naurffxiv.com login)

**What it collects**

- **Your Discord user ID**, received from Discord when you choose to log in with Discord.
- **Your role IDs in the NAUR Discord server**, so we know which features you are allowed to use.
- **Login tokens and authorization records** for the NAUR services you sign in to.

Authingway does not request your email address or your list of servers.

**Why**: to let you sign in to NAUR websites and tools with your Discord account, and to control access based on your NAUR roles.

**How long**: login tokens expire automatically. Authorization records are kept while you continue to use NAUR services and can be removed on request.

## The naurffxiv.com website

**What it collects**

- **Anonymous page view statistics** through [GoatCounter](https://www.goatcounter.com/): the page you visited, the referring site, your browser and screen size, and your approximate country. GoatCounter does not use cookies and does not let us identify you.
- **A login session cookie**, only if you log in with Discord, so the site remembers that you are signed in.

**Why**: to see which guides are useful, and to keep you signed in.

**How long**: page view statistics are kept as aggregate counts. The session cookie is removed when you log out or it expires.

---

## Where data is stored and who can see it

Moddingway and Authingway data is stored in databases on servers operated by NAUR staff. Findingway's keyword statistics are stored in a separately hosted Redis database. Data is visible only to NAUR administrators and, for moderation data, to NAUR moderators. Join and moderation logs are posted in private, staff-only Discord channels.

All of our bots work through Discord, which is subject to [Discord's Privacy Policy](https://discord.com/privacy). Clearingway and Findingway also read public data from The Lodestone, FFLogs, and xivpf.com, which have their own privacy policies.

## Your choices

- You can leave the NAUR Discord server at any time. Our bots will stop collecting new data about you.
- You can stop using Clearingway, or remove your roles with its "Remove" menu.
- You can ask us what data we hold about you, or ask us to delete it, by contacting us below. We may keep a record of an active ban where it is needed to prevent ban evasion.

## Contact

Questions or requests: **Please email naurffxiv@gmail.com or open a ticket in our discord.**

## Changes

We may update this policy. Changes will be posted on this page with a new "Last updated" date.
