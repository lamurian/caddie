# 0042. Placing a duty station, and saying when it is not placed

- **Status:** Accepted; the list is downloaded, not tracked:
  amended by [0043](0043-pay-scales-not-tracked.md)
- **Date:** 2026-12-25
- **PRD refs:** §12.11, D25

## Context

WHO writes "Country-City", careers.un.org often gives a city alone, and a UN
net figure without post adjustment understates pay by a quarter to a half.

## Decision

- "Country-City" is read by a general parser, not a portal setting: the
  country is the longest part before an unspaced hyphen that is a known
  country or area, so hyphenated names stay whole.
- A city alone is placed by the ICSC consolidated list of duty stations,
  tracked in `pay-scales/un-duty-stations.yml`. The country's one post
  adjustment then applies, as the circular says it does. A name in two
  countries, or a country with several entries, stays unknown.
- Several duty stations give a range for each in the notes, never one total.
- A figure without post adjustment carries `caveat` ("net base only …") and
  `run`, the command that supplies the country. `brief` shows both.
- `--country` also settles the post adjustment that the location does not.
- Short forms of extended-term posts ("ETC", "E T Consultant") are read only
  for a scale that names that kind; "etc." stays a word.
- "Apply before <date>" keeps the stated date as the deadline.

## Consequences

- The list leaves out headquarters and European Union duty stations; those
  need a city alias in the scale file.
- The list must be updated by hand, like the scales. No portal or posting
  says when a duty station was added.
- A job closing "before" a date is still read as open on that day.
