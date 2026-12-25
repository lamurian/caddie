# 0035. Selection chances are bands; outcomes are logged

- **Status:** Accepted
- **Date:** 2026-12-25
- **PRD refs:** §6.2, §6.5, §12.10, D24, D26

## Context

The user wants to know how likely they are to reach the next round and to be
accepted. Nobody outside the employer knows the other applicants, so a
percentage would be invented, and each model would invent another one.

## Decision

- The agent lists each requirement as `must` or `desirable`, with a status
  (`met`, `partial`, `missing`, `unknown`) and the supporting line from
  `history/`. It also lists visa, family and career needs with a status.
- `caddie fit <slug>` **checks and computes**. Evidence not found in
  `history/` turns the status into `missing`. `met` scores 1, `partial` 0.5,
  anything else 0.
- **Next round**, from the share of `must` requirements covered: `strong`
  ≥ 85%, `competitive` ≥ 65%, `stretch` ≥ 40%, else `unlikely`.
- A missing **dealbreaker** (work permit, required licence, degree or
  language, or a `required` visa or family need) caps the band at `unlikely`, and the briefing names it.
- **Acceptance** is one band lower, never below `unlikely`, and is always
  labelled low confidence: interviews and rivals decide it.
- `caddie outcome add <slug> <stage>` appends to `.caddie/outcomes.jsonl`.
  Stages: `applied`, `test`, `interview`, `offer`, `accepted`, `rejected`,
  `withdrawn`, `no_reply`. `applied` stores the bands shown at the time
  and archives the posting.
- The user's own rate is shown as counts ("6 of 24 reached interview"),
  and only from 20 decided applications on. No percentage before that.

## Consequences

- The same requirement table always gives the same band. Models can still
  differ in how they read a requirement; the table shows it, so the user
  can correct it.
- **The thresholds are a starting guess, not research.** Logged outcomes
  are the evidence for changing them, in a new ADR.
- The band ignores what Caddie cannot see: internal candidates, rosters
  and nationality balance. The briefing says so when they may apply.
