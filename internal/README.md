# internal/

All Go logic. Packages are deterministic, make no LLM calls and are unit
tested against `testdata/` ([ADR 0001](../docs/adr/0001-skill-plus-cli.md)).

## Packages

| Package | Responsibility | PRD |
|---------|----------------|-----|
| [`config`](config/README.md) | Load `.env`, env vars (env wins), `preferences.yml` | §12.7–12.8 |
| [`workspace`](workspace/README.md) | Directory layout, slugs, posting state machine, `Archive` | §6.5, §12.3 |
| [`profile`](profile/README.md) | Parse `history/*.md` + `about.md` into a struct → JSON | §12.1–12.2 |
| [`doctor`](doctor/README.md) | Health checks behind `caddie doctor`; reports, never changes | §7 |
| [`posting`](posting/README.md) | Fetch, extract, frontmatter, reviews merge | §6.1, §12.3–12.4 |
| [`availability`](availability/README.md) | `open`, `closed` or `unconfirmed`, with evidence | §6.1 |
| [`finding`](finding/README.md) | Sourced employer facts in `findings/`, the quote check, staleness | §12.9 |
| [`source`](source/README.md) | Adapters: adzuna, remotive, arbeitnow, greenhouse, lever, portal | §7 |
| [`memory`](memory/README.md) | `.caddie/seen.jsonl`, the last-search cache, `answers.yml` | §12.5 |
| [`document`](document/README.md) | `Verify`, `Keywords`, `Render` (Quarto) + verified hashes | §6.2–6.3 |
| [`similar`](similar/README.md) | Openings like a saved posting: sources, score, availability (ADR 0037) | §6.6 |
| [`salary`](salary/README.md) | Pay scales and the sourced pay report behind `caddie salary` | §12.11 |
| [`scales`](scales/README.md) | `caddie scales`: downloads the official pay scales (ADR 0043) | §12.11 |
| [`setup`](setup/README.md) | First run: setup questions, `preferences.yml`/`answers.yml` writing and checks | §12.5, §12.7 |
| [`outcome`](outcome/README.md) | `.caddie/outcomes.jsonl`: order rules, archive on `applied`, counts (ADR 0035) | §6.5, §12.10 |
| [`briefing`](briefing/README.md) | `briefings/<slug>.md`: verdict rules, page, agent slots (ADR 0039) | §6.2 |
| [`fit`](fit/README.md) | Requirement table checked against `history/`, selection bands (ADR 0035) | §12.10 |
| [`paydata`](paydata/README.md) | Pay figures from Adzuna adverts and Eurostat's earnings survey (ADR 0036) | §12.11 |
| [`harness`](harness/README.md) | The harness check: fixture workspace, call log, comparison (not used by `caddie`) | §13 |

## Dependency direction

`cmd` → any package. `workspace`, `posting`, `document` may use `config`,
`profile` and `memory`; `posting` also uses `source`, `workspace` and
`availability` (which uses only `source`);
`document` also uses `workspace` (for `Slug` in PDF names).
`doctor` may use every package it checks.
`scales` uses `salary`, `source` and `posting` (the `pdftotext` runner). `source` uses only `config`,
returns plain structs and never touches the filesystem layout; `memory`
stores `source.Job` values in its search cache. `setup` uses `config` and
`memory`; `fit` uses only `profile`; `salary` uses `paydata`, `source` and
`workspace`;
`finding` uses `source` (HTTP, page text) and `workspace` (`Slug`);
`paydata` uses only `source` (`Doer`, `ErrFetch`);
`harness` uses `document` (verified hashes) and is used by `cmd/harnesscheck` only;
`outcome` uses `workspace`, `document`, `fit` and `memory`;
`briefing` uses `fit`, `salary`, `finding`, `outcome`, `config`, `source`,
`availability` and `workspace`;
`similar` uses `source`, `availability`, `document` (keywords), `config`,
`profile` and `workspace`.
No cycles; no package imports `cmd`.

## Conventions

- One package per directory, with a `README.md` (linked in the table above)
  and a `doc.go` package comment. Files
  under 300 lines (tests included). Split by concern, e.g.
  `source/adzuna.go`, `source/lever.go`.
- External processes (`quarto`, `pdftotext`) and HTTP
  go behind small interfaces so that tests can use fakes.
- Errors carry enough context for the CLI to pick an exit code; define
  sentinel errors per package.
- Tests are table-driven, use `testdata/` fixtures and golden files, and
  never touch the network.

## Contributing

1. Check which phase in [`docs/tasks/`](../docs/tasks/README.md) owns the
   package and stay inside its scope.
2. Write the test first against a fixture in `testdata/`.
3. Keep exported APIs small; `cmd/` should need one call per subcommand.
4. If you add a package, give it a `README.md` and add it to the table above.
