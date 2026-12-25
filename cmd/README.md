# cmd/

The `caddie` CLI entry point lives in `cmd/caddie/main.go`
([PRD §7](../PROPOSAL.md#7-cli-specification)).

## What belongs here

- Argument parsing and subcommand dispatch only.
- Wiring: load config, build the workspace, call into `internal/` packages,
  print results, map errors to exit codes.
- **No business logic.** If a subcommand handler grows beyond plumbing, move
  the logic into the relevant `internal/` package where it can be unit-tested.

## Subcommands

`profile`, `similar`, `seen`, `posting save`, `answers`, `verify`, `keywords`,
`fit`, `finding`, `salary`, `brief`, `render`, `outcome`, `follow-ups`, `doctor`, `init`, `validate`. Each is introduced by the
phase in [`docs/tasks/`](../docs/tasks/README.md) that owns it. Implemented:
`profile [--json] [--with-contact] [--with-family]` and `doctor [--json]` (phase 01);
`seen add <id…> --shown|--rejected`, `seen list [--rejected]` and
`posting save <url>` (phase 02); `posting save [--force]` refusing a closed
job and `posting check <slug>` (phase 10,
[ADR 0033](../docs/adr/0033-navigator-scope.md)); `posting save --text <file|->`
and `posting add-page <slug> <url>|--text <file|->`; `posting save` for portal URLs
(phase 03); `similar <slug> [--limit n] [--include-seen]` (JSON, phase 13,
[ADR 0037](../docs/adr/0037-similar-matching-and-scoring.md); replaces
`search`; an unknown slug is exit 5, every source failing exit 8); `answers add --key k --scope s "<text>"`,
`answers show [--for <slug>] [--form]` and `answers list` (phase 04,
[ADR 0020](../docs/adr/0020-answers-scopes-and-form-keys.md));
`verify <doc.md> [--json]` and `keywords <posting.md> <doc.md> [--json]`
(phase 04, [ADR 0021](../docs/adr/0021-claim-extraction-and-non-factual-prose.md));
`render resume|cover-letter <slug> [--json]` (phase 05,
[ADR 0022](../docs/adr/0022-render-naming-and-gate.md));
`outcome add <slug> <stage> [--on <date>] [--note "…"]`,
`outcome list [<slug>]` and `outcome stats` (JSON, phase 12,
[ADR 0035](../docs/adr/0035-fit-bands-and-outcomes.md); an order rule or an
existing archive is exit 6); `follow-ups [--json]` (phase 08,
[ADR 0027](../docs/adr/0027-follow-ups.md); a malformed posting or date is
exit 4); `init [--questions] [--answers <file|->]` and
`validate [preferences|answers]` (first-run setup,
[ADR 0032](../docs/adr/0032-setup-init-and-schemas.md)). Flags may
come before or after arguments. A malformed `answers.yml` is exit 4; an
unknown `--for` slug or a missing file is exit 5.
`fit <slug> --table <file|->` (phase 11,
[ADR 0035](../docs/adr/0035-fit-bands-and-outcomes.md); a malformed table is
exit 4, a slug not in `postings/` exit 5).
`finding add <company> --kind k --source <url> --date d --quote "…" "<fact>"`
and `finding show <company>` (phase 11,
[ADR 0034](../docs/adr/0034-findings.md); a quote not on the page, a private
address or a `no_fetch` site is exit 7, a malformed findings file exit 4).
`salary <slug> [--country cc] [--isco code]` (phase 11,
[ADR 0038](../docs/adr/0038-salary-lookup.md)) prints and saves
`{slug, at, job, figures[], missing[], advice?}`; figures are in source order,
never merged, each with `kind`, `source`, `url`, `date` or `year`, `currency`,
`period`, `basis`. All keys: [`internal/salary`](../internal/salary/README.md).
No figure is still exit 0.
`brief <slug>` ([ADR 0039](../docs/adr/0039-briefing-page.md)): no fit or salary result is exit 5, a refused slot 7.

## Exit codes

Defined in `cmd/caddie/exit.go`, the contract of
[ADR 0014](../docs/adr/0014-cli-contract.md). Errors go to stderr as one line,
`caddie <command>: <message>`.

<!-- exit-codes:begin -->
| Code | Meaning | What the agent does |
|------|---------|---------------------|
| 0 | Success | Continue |
| 1 | A check failed (`doctor` found a problem; `verify` found an untraceable claim) | Read the output, fix the cause, rerun |
| 2 | Usage error: unknown command, bad flag or argument | Fix the command line |
| 3 | Configuration error: `.env`, an env var or `preferences.yml` is invalid or missing | Show the message to the user |
| 4 | Malformed input: `history/` or a posting breaks its schema; the message names file and line | Show the file and line to the user |
| 5 | Not found: no job posting at a URL, an unknown slug or a missing file | Check the URL, slug or path |
| 6 | Illegal posting status transition | Do not edit `status` by hand; follow the workflow |
| 7 | Refused by a safety rule: `posting save` of a closed job without `--force`; `render` on an unverified or edited draft; `finding add` with a quote not on the page; a request to a private address or a `no_fetch` site | Stop; never work around it |
| 8 | External tool or network failure: HTTP or `quarto` | Run `caddie doctor`, retry once, then tell the user |
| 9 | Internal error | Report it to the user |
<!-- exit-codes:end -->

## Conventions

- Every command supports `--json`. Keep output short and structured, because
  the agent reasons over exactly what is printed.
- Exit codes are documented in the table above, mirrored verbatim in
  `.agents/skills/caddie/SKILL.md` and
  `.agents/skills/caddie/references/exit-codes.md` (a test compares them).
  Change all of them together, and update the per-command codes in
  `exit-codes.md`.
- One file per subcommand group (e.g. `cmd/caddie/answers.go`) so that
  `main.go` stays small; every file stays under 300 lines.
- Standard library `flag` (or a single small dependency) is preferred; adding
  a CLI framework needs an ADR.

## Contributing

1. Add or change the handler in its own file.
2. Add a test that runs the command against `testdata/`, and assert both the
   output and the exit code.
3. Update the CLI table in `.agents/skills/caddie/SKILL.md` if the surface changed.
