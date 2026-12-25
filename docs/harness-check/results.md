# Harness check results

How to run and compare: [the runbook](README.md). A row is **not run** until
someone has run all scenarios with that pair and compared them. The stand-in
script of `go test ./internal/harness` is not a model and earns no row.

| Harness | Model size | Model | Result | Date | Commit | Notes |
|---------|------------|-------|--------|------|--------|-------|
| Claude Code | large | — | **not run** | — | — | — |
| Claude Code | small | — | **not run** | — | — | — |
| Pi | large | — | **not run** | — | — | — |
| Pi | small | — | **not run** | — | — | — |
| Goose | large | — | **not run** | — | — | — |
| Goose | small | — | **not run** | — | — | — |

Result: `pass`, `fail` (name the scenarios in Notes) or `partial` (name the
scenarios not run).
