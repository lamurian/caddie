# 0034. Employer facts live in `findings/`, apart from `reviews/`

- **Status:** Accepted
- **Date:** 2026-12-25
- **PRD refs:** §6.2, §12.9, D23

## Context

A briefing needs the employer's funding, stability and recent news. The
agent gathers these and they go stale. `reviews/` is different: only the
user writes there, and it holds opinions. Mixing them would hide who said
what, and an agent could overwrite the user's notes.

Agents also invent facts, and not every harness has a web search.

## Decision

- Add `findings/<company-slug>.md`, tracked and ignored like the other
  workspace directories (ADR 0008, 0024). **Only `caddie` writes it;**
  `reviews/` stays user-only.
- `caddie finding add <company> --kind <kind> --source <url> --date <d>
  --quote "<words on the page>" "<one-line fact>"`. Kinds: `funding`,
  `stability`, `news`, `structure`, `hiring`.
- The binary fetches the source and **refuses the finding when the quote is
  not on the page**. If the page cannot be fetched, the finding is stored
  as `unchecked` and the briefing says so.
- A finding is stale after 30 days (`news`, `hiring`) or 180 days (the
  rest), counted from the day it was checked. Stale ones are marked, never
  deleted.
- `portals/<org>.yml` gains an optional `research:` list of official pages
  (budget, annual report, newsroom). Every harness starts from these, with
  or without a web search of its own.
- A portal whose terms forbid automated collection sets `no_fetch: true`
  and lists no `research:` pages. `finding add` does not request a source
  on its domain or subdomains: exit 7, nothing stored, and the user reads
  the page (PRD §3). No `posting` command requests it either (ADR 0033).
- Findings describe organisations. Never store facts about named private
  individuals, such as an interviewer's personal life.

## Consequences

- Facts are reused across postings at the same employer, with a source and
  a date the user can check.
- The quote check proves the words are on the page, not that the summary is
  fair or the page is right. The briefing always links the source.
- An employer without `research:` pages, on a harness without web search,
  gets "not researched" rather than a guess.
