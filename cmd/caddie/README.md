# cmd/caddie/

The `caddie` binary: argument parsing, subcommand dispatch and the mapping
from errors to exit codes. The contract (commands, exit codes, `--json`) is
in [`cmd/README.md`](../README.md) and
[ADR 0014](../../docs/adr/0014-cli-contract.md).

## Commands

Flags may come before or after arguments. `verify`, `keywords`, `render`,
`follow-ups` and `doctor` print text unless `--json` is given; `init` and
`validate` print text; the rest print JSON.

| Setup and reading | Does |
|-------------------|------|
| `init [--questions] [--answers <file\|->]` | First-run files ([ADR 0032](../../docs/adr/0032-setup-init-and-schemas.md), [0044](../../docs/adr/0044-ask-about-in-first-chat.md)); no input at all is exit 2 |
| `validate [about\|preferences\|answers]` | Checks the setup files |
| `doctor [--json]` | Health checks |
| `profile [--json] [--with-contact] [--with-family]` | `history/` and preferences |

| One job | Does |
|---------|------|
| `posting save <url> [--force]` | Fetches a posting and linked pages; refuses a closed one (ADR 0033) |
| `posting save --text <file\|-> [--url u] [--title t] [--company c]` | The same from pasted text |
| `posting add-page <slug> <url>` or `--text <file\|-> [--url u]` | One more linked page |
| `posting check <slug>` | Re-checks whether it is open |
| `finding add <company> --kind k --source <url> --date d --quote "…" "<fact>"` | Stores a fact whose quote is on the page ([ADR 0034](../../docs/adr/0034-findings.md)) |
| `finding show <company>` | Findings, missing kinds, research pages |
| `fit <slug> --table <file\|->` | Checks evidence, computes bands ([ADR 0035](../../docs/adr/0035-fit-bands-and-outcomes.md)) |
| `salary <slug> [--country cc] [--isco code]` | Saves a report of figures in source order, never merged ([ADR 0038](../../docs/adr/0038-salary-lookup.md), keys in [`internal/salary`](../../internal/salary/README.md)); no figure is exit 0 |
| `scales fetch [<scale>…]` | Downloads the official pay scales to `.caddie/pay-scales/` ([ADR 0043](../../docs/adr/0043-pay-scales-not-tracked.md)) |
| `scales list` | Which scales are downloaded, how old, and from where |
| `brief <slug>` | The one-page briefing ([ADR 0039](../../docs/adr/0039-briefing-page.md)) |

| Documents | Does |
|-----------|------|
| `answers add --key k --scope s "<text>"` | Stores an answer ([ADR 0020](../../docs/adr/0020-answers-scopes-and-form-keys.md)) |
| `answers show [--for <slug>] [--form]`, `answers list` | Stored answers |
| `verify <doc.md> [--json]` | Traces claims ([ADR 0021](../../docs/adr/0021-claim-extraction-and-non-factual-prose.md)) |
| `keywords <posting.md> <doc.md> [--json]` | Advisory coverage |
| `render resume\|cover-letter <slug> [--json]` | Verified draft to PDF ([ADR 0022](../../docs/adr/0022-render-naming-and-gate.md)) |

| Afterwards | Does |
|------------|------|
| `outcome add <slug> <stage> [--on <date>] [--note "…"]` | Logs a stage; `applied` archives ([ADR 0041](../../docs/adr/0041-status-and-outcomes.md)) |
| `outcome list [<slug>]`, `outcome stats` | The log and counts |
| `follow-ups [--json]` | Due follow-ups and deadlines ([ADR 0027](../../docs/adr/0027-follow-ups.md)) |
| `similar <slug> [--limit n] [--include-seen]` | Openings like a saved posting ([ADR 0037](../../docs/adr/0037-similar-matching-and-scoring.md)) |
| `seen add <id…> --shown\|--rejected`, `seen list [--rejected]` | What was shown or rejected |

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
| `scales.go` | `caddie scales fetch\|list` over `internal/scales` |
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
  `main.go`. Define every flag before parsing: the docs test reads `-h`. Handlers are plumbing only: load config, call one `internal/`
  function, print, return an error.
- A new error kind needs an exit code in `exit.go`, in the table in
  `cmd/README.md` and in `.agents/skills/caddie/SKILL.md` (a test compares them).
- Never read `os.Getenv` or `os.Stdout` directly; go through `env` so tests
  can fake them.
