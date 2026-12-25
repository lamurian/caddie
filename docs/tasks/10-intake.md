# 10. Intake

- **Status:** In progress
- **PRD milestone:** M7

## Goal

A link or pasted text becomes a complete posting that says whether the job
is open, and on what evidence.

## Inputs

PRD §6.1, §10, §12.3; ADRs [0033](../adr/0033-navigator-scope.md),
[0017](../adr/0017-posting-extraction.md), [0014](../adr/0014-cli-contract.md)

## Scope and Definition of Done

### 10.1 Availability

- [ ] Postings carry `grade`, `contract`, `availability`,
      `availability_evidence` and `checked_at`; older postings still parse.
- [ ] `posting save` sets them: `closed` on a past deadline, closing text
      ("no longer accepting applications" and similar), or HTTP 404/410;
      `open` on a future deadline or a current entry in the employer's own
      listing or API; else `unconfirmed`. A job board's own `validThrough`
      never gives `open`.
- [ ] A closed posting is refused (exit 7) with its evidence, unless
      `--force`.
- [ ] `caddie posting check <slug>` re-checks and updates only these fields;
      a network failure changes nothing (exit 8).
- [ ] The logic is a reusable function that `similar` (13.1) can call.

### 10.2 Pasted text and linked pages

- [ ] `posting save --text <file|-> [--url <url>]` builds a posting from
      pasted text; `--title` and `--company` fill what the text lacks.
- [ ] `posting save <url>` follows relevant links (full description, pay,
      benefits, annex) one hop, at most five pages, and records each in
      `## Linked pages` with what it added or why it could not be read.
- [ ] `posting add-page <slug> <url>|--text <file|->` adds one page later.
- [ ] Linked PDFs are read when `pdftotext` is installed, else listed as
      unread.
- [ ] Private, loopback and link-local addresses are refused, also after a
      redirect and after DNS resolution (tests).

## Out of scope

Logging in to anything.
