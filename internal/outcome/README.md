# internal/outcome/

`.caddie/outcomes.jsonl`: what happened to each application
([PRD §6.5, §12.10](../../PROPOSAL.md),
[ADR 0035](../../docs/adr/0035-fit-bands-and-outcomes.md)).

| File | Holds |
|------|-------|
| `log.go` | `Stage`, `Entry`, `ReadLog` (bad lines become `problems`), append, `Closed` |
| `add.go` | `Add`: the order rules, the saved bands, `workspace.Archive` on `applied` |
| `stats.go` | `Stats`: counts by furthest stage and band; the rate from `MinDecided` on |

The log is append-only; "last" means last logged, not latest date. Nothing
follows `accepted`, `rejected` or `withdrawn`; `test`, `interview` and
`offer` come in any order. An application is applied when the log says so,
or, for a v2 archive, when its posting has `applied_at`. `applied` on a
posting already in `applied/` or `manual/` only logs the line.

On `applied`, writing the line is the archive's last step: if it fails,
every file goes back.

## Contributing

- A new stage needs an ADR; add it to `Stages`, say what it ends and where
  it stands on `ladder`.
- Never print a percentage.
