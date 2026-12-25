# pay-scales/

Official pay scales as tracked data, one `<scale>.yml` each, read by
[`internal/salary`](../internal/salary/README.md)
([ADR 0036](../docs/adr/0036-salary-sources.md), PRD §12.11).

| File | Holds |
|------|-------|
| `un-common-system.yml` | UN Professional and higher categories, P-1 to D-2, net and gross; entry step; place aliases |
| `un-post-adjustment.yml` | Post adjustment multiplier of every duty station (a table, not a scale) |

## Format

| Key | Meaning |
|-----|---------|
| `name` | Required |
| `status` | `available` (default) or `unavailable` |
| `source`, `effective` | The official document's `https` URL and date |
| `currency`, `period`, `basis` | `period`: `year`, `month`, `hour`; `basis`: `net`, `gross` |
| `applies_to`, `excludes` | Contract kinds; `applies_to` is required |
| `grades` | Per grade: `steps` (from step 1), or `min`, `max` and optional `mid` |
| `gross_steps` | Per grade, optional: gross values beside a net scale's `steps` |
| `entry_step` | `step`, and `source` or `assumption: true` with a `note` |
| `post_adjustment` | Net scales only: `source`, `effective`, `stations` or `stations_file`, `aliases`, `circular` |

An organisation that publishes nothing gets `status: unavailable`, `checked`
(the page that was read), `note`, optionally `checked_on`, and `grades: {}`.
Unknown keys are refused.

## Rules

- Figures come only from the organisation's own documents. Never fill a gap
  from a secondary site, and never derive a mean or a median.
- Grades match without case, spaces or hyphens: `P3`, `P-3`, `p 3`.
- An alias may map a city to a country only where the source says that the
  country's one entry covers all its duty stations. A duty station that
  matches nothing, or two entries, gets no multiplier.

## Updating the UN files

1. Scale: take the newest "Salary scale for the Professional and higher
   categories" from <https://icsc.un.org/Home/DataSalaryScales>.
2. Post adjustment: from <https://icsc.un.org/Home/DataPostAdjustment> take
   the newest consolidated circular and its XML. Use `originalcount` without
   footnote marks as the station name, and check every row against the PDF.
3. Change the URLs, dates and circular number, then run `mise run check`.
