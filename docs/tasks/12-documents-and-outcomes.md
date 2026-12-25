# 12. Documents and outcomes

- **Status:** In progress
- **PRD milestone:** M9

## Goal

Emails are verified like letters, and every application's outcome is logged.

## Inputs

PRD §6.4–§6.5, §12.10; ADRs [0035](../adr/0035-fit-bands-and-outcomes.md),
[0004](../adr/0004-fidelity-check.md), [0027](../adr/0027-follow-ups.md)

## Scope and Definition of Done

### 12.1 Emails
- [ ] `emails/` exists like the other workspace directories.
- [ ] `verify emails/<slug>-<kind>.md` finds the posting for the kinds in
      PRD §6.4, uses its answers, and accepts a `Subject:` first line.
      Another kind is exit 2.

### 12.2 Outcomes replace `move`
- [ ] `outcome add|list|stats` follow ADR 0035 and PRD §7, §12.10.
- [ ] `outcome add <slug> applied` archives the posting with its briefing,
      documents and emails, from any state before `applied`, all or nothing.
      It stores the bands in `.caddie/fit/<slug>.json` when present.
- [ ] `move`, `posting steps` and `handoff/` are gone. `render` prints the
      PDF path only. v2 files in `manual/` and `applied/` still show in
      `follow-ups`.
- [ ] The user's own rate appears only from 20 decided applications.
- [ ] `follow-ups` skips postings whose last outcome ends the process.
