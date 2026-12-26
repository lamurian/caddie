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

`init`, `validate`, `doctor`, `profile`, `posting`, `finding`, `fit`, `salary`,
`scales`, `brief`, `answers`, `verify`, `keywords`, `render`, `outcome`,
`follow-ups`, `similar`, `seen`. Syntax, flags and behaviour of each, grouped by workflow:
[`cmd/caddie/README.md`](caddie/README.md). `caddie help` prints the same list.

## Exit codes

Defined in `cmd/caddie/exit.go`, the contract of
[ADR 0014](../docs/adr/0014-cli-contract.md). Errors go to stderr as one line,
`caddie <command>: <message>`.

<!-- exit-codes:begin -->
| Code | Meaning | What the agent does |
|------|---------|---------------------|
| 0 | Success | Continue |
| 1 | A check failed (`doctor` found a problem; `verify` found an untraceable claim) | Read the output, fix the cause, rerun |
| 2 | Usage error: unknown command, bad flag or argument, or unusable pasted text | Fix the command line |
| 3 | Configuration error: `.env`, an env var, `preferences.yml`, a `portals/` file or a pay scale file is invalid or missing | Show the message to the user |
| 4 | Malformed input: `history/`, a posting, `answers.yml`, a fit table or a findings file breaks its format; the message names the file, and the line where it can | Fix a fit table you wrote; show any other file and line to the user |
| 5 | Not found: no job posting at a URL, an unknown slug, a missing file, or no `fit` or `salary` result for `brief` | Check the URL, slug or path; run the command the message names |
| 6 | Illegal posting status transition or outcome order | Do not edit `status` by hand; follow the workflow |
| 7 | Refused by a safety rule: `posting save` of a closed job without `--force`; `render` on an unverified or edited draft; `finding add` with a quote not on the page; `brief` with slot text it cannot keep; a request to a private address or a `no_fetch` site | Never work around it; do only what the message or the workflow says |
| 8 | External tool or network failure: HTTP, `quarto`, or no pay scale could be fetched | Run `caddie doctor`, retry once, then tell the user |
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
- A Go test checks that every `caddie …` command in the skill, its
  references, `README.md` and `AGENTS.md` exists with those flags.
- Standard library `flag` (or a single small dependency) is preferred; adding
  a CLI framework needs an ADR.

## Contributing

1. Add or change the handler in its own file.
2. Add a test that runs the command against `testdata/`, and assert both the
   output and the exit code.
3. Update the table in `cmd/caddie/README.md` and the skill reference that
   uses the command, if the surface changed.
