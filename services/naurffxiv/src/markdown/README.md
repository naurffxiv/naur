# Guide pages

For developers adding or moving guide pages. Covers how a file in this folder becomes a page, and how the Quick Links sidebar is built. This may change with the CMS.

The code is in [`src/app/[difficulty]/[[...slug]]`](<../app/[difficulty]/[[...slug]]>).

## Add a page

1. Add the `.mdx` file to a difficulty folder, for example `ultimate/my-guide.mdx`.
2. Add an entry to that folder's `_meta.json`:

   ```json
   {
     "my-guide": {
       "index": "my-guide.mdx"
     }
   }
   ```

The page is now at `/ultimate/my-guide`. The entry's key sets the URL, not the file name. A file without an entry has no page.

Keep one `_meta.json` per difficulty folder. The code also reads nested ones, but no guide uses them.

A new difficulty folder also has to be added to `markdownFolders` in [`src/config/constants.ts`](../config/constants.ts).

## `_meta.json` keys

| Key       | Required | Meaning                                                                |
| --------- | -------- | ---------------------------------------------------------------------- |
| `index`   | Yes      | Path to the `.mdx` file, relative to the `_meta.json`.                 |
| `title`   | No       | Page and sidebar title. Defaults to `title` in the file's frontmatter. |
| `order`   | No       | Sidebar position. Defaults to `order` in the frontmatter, then 0.      |
| `groups`  | No       | Sidebar headings the page sits under, outermost first.                 |
| `sidebar` | No       | Extra sidebar links. See [Add a link by hand](#add-a-link-by-hand).    |

These names are reserved, so they can't be used in a URL.

Any other key is a nested page. This makes `/extreme/my-fight` and `/extreme/my-fight/guide`:

```json
{
  "my-fight": {
    "index": "dawntrail/my-fight.mdx",
    "guide": {
      "index": "dawntrail/guides/my-fight_guide.mdx"
    }
  }
}
```

## Quick Links sidebar

The sidebar lists pages at the same level of `_meta.json` as the current page:

- If the current page has `groups`, it lists the pages that share at least one group with it.
- If it has none, it lists the pages that also have none.

Pages are sorted by group name, then `order`, then title. A group name that starts with two characters and a hyphen, such as `00-AAC Heavyweight`, is sorted by its full name and shown without the prefix.

Outer groups that every listed page shares are not shown. With these entries, the sidebar shows "Category A" and "Category B" but not "shared":

```json
{
  "page-a": {
    "index": "page-a.mdx",
    "groups": ["shared", "Category A"]
  },
  "page-b": {
    "index": "page-b.mdx",
    "groups": ["shared", "Category B"]
  }
}
```

### Add a link by hand

Use `sidebar` for a page at another level, such as a parent page:

```json
{
  "my-fight": {
    "index": "my-fight.mdx",
    "guide": {
      "index": "guide/my-fight/index.mdx",
      "sidebar": [{ "type": "mdx", "slug": "/ultimate/my-fight" }]
    }
  }
}
```

With `"type": "mdx"`, the title, order and groups come from the linked page unless the entry sets them. With any other type, set `title` yourself.

## Move a page

Add the old and new URLs to [`redirects.json`](redirects.json) so old links keep working:

```json
{
  "/ultimate/old-name": "/ultimate/new-name"
}
```
