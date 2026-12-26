# internal/fit/

Checks the agent's requirement table against `history/` and computes the
selection bands ([ADR 0035](../../docs/adr/0035-fit-bands-and-outcomes.md),
PRD §12.10). The agent judges; this package verifies and counts.

| File | Holds |
|------|-------|
| `types.go` | Table, `Result`, enums and the sentinels `ErrMalformed`, `ErrNotFound` |
| `parse.go` | `Parse`: strict YAML with line numbers |
| `corpus.go` | `NewCorpus`: what evidence may quote, and the matching rule |
| `evaluate.go` | `Evaluate`: downgrades, coverage, bands, blockers, unknowns |
| `store.go` | `Save`, `Load`: `.caddie/fit/<slug>.json` |

## Rules

- `met` and `partial` need evidence: at least 3 contiguous words of one
  field, bullet, paragraph or line of `history/`, or of one global answer.
  Case, spacing, edge punctuation and Markdown emphasis are ignored.
  Fewer words count only when they are a whole history field.
- Otherwise the status becomes `missing`, with `downgraded` and a reason.
- Coverage is `(met + 0.5 × partial) / total` of the `must` requirements:
  `strong` ≥ 85%, `competitive` ≥ 65%, `stretch` ≥ 40%, else `unlikely`.
- A missing `dealbreaker` or `required` need is a blocker: `unlikely`.
  Unknown ones are listed and do not cap.
- Acceptance is one band lower, always low confidence.

The check proves a quote exists, not that it supports the requirement; the
user reads the table for that.

## Contributing

A new threshold or rule needs an ADR. Test each boundary.
