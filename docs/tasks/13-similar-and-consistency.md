# 13. Similar positions and consistency

- **Status:** In progress
- **PRD milestone:** M10

## Goal

One posting leads to similar open ones, and the workflow gives the same
result in every harness.

## Inputs

PRD §6.6, §7, §8, §13–§14; ADRs [0033](../adr/0033-navigator-scope.md),
[0018](../adr/0018-board-matching-and-fair-limit.md),
[0025](../adr/0025-skill-in-agents-dir.md)

## Scope and Definition of Done

### 13.1 `caddie similar`
- [x] Replaces `search`. Same employer first, then the enabled sources;
      ordered by title, skills, grade or level, and location, the same way
      every run. The score is explained in the output.
- [x] Each result has `availability` and evidence. Closed ones are dropped
      and counted. At most 20 pages are checked per run.
- [x] `seen` still hides rejected jobs.

### 13.2 Skill and guides
- [x] `AGENTS.md` opens by sending people who want to *use* Caddie to
      `.agents/skills/caddie/SKILL.md`; no other copy of the skill exists.
- [x] `SKILL.md` matches PRD §8. One reference file per workflow: setup,
      briefing, details, documents, outcomes, similar, exit codes.
- [x] Every command shown exists with that syntax, checked by a Go test.
- [x] `README.md`, `cmd/README.md` and the directory map describe v3 only.

### 13.3 Harness check
- [ ] A runbook and fixture workspace let anyone run the PRD §14 scenarios
      with a given harness and model, and a script compares the results:
      commands run, bands, figures and verdict.
- [ ] Results so far are recorded in `docs/`, stating which harness and
      model pairs were **not** run.
