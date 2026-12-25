# cmd/caddie/

The `caddie` binary: argument parsing, subcommand dispatch and the mapping
from errors to exit codes. The contract (commands, exit codes, `--json`) is
in [`cmd/README.md`](../README.md) and
[ADR 0014](../../docs/adr/0014-cli-contract.md).

## Files

| File | Holds |
|------|-------|
| `main.go` | `env` (stdout, stderr, env lookup, `.env` path), dispatch table, usage |
| `exit.go` | Exit-code constants and the error → code mapping |
| `profile.go` | `caddie profile [--json] [--with-contact] [--with-family]` |
| `doctor.go` | `caddie doctor [--json]`, a thin wrapper over `internal/doctor` |
| `similar.go` | `caddie similar <slug> [--limit n] [--include-seen]` over `internal/similar` |
| `load.go` | Settings, workspace layout and preferences loading helpers |
| `seen.go` | `caddie seen add <id…> --shown\|--rejected` and `caddie seen list [--rejected]` |
| `posting.go` | `caddie posting save <url>`; `posting` subcommand dispatch |
| `posting_text.go` | `posting save --text` and `posting add-page` |
| `outcome.go` | `caddie outcome add\|list\|stats` over `internal/outcome` |
| `answers.go` | `caddie answers add\|show\|list` over `answers.yml`; finds a posting by slug |
| `finding.go` | `caddie finding add\|show` over `internal/finding`; portal orgs resolve to portal names |
| `verify.go` | `caddie verify <doc.md> [--json]`: traces claims of a draft or `emails/` email, records the verified hash; `readDoc` |
| `fit.go` | `caddie fit <slug> --table <file\|->` over `internal/fit` |
| `salary.go` | `caddie salary <slug>` over `salary.Build`; saves the report |
| `brief.go` | `caddie brief <slug>` over `briefing.Run` |
| `keywords.go` | `caddie keywords <posting.md> <doc.md> [--json]`: advisory keyword coverage |
| `render.go` | `caddie render resume\|cover-letter <slug> [--json]` |
| `followups.go` | `caddie follow-ups [--json]` over `workspace.FollowUps` (ADR 0027) |

Tests run each command in-process against `testdata/` and assert both the
output and the exit code. `profile_test.go` owns `-update` for
`testdata/golden/profile.json`; `keywords_test.go` reads the keywords
golden that `internal/document` owns. `runWith` answers HTTP from
`testdata/sources/` (portal listings from `testdata/portals/`, see
`similar_portal_test.go`) so no test touches the network.

## Contributing

- One file per subcommand group; register it in the `commands` map in
  `main.go`. Handlers are plumbing only: load config, call one `internal/`
  function, print, return an error.
- A new error kind needs an exit code in `exit.go`, in the table in
  `cmd/README.md` and in `.agents/skills/caddie/SKILL.md` (a test compares them).
- Never read `os.Getenv` or `os.Stdout` directly; go through `env` so tests
  can fake them.
