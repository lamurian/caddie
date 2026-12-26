# internal/scales

Downloads the official pay scales to the user's machine, behind `caddie scales
fetch` and `list` ([ADR 0043](../../docs/adr/0043-pay-scales-not-tracked.md)).
The tracked recipes in [`pay-scales/`](../../pay-scales/README.md) say what to
read; [`internal/salary`](../salary/README.md) reads what is written.

```go
f := scales.Fetcher{Set: set, Client: client, PDF: pdftotext}
results, err := f.Fetch(ctx, nil) // all recipes
entries, err := set.List()
```

| File | Does |
|------|------|
| `recipe.go` | Loads a recipe; unknown keys and figures are refused |
| `fetch.go` | One result per scale; a failure does not stop the others |
| `web.go` | Guarded HTTP, PDF text, links of an index page |
| `icsc*.go`, `worldbank.go`, `adb.go` | One parser per `fetch.format` |
| `ranges.go` | Checks of `min`, `mid`, `max` tables |
| `write.go` | Stages the files, checks them with `salary.Load`, renames them |
| `list.go` | What is downloaded and how old |

Errors: `ErrNoRecipe`, `ErrNoneFetched` (all failed), `salary.ErrBadScale`.

## Contributing

- A parser is strict: it checks every grade, the order of the figures and the
  date, and fails rather than guess. Add a case to `strict_test.go` for each
  new check.
- Tests use invented documents (`testdata/scales/documents/`, `fake_test.go`)
  and no network. After a change of output, run
  `go test ./internal/scales -update`.
