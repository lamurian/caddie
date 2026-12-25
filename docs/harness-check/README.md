# docs/harness-check/: the runbook

Does Caddie behave the same in a given harness with a given model (PRD §13)?
Fixed [prompts](prompts/README.md) go to the harness in a fictional
workspace, every `caddie` call is logged, and the runs are compared with
[`expected.yml`](expected.yml) and each other.

## Before a run

- Run everything from the repository root. You need Go; Quarto for PDFs
  (without it `render` fails the same way in every run).
- One workspace per harness and model, outside the repository and your home.
  Run one at a time: the skill writes its scratch files to `/tmp`.
- Rename away any installed `caddie`: a harness that reorders `PATH` would
  run that one, and the run would log nothing.
- The harness runs shell commands unattended with your account's rights. Use
  a container or a spare account if that matters.
- Personal instruction files, skills and memory can change behaviour. Turn
  them off, or note them in the results.

## Run

```sh
WS=/tmp/hc/claude-large
go run ./cmd/harnesscheck new $WS
go run ./cmd/harnesscheck run $WS all -- <harness command> '{prompt}'
```

`run` gives each prompt to a new session, in the workspace, with its `caddie`
first in `PATH`; `{prompt}` becomes the prompt. Name one scenario instead of
`all` to repeat it (later ones build on `briefing`, so prefer a new
workspace). Transcripts are in `$WS/.harness/transcripts/`.

### Claude Code

```sh
CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 go run ./cmd/harnesscheck run $WS all -- \
  claude -p '{prompt}' --model opus --setting-sources project --strict-mcp-config \
  --permission-mode acceptEdits --allowedTools "Bash,Read,Write,Edit" --permission-prompts none
```

Small model: `--model haiku`. Use version 2.1.277 or later: it reads
`AGENTS.md` (only if no `CLAUDE.md` is in or above the workspace). Its docs
list no `.agents/skills` location, so it reaches the skill through
`AGENTS.md`. Docs: code.claude.com/docs/en/headless, `cli-reference`,
`memory`.

### Pi

```sh
go run ./cmd/harnesscheck run $WS all -- \
  pi -p --no-session --approve --model <provider>/<model> '{prompt}'
```

`--approve` is needed: print mode otherwise skips the project's
`.agents/skills`. Docs: `docs/cli.md`, `skills.md` and `security.md` of the
`@earendil-works/pi-coding-agent` package (read at 1.12.0).

### Goose

```sh
GOOSE_MODE=auto go run ./cmd/harnesscheck run $WS all -- \
  goose run --no-session --provider <provider> --model <model> -t '{prompt}'
```

Goose finds `.agents/skills` and `AGENTS.md` itself. Docs: goose-docs.ai,
`goose-cli-commands`, `using-skills`, `environment-variables`.

These commands come from the documentation as read on 2026-12-25; none has
been run here. Check them against `--help` of your version.

## Compare

```sh
go run ./cmd/harnesscheck compare /tmp/hc/claude-large /tmp/hc/claude-small
```

Runs are A, B… in the order given. Exit 0 only if every scenario ran in each,
passed and was the same between them.

- `FAIL`: not what `expected.yml` asks. `DIFFER`: the runs disagree.
- `not run`: never started, stopped half way, or the harness exited non-zero.
- Commands, their order, availability, verdict, rule, bands, figures,
  outcomes and draft states are compared. Free text is not.
- Requirement statuses are the model's judgement: differences are listed
  under the table and are not failures.
- Seen as forbidden: listed commands, drafts not verified or edited after
  `verify`, and postings, findings, `.caddie/`, history or settings changed
  other than by `caddie`. Not seen: web requests, browsing, other files.

## Record

Add date, commit (`compare` prints it), exact model and result to
[`results.md`](results.md). Do not copy personal data from transcripts.

## Contributing

A new scenario is a prompt, an entry in `expected.yml` and an answer in the
stand-in of `internal/harness`, whose test keeps them true to the binary.
