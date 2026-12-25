# internal/finding/

Sourced facts about employers behind `caddie finding`
([PRD §12.9](../../PROPOSAL.md#129-findings-findingscompany-slugmd),
[ADR 0034](../../docs/adr/0034-findings.md)).

| File | Holds |
|------|-------|
| `finding.go` | `Kind`, `Status`, `Item`, `File`, `Path`, `Load` (staleness computed on read), sentinel errors |
| `parse.go` | Strict parser of `findings/<slug>.md`; errors name file and line |
| `write.go` | Renders the file and replaces it atomically |
| `add.go` | `Store.Add`: validate, fetch, check the quote, insert or refresh |
| `match.go` | Normalisation and whole-word quote matching (at least five words) |
| `fetch.go` | One GET of the source, visible text via `source.Text` |
| `guard.go` | Refuses private, loopback and link-local addresses and `no_fetch` domains, redirects included |

`Load(path, today)` is the read API: a missing file is an empty `File`, and
every kind has a (possibly empty) slice. `Status` is `checked`, `unchecked`
or `stale`; `QuoteChecked` still says whether a stale one was ever checked.

A source is unreadable (stored `unchecked`) on any HTTP or network error, a
non-text response such as a PDF, or a page with no visible text. Visible
text means `source.Text`: scripts, styles, navigation and forms are dropped,
but CSS-hidden text is not detected.

`guard.go` checks names before each request and redirect but does not pin
the resolved address, so it does not stop DNS rebinding.

## Contributing

- Never add a way to store a fact whose quote was not looked for.
- Tests use a fake `Doer` or `http.Client` transport and replace `lookupIP`;
  they never touch the network. Fixtures use fictional organisations.
- A new kind needs PRD §12.9, ADR 0034 and `Kinds` changed together.
