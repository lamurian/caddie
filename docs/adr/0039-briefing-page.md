# 0039. The briefing page: slots, gates and staleness

- **Status:** Accepted
- **Date:** 2026-12-25
- **PRD refs:** §6.2, §7, D22

## Context

PRD §6.2 gives the page's order and the verdict rules. It does not say how
the agent's own lines survive a rerun or stay honest, what happens when the
fit table leaves out a need, or when a saved result is too old.

## Decision

- **Gates.** `visa.sponsorship: required` with no visa need in the fit table
  is an unknown visa need. A `family.needs` entry the table does not name,
  in the same words, is unknown. A need the preferences mark `required` is
  required whatever the table says. A missing required career need counts as
  a missing dealbreaker, as `caddie fit` already caps the band for it.
- **Closed** also means a deadline before today, whatever was recorded.
- **Slots.** Four one-line places of at most 160 characters: `career`,
  `leverage`, `documents`, `contact`. A rerun keeps their text. It refuses
  (exit 7, nothing written) broken or unknown markers, a longer text, or a
  number that is in no input and nowhere else on the page. `90k` and
  `90,000` are the same number.
- **Out of date.** A fit or salary file older than the posting file, by
  modification time, is named on the page with the command to rerun.
- **Missing findings** are not an error: "not researched yet" and the
  command. Missing fit or salary results are exit 5.
- **Length.** Every list is capped and says how many it left out, so the
  page has at most 60 lines.
- The page is written readable by its owner only.

## Consequences

- The number check is a tripwire, not proof. A number that happens to occur
  elsewhere passes, and so do numbers written as words and invented names
  or links.
- Text written outside a slot is lost on the next run.
- `posting check` rewrites the posting, so it marks older results out of
  date even when only `checked_at` changed.
- A family need worded differently in the table shows twice: once as the
  table states it, once as unknown. Copying the preference's words fixes it.
