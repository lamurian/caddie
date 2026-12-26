# internal/salary

What a post pays: the official pay scales downloaded to
`.caddie/pay-scales/` ([`internal/scales`](../scales/README.md), recipes in
[`pay-scales/`](../../pay-scales/README.md)), and `Build`, the report behind
`caddie salary` (PRD §12.11,
[ADR 0036](../../docs/adr/0036-salary-sources.md),
[0038](../../docs/adr/0038-salary-lookup.md)).

## Scales (`scale_*.go`)

```go
s, err := salary.Load(".caddie/pay-scales", "un-common-system")
r, err := s.Lookup(salary.Query{Grade: "P3", Station: "Geneva, Switzerland",
    Contract: "fixed-term", Title: "Analyst (P-3)", Today: time.Now()})
```

`Result` holds the first, last and usual entry step, take-home pay when the
station is known, sources and warnings; never a mean or a median. A station
is read as a name, "City, Country", WHO's "Country-City" (`location.go`) or a
city of the list of duty stations (`scale_locate.go`,
[ADR 0042](../../docs/adr/0042-duty-stations.md)). Errors:
`ErrNoScale`, `ErrBadScale`, `ErrUnknownGrade`, `ErrExcluded`,
`ErrNotCovered`. An `unavailable` scale is not an error: it has no figures.
A scale not downloaded is a gap in `missing` with `run`, the command that
downloads it (`recipe.go`).

## Report (`report_*.go`)

`Build(ctx, Input)` asks the posting, the portal's scales, Adzuna and
Eurostat, in that order. A posting of two grades (`TI1/TI2`) gets a pay
scale figure per grade ([ADR 0040](../../docs/adr/0040-posting-fields.md)). A
source without a figure is an entry in `missing`, never an error. `Save` and `LoadReport` keep one report per posting in
`.caddie/salary/`.

| Key | Holds |
|-----|-------|
| `job` | what was looked up, with `country`, `portal` and `isco` as read |
| `figures[]` | `kind` (`posting`, `pay_scale`, `adverts`, `survey`), `grade` (when the posting states several), `source`, `url`, `date` or `year`, `currency`, `period`, `basis`, `estimated`, `notes`; when known `range{low,high,of}`, `mean`, `median`, `sample_size`, `values`, `buckets`, `median_bucket`, `conditional` |
| `figures[].caveat`, `run` | set on a pay scale figure without post adjustment: what it leaves out, and the command |
| `figures[].scale` | the `Result`: `first`, `entry`, `last`, `midpoint`, `post_adjustment`, `sources`, `warnings` |
| `missing[]` | `kind`, `source`, `reason`, `url`, `run` |
| `advice` | set only when there is no figure |

## Contributing

Keep the loader general: a new organisation should need a recipe, a parser
for its format and a `pay_scales` line in its portal config. Add report keys;
never rename them. Tests use fictional people, `testdata/paydata/` and the
invented scales in [`testdata/scales/`](../../testdata/scales/README.md).
