# 0037. `similar`: what counts as similar, the score, the page limit

- **Status:** Accepted
- **Date:** 2026-12-25
- **PRD refs:** §6.6, §7, D27
- **Amends:** [0018](0018-board-matching-and-fair-limit.md) (the `--limit`
  share) and [0016](0016-job-ids-and-search-memory.md) (search terms)

## Context

[ADR 0033](0033-navigator-scope.md) replaces `search` with `similar
<slug>` and makes the binary order the results. It leaves open what is
similar, how it is scored and which of possibly hundreds of pages are read.

## Decision

- **Sources:** the employer's first (its `portals/` config, its Greenhouse
  or Lever board, from the posting's URL or company), enabled or not; then
  those in `preferences.yml`. Adzuna and Remotive are searched with up to
  two phrases of the title; every other listing is read whole.
- **Related** jobs share a subject word of the title, or name one of the
  posting's requirement keywords in their title. A role word ("officer",
  "manager") needs the same grade beside it, unless the seed's title has no
  other kind. A keyword only in a description does not count (ADR 0018).
- **Score:** title up to 50 (shared words, role words a third of the
  weight), skills 5 each up to 25, grade 15 (next grade 8, else the same
  level word 10), location 10 (10 same, 5 overlapping or both remote). Same
  employer sorts first, then score, title, company, URL, ID.
- **One job once:** the saved posting, and a second source's listing of it
  or of another result (same title and employer, places that may be one),
  are dropped. Two IDs of one source stay two jobs.
- **Pages:** the 20 best are read; the rest are `unconfirmed` and say so.
  A `no_fetch` domain's pages are never requested. A page that cannot be
  read leaves the listing's answer. Unconfirmed jobs are not moved down.
- **A missing location** of the saved posting is taken from its own entry
  in the listing.
- `--limit` defaults to 20 and cuts the ordered list; there is no
  round-robin share between feeds any more. Seen IDs stay hidden unless
  `--include-seen`; `roles.exclude` and `companies.exclude` still apply.
  `roles.include` is not used: it is removed, and accepted and ignored like
  the other v2 settings.

## Consequences

- The same data gives the same bytes, and each point can be traced.
- Whole words only: "economist" does not find "Economics Analyst".
- A weak match at the same employer is listed above a strong one elsewhere.
- A posting with no requirement keywords is matched without skills.
