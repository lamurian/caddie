# 0041. Posting status after v3: applied from any open state, outcomes logged

- **Status:** Accepted
- **Date:** 2026-12-25
- **PRD refs:** §6.5, §12.3, §12.10
- **Amends:** [0011](0011-posting-state-machine.md) (the state machine and `move`)

## Context

ADR 0011 allowed `applied` only from `rendered`, let any open state become
`manual`, and moved files with `caddie move`. Since ADR 0033 Caddie fills no
form, so nothing is routed to a manual checklist, and a user may apply with
documents Caddie never rendered. ADR 0035 logs what happens afterwards.

## Decision

- **States:** `saved`, `tailored`, `rendered`, `applied`, `manual`.
- **Transitions:** `saved → tailored → rendered`, and `applied` from any of
  those three. `applied` and `manual` are final. `render` walks a `saved`
  posting through `tailored` to `rendered`.
- **`manual` is removed as a destination.** The value stays so that older
  files still parse; `follow-ups` reads `manual/`, and nothing writes to it.
- **`caddie outcome add <slug> <stage>` replaces `caddie move`.** Only the
  stage `applied` changes a status: it archives the posting, briefing,
  documents and emails to `applied/` and sets `follow_up_after`. For an old
  posting already in `applied/` or `manual/` it only logs the line.
- **Later stages** (`test`, `interview`, `offer`, `accepted`, `rejected`,
  `withdrawn`, `no_reply`) only append to `.caddie/outcomes.jsonl`. They need
  `applied` first, and nothing follows `accepted`, `rejected` or `withdrawn`.
- A change the rules do not allow is exit 6 and moves nothing.

## Consequences

- "I applied" always works on a saved posting, with or without documents.
- The frontmatter says whether it was sent; the log says how it went. The two
  are read together by `follow-ups` and `outcome stats`.
- An application cannot be un-applied by a command. A mistake is fixed by
  hand in the files and the log.
