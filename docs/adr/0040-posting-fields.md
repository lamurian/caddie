# 0040. Fields a job page shows are read, never guessed

- **Status:** Accepted
- **Date:** 2026-12-25
- **PRD refs:** §6.1, §12.3
- **Amends:** fetch order, headings and sections of [0017](0017-posting-extraction.md)

## Context

`salary` and `fit` need grade, contract, location and requirements. ADB puts
them in table rows, WHO (Taleo) and the UN draw their pages with JavaScript,
and the World Bank capitalises its JSON-LD keys. Saving such a page lost
fields or wrote an empty posting.

## Decision

- **Sources, in order:** the employer's own API for that job (portal key
  `job`), JSON-LD (keys in any case), then labelled text: two-cell table
  rows, `<dt>`/`<dd>` pairs and `Label: value` lines under fixed labels. A
  labelled contract or closing date wins over JSON-LD: it is what a reader
  sees, and World Bank `validThrough` is a day later than the page's date.
- A Taleo page is filled from the values in its own script; nothing runs.
- **Grades** are written `P-4`, `NO-B`, `TI1`, `GF`, `E3`. Two grades are
  both kept (`TI1/TI2`). A value that is no known grade is left out.
- A posting of two grades is never blended: `salary` gives a pay scale figure
  per grade, labelled `grade`, `brief` shows each, and `similar` matches a
  job of either.
- A numeric date counts only when the page states its order.
- A bare "Headquarters" gets the portal's `headquarters` city only when the
  text places the headquarters there.
- **Sections:** a heading directly after a section's heading starts its
  sub-headings; some exact plain lines are headings ("Selection Criteria");
  a section holding only headings is missing.
- A line starting with a typed bullet (`·`, `•`, `●`, a dash and the like)
  is a list item.
- A page with no posting text (none, or under 25 words with scripts) is
  refused (exit 5, or 8 when the job API failed) with advice to paste it.
- `posting save` prints `missing_fields`: location, grade, contract and
  deadline left empty.

## Consequences

- New labels, grades or cues are one line with a test.
- A page that changes its labels or script leaves fields empty and listed.
- A label met outside the job's own rows could be read; the description is
  searched first.
- The UN API request is the list search with the job id as keyword, so it
  does not count a view as its single-job request does.
