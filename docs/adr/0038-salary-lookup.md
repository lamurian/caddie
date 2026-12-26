# 0038. Which pay scale a posting gets, and where a scale applies

- **Status:** Accepted
- **Date:** 2026-12-25
- **PRD refs:** §7, §12.11, D25

## Context

ADR 0036 fixes the source order but not which scale a posting is read on,
what a scale for one duty station says elsewhere, or where the country and
occupation for adverts and survey come from. IsDB prints grades P3 and P4
that are not UN grades, so a grade alone must not pick a scale.

## Decision

- `portals/<org>.yml` lists `pay_scales`. A posting gets them when its
  source or URL matches the portal, or its company is named exactly like the
  portal or its file. No other organisation is guessed, and no flag forces a
  scale.
- Among a portal's scales, the one that lists the grade answers.
- A scale may limit itself with `stations` (`covers`, `places`, `broader`).
  Elsewhere it gives no figure. A location that is missing or too broad gives
  the figure marked `conditional`.
- The kind of post is read from the posting's `contract`, title and grade by
  fixed phrases, and checked against the scale's `applies_to` and `excludes`.
- The country comes from the location, the ISCO-08 major group from a short
  list of title words. When either is unclear the source is listed as
  missing; `salary --country` and `--isco` supply them.
- Earnings survey figures are left out for consultancies, internships,
  volunteers and contractors.

## Consequences

- A posting by a UN agency without its own portal config gets no UN figures,
  although its scale may well apply.
- The title list and contract phrases are English and incomplete. The agent
  supplies `--isco`; a misread contract kind needs a new phrase here.
- A scale with no `stations` key is taken to apply everywhere.
