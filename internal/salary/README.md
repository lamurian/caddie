# internal/salary

Loads the official pay scales in [`pay-scales/`](../../pay-scales/README.md)
and looks up a grade and duty station (PRD §12.11,
[ADR 0036](../../docs/adr/0036-salary-sources.md)). No network, no state.

```go
s, err := salary.Load("pay-scales", "un-common-system")
r, err := s.Lookup(salary.Query{Grade: "P3", Station: "Geneva, Switzerland",
    Contract: "fixed-term", Today: time.Now()})
```

- `Result` holds the first, last and usual entry step, take-home pay when the
  station is known, sources and warnings. It never holds a mean or a median.
- A figure more than 15 months older than `Today` draws a warning.
- Errors: `ErrNoScale`, `ErrBadScale`, `ErrUnknownGrade`, `ErrExcluded`.
- An `unavailable` scale is not an error: the result has no figures.

## Contributing

Keep the loader general: a new organisation should need a data file only.
Tests use fictional scales, plus checks of the real files against cells read
from the official documents.
