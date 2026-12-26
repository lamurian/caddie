# .agents/skills/caddie/references/

Workflow references that `SKILL.md` links to and the agent loads on demand
([ADR 0012](../../../../docs/adr/0012-agentic-docs-and-line-limits.md)).

| File | Workflow |
|------|----------|
| [`setup.md`](setup.md) | First run: check and create the settings files (PRD §12.7) |
| [`briefing.md`](briefing.md) | A link or pasted text to a one-page briefing (PRD §6.1–6.2) |
| [`fit-table.md`](fit-table.md) | The requirement table `caddie fit` checks (PRD §12.10) |
| [`research.md`](research.md) | Sourced employer facts with `caddie finding` (PRD §12.9) |
| [`details.md`](details.md) | Fit, salary, leverage, visa, family, career, employer (PRD §6.3) |
| [`documents.md`](documents.md) | CV, cover letter, emails, form answers (PRD §6.4) |
| [`outcomes.md`](outcomes.md) | Outcomes, follow-ups, interview preparation (PRD §6.5) |
| [`similar.md`](similar.md) | Similar openings (PRD §6.6) |
| [`exit-codes.md`](exit-codes.md) | The exit-code table (mirrored from `cmd/README.md`) and codes per command |

## Contributing

- Written for a small model: numbered steps, one command per step, exact
  command lines, what to do on each exit code, what to show, when to stop.
- No harness-specific tool names. Plain English.
- Every command shown must exist with exactly that syntax, and every file must
  be reachable from `SKILL.md`; Go tests check both.
- Under 100 lines each; split, don't squeeze.
