# testdata/paydata/

Fixtures for [`internal/paydata`](../../internal/paydata/README.md).

| File | Holds |
|------|-------|
| `eurostat-ses22-NL.json`, `-US.json` | `earn_ses22_49`, ISCO group 2; US has no data |
| `eurostat-annual-NL.json`, `-CY.json`, `-US.json` | `earn_ses_annual` since 2018: NL has 2018 only, CY also 2022 |
| `adzuna-search*.json` | **Invented** adverts, fictional employers |
| `adzuna-histogram*.json` | **Invented** bucket counts: usual, never rising, under 10 |

The Eurostat files are real API responses (public statistics, no personal
data), recorded 2026-12-25 with the URLs the client builds, with labels and
`extension` metadata trimmed off. Their values are as returned.

**Source: Eurostat** (© European Union), Structure of Earnings Survey,
`earn_ses22_49` and `earn_ses_annual`. Reuse is authorised with the source
acknowledged and changes stated
(<https://ec.europa.eu/eurostat/help/copyright-notice>); the change here is the
trimming. Eurostat is not responsible for this use.

The Adzuna files are **not recordings**: they follow the response shape in
Adzuna's documentation and were never checked against the live API, which
needs a key.
