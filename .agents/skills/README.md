# .agents/skills/

The Agent Skill that Pi, Goose or any other agent loads to drive Caddie:
`.agents/skills/caddie/SKILL.md` ([PRD §8](../../PROPOSAL.md#8-skill-specification-agentsskillscaddieskillmd)).

## Layout

```
.agents/skills/caddie/
├── README.md           # for contributors; agents read SKILL.md
├── SKILL.md            # entry: what caddie is, hard rules, workflow index
└── references/         # one file per workflow or table, loaded on demand
    ├── briefing.md   # §6.1–6.2, with fit-table.md and research.md
    ├── details.md    # §6.3
    ├── documents.md  # §6.4
    ├── outcomes.md   # §6.5
    ├── similar.md    # §6.6
    ├── setup.md      # first run
    └── exit-codes.md
```

`AGENTS.md` sends people who want to use Caddie here, so agents that read
`AGENTS.md` but do not scan this path find it too.

[`SKILL.md`](caddie/SKILL.md) must stay under 100 lines like every other doc,
so detail goes into [`references/`](caddie/references/README.md)
([ADR 0012](../../docs/adr/0012-agentic-docs-and-line-limits.md)).
The exit-code table is mirrored verbatim from `cmd/README.md`, and a Go test
keeps them equal.

## Non-negotiable content

The hard rules of [PRD §8](../../PROPOSAL.md) appear **verbatim** in
`SKILL.md`; a test in `cmd/caddie` checks each one.

## Contributing

- This path is where agents started in the clone find the skill
  ([ADR 0025](../../docs/adr/0025-skill-in-agents-dir.md)). Your own coding
  agent will load it too while you work on Caddie; ignore it unless you are
  testing the workflow.

- Judgment only. If an instruction says "make sure X is consistent", ask
  whether the binary should enforce X instead
  ([ADR 0001](../../docs/adr/0001-skill-plus-cli.md)).
- Every command shown must exist in the CLI with exactly that syntax.
- Agent-neutral wording; no tool names of one harness.
- Write for a small model: short numbered steps, exact commands.
- No secrets and no personal data.
