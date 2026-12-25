# internal/similar/

Openings like a saved posting, behind `caddie similar <slug>`
([PRD §6.6](../../PROPOSAL.md), [ADR 0033](../../docs/adr/0033-navigator-scope.md),
[ADR 0037](../../docs/adr/0037-similar-matching-and-scoring.md)).

| File | Holds |
|------|-------|
| `similar.go` | `Run`, the JSON `Result`, the fixed order |
| `seed.go` | The saved posting: title, grade, level, location, requirement keywords |
| `sources.go` | The employer's portal and board, then the enabled sources |
| `candidates.go` | What is dropped: excluded, the seed, copies, unrelated, seen |
| `score.go` | Points per component, and what counts as related |
| `text.go` | Title words, grades (`TI1/TI2` matches either), levels, places, company names |
| `check.go` | `open` or `unconfirmed`, at most 20 job pages; closed ones counted |

Everything is deterministic: no map is walked to build output, and ties are
broken by title, company, URL and ID. It reads `source` listings and asks
`availability`; it writes nothing (the command remembers the results).

## Contributing

- A change to a weight, a word list or the order is a change to ADR 0037.
- A new word in `text.go` needs a case in `score_test.go` or `text_test.go`
  showing the false match it prevents.
- Tests use the fictional `web` fake in `fake_test.go`; never the network.
