# 11. Briefing

- **Status:** In progress
- **PRD milestone:** M8

## Goal

`caddie brief <slug>` prints one page ending in apply, ask first or skip.

## Inputs

PRD §6.2–§6.3, §12.9–§12.11; ADRs [0034](../adr/0034-findings.md),
[0035](../adr/0035-fit-bands-and-outcomes.md),
[0036](../adr/0036-salary-sources.md)

## Scope and Definition of Done

### 11.1 Findings
- [x] `finding add` and `finding show` follow ADR 0034: quote on the page →
      `checked`; quote absent → exit 7, nothing written; page unreachable →
      `unchecked`. Staleness is computed on read.
- [x] `findings/` exists like the other workspace directories; `portals/*.yml`
      accept `research:` and every portal lists its official pages, except
      `no_fetch` ones, whose sources `finding add` refuses.

### 11.2 Fit
- [x] `fit <slug> --table <file|->` follows ADR 0035 and PRD §12.10, prints
      JSON and saves it to `.caddie/fit/<slug>.json`.
- [x] Evidence must occur in `history/`, else the status becomes `missing`
      and the output says so. Tests cover every band boundary, the
      dealbreaker cap and required needs.

### 11.3 Pay scales: UN
- [x] `pay-scales/un-common-system.yml` holds the current ICSC net scale and
      post adjustment, copied from the official source, with date and URL.
- [x] `internal/salary` loads any scale and returns first, last and usual
      entry step for a grade and duty station. It warns after 15 months.

### 11.4 Pay scales: World Bank, 11.5 ADB, 11.6 IsDB (in this order)
- [ ] Each has a scale file from an official source, or, where none is
      published, a file saying so with the page that was checked. No figure
      comes from a secondary site.

### 11.7 Adverts and survey
- [x] Clients for Adzuna's histogram and Eurostat's earnings survey return
      samples or statistics with source, date and basis; fixtures, no network.

### 11.8 `caddie salary`
- [ ] Follows the source order and every rule of ADR 0036; saves
      `.caddie/salary/<slug>.json`. Consultancies, internships and local
      posts never get the professional scale.

### 11.9 `caddie brief`
- [ ] Writes `briefings/<slug>.md` in the PRD §6.2 order, from the posting,
      fit, salary, findings and preferences; at most 60 lines. Agent-written
      lines are marked slots.
- [ ] Every verdict rule has a test, and one golden page is checked in. A
      missing input is named with the command that makes it (exit 5).
