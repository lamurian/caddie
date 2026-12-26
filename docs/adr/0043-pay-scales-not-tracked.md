# 0043. Pay figures are downloaded by the user, never tracked

- **Status:** Accepted
- **Date:** 2026-12-25
- **PRD refs:** §7, §12.11, D25
- **Amends:** [0036](0036-salary-sources.md) (scales as tracked data),
  [0042](0042-duty-stations.md) (the tracked list of duty stations)

## Context

The repository is public and MIT-licensed. The organisations allow their pay
tables to be read and downloaded, not republished this way (read 2026-12-25):

- ICSC (UN): download "for the User's personal, non-commercial use, without
  any right to resell or redistribute them or to compile or create
  derivative works there from" (<https://icsc.un.org/Home/DataPostAdjustment>,
  Terms of Use).
- World Bank: "you may make non-commercial uses thereof, but you may not make
  any derivative work or commercial use"
  (<https://www.worldbank.org/ext/en/legal/terms-conditions>).
- ADB: download "exclusively for personal and non-commercial use"; no
  "reselling, redistributing or creating derivative works for commercial
  purposes" without written consent (<https://www.adb.org/terms-use>).

## Decision

- No official figure is in a tracked file. Tests, fixtures and the harness
  check use invented numbers in documents of the same layout.
- What is tracked is a **recipe** per scale, `pay-scales/sources/<id>.yml`:
  name, official URL, how to read it, currency, period, basis, coverage,
  notes, expected grade names and our own aliases.
- `caddie scales fetch [<scale>…]` downloads the organisation's documents to
  `.caddie/pay-scales/`, which git ignores, for the user's personal use.
  `caddie scales list` says what is there. `salary`, `brief` and `doctor` say
  what to run while a scale is missing; that is a gap, not an error.
- UN tables are read from the ICSC's XML; World Bank and ADB scales from PDF
  through `pdftotext`.
- Parsers are strict: every expected grade and no other, ranges in order,
  steps rising, a plausible number of duty stations, the date read from the
  document. Anything else fails that scale, nothing is written and an earlier
  file stays. No gap is ever filled.
- Where an index page lists editions (ICSC, ADB), the newest one in force is
  taken. The World Bank has none: its recipe URL is changed by hand.

## Consequences

- A first run needs the network, and poppler-utils for most scales.
- A change of a page or document layout breaks a parser until it is updated;
  the user keeps the last good file and is told.
- Fetched figures are no longer reviewed in a pull request; the strict
  checks are what is left.
- The MIT licence covers Caddie, not what the user downloads.
- Descriptions of pay that an organisation publishes (IsDB) are in our words.
