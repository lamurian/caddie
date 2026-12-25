# pay-scales/

**Recipes** for the official pay scales, one `sources/<id>.yml` each. They
hold no figures: the figures belong to the organisations, so `caddie scales
fetch` downloads them to `.caddie/pay-scales/` on your own machine, which git
ignores, for your personal use
([ADR 0043](../docs/adr/0043-pay-scales-not-tracked.md), PRD §12.11). Read by
[`internal/scales`](../internal/scales/README.md) and
[`internal/salary`](../internal/salary/README.md).

| Recipe in `sources/` | Scale |
|----------------------|-------|
| `un-common-system.yml` | UN Professional and higher categories, with post adjustment and duty stations (ICSC) |
| `world-bank-group.yml` | World Bank Group, Washington DC |
| `asian-development-bank.yml` | ADB international staff |
| `asian-development-bank-hq-local.yml` | ADB headquarters local staff |
| `islamic-development-bank.yml` | `unavailable`: IsDB publishes no scale |

## Recipe format

| Key | Meaning |
|-----|---------|
| `name` | Required |
| `status` | `available` (default) or `unavailable` |
| `currency`, `period`, `basis` | `period`: `year`, `month`, `hour`; `basis`: `net`, `gross` |
| `applies_to`, `excludes` | Contract kinds; `applies_to` is required |
| `entry_step` | `step`, and `source` or `assumption: true` with a `note` |
| `post_adjustment` | Net scales only: `note`, `stations_file`, `duty_stations_file`, `aliases` |
| `stations` | A scale for some duty stations only: `covers`, `places`, `broader` |
| `fetch` | `format` (`icsc`, `world-bank`, `adb`), `url` or `index`, `grades` (lowest first), and what the document must hold |

The fetched file takes the recipe over and adds `source`, `effective`,
`fetched_at` and `grades` (`steps` and `gross_steps`, or `min`, `mid`, `max`).
An organisation that publishes nothing gets `status: unavailable`, `checked`
(the page that was read), `note`, `checked_on` and `grades: {}`. Unknown keys
are refused.

## Rules

- **Never commit a figure**, here or in a test. Fixtures are invented
  ([`testdata/scales/`](../testdata/scales/README.md)).
- Figures come only from the organisation's own documents. Never fill a gap
  from a secondary site, and never derive a mean or a median.
- Grades match without case, spaces or hyphens: `P3`, `P-3`, `p 3`.
- An alias may map a city to a country only where the source says that the
  country's one entry covers all its duty stations.

## New editions

- ICSC and ADB: the newest edition in force on the index page is taken.
- World Bank: a fiscal year starts on 1 July. Search
  <https://thedocs.worldbank.org> for "World Bank Group Salary Scale" and the
  fiscal year, and change `fetch.url`.
- `caddie scales list` warns when an edition is more than 15 months old.
- A layout change fails the fetch with the reason: change the parser in
  `internal/scales` and its fictional document together.
