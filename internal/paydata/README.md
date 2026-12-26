# internal/paydata/

Advert and survey pay figures for `caddie salary`
([ADR 0036](../../docs/adr/0036-salary-sources.md)). Both clients take a
`source.Doer` and return `Figure`s; neither picks between sources.

| Call | Gives |
|------|-------|
| `Adzuna.Adverts` | range, mean, median of salaries current adverts state |
| `Adzuna.Histogram` | salary buckets and the bucket holding the median |
| `Eurostat.Earnings` | 2022 mean; newest median (with mean and deciles) |

A nil field means the source lacks it. Under 10 salaries: values or buckets
only, no statistics. Errors: `ErrNotConfigured` (no Adzuna keys), `ErrInput`,
`ErrNoData`, `source.ErrFetch`. Keys never appear in errors or output.

## Adzuna

- Keys: `CADDIE_ADZUNA_APP_ID` and `_APP_KEY`, passed in by the caller.
- `Adverts` reads up to 150 adverts. A sample is one value per advert, the
  middle of its stated band, so the median is a median of advert midpoints.
  Only `salary_is_predicted` = 0 counts; the rest are left out and counted.
  Full-time, part-time and contract adverts are not separated.
- `Histogram` has bucket lower bounds and counts, so no mean or median. The
  [docs page](https://developer.adzuna.com/docs/histogram) says counts are
  per bucket, the OpenAPI spec says "this much or more". If counts never
  rise, no sample size or median bucket is derived. It is always marked
  estimated: predicted salaries may be in the counts. It filters by
  `Query.Location` (Adzuna's hierarchy), not by the free-text `Where`.
- Basis is `unknown`: Adzuna does not say gross or net.
- **Not checked against the live API** (no key); fixtures are invented.

## Eurostat Structure of Earnings Survey

Gross annual earnings in euro, full-time equivalents, both sexes, all ages,
by ISCO-08 major group and country. Activities: NACE `B-S_X_O`, enterprises
with 10 or more employees. Public administration and international
organisations are not covered, and there is no sample size.

| Dataset | Year | Has |
|---------|------|-----|
| `earn_ses22_49` | 2022 | mean |
| `earn_ses_annual` | 2018 or 2022 | mean, median, first and ninth decile |

In the 2022 wave the main indicators have no median by major group for most
countries (checked 2026-12-25 for NL, DE and FR), so their newest median is
2018; each `Figure` states its own year. The survey is four-yearly.

The caller maps the job title to an ISCO code; only its first digit is used.
`GR` and `GB` are sent as Eurostat's `EL` and `UK`. A country the survey
lacks gives `ErrNoData`. Source:
[SES metadata](https://ec.europa.eu/eurostat/cache/metadata/en/earn_ses_main_esms.htm).

## Contributing

Tests replay [`testdata/paydata/`](../../testdata/paydata/README.md); never
call the network. A new survey wave is a change to `surveys` in
`eurostat.go`, with fresh fixtures.
