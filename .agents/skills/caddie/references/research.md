# Employer facts, with their source

Used by [`briefing.md`](briefing.md) and [`details.md`](details.md). Only
`caddie finding add` stores a fact, and only if its quote is on the page.
`<company>` is the posting's company.

## 1. See what is known

```sh
caddie finding show "<company>"
```
It prints `findings`, `missing_kinds` and `research` (official pages).

## 2. Read pages for missing kinds

Do this for `funding`, `stability` and `news` in `missing_kinds`:

1. Open the pages in `research` with your page reader, or `curl -sL <url>`.
2. If you can search the web, you may also search for the employer.
3. Never open `mckinsey.com` or any page Caddie refused.

No page to read: this step is done. Go back to the file that sent you here;
the page will say "not researched". Never guess.

## 3. Store each fact

At most one fact per kind. Write about the organisation, never about a
private person.
```sh
caddie finding add "<company>" --kind funding --source <url> --date <YYYY-MM-DD> --quote "<5 or more words copied from the page>" "<one-line fact>"
```
- `--kind` is `funding`, `stability`, `news`, `structure` or `hiring`.
- `--date` is the date the page gives. No date on the page: skip the fact.
- Exit 7 `quote not on the page`: copy the exact words, retry once, else skip.
- `status: unchecked` in the output: tell the user it could not be checked.
- `status: stale` in `finding show`: say it is old, or check it again.

Then go back to the file that sent you here.
