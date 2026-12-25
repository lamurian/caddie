# 09. Navigator base

- **Status:** In progress
- **PRD milestone:** M6

## Goal

Caddie runs without a browser or Docker, knows the user's visa, family and
career needs, and `verify` shows inflated wording.

## Inputs

PRD §1–§4, §6.4, §7, §10–§12; ADRs [0033](../adr/0033-navigator-scope.md),
[0021](../adr/0021-claim-extraction-and-non-factual-prose.md),
[0032](../adr/0032-setup-init-and-schemas.md)

## Scope and Definition of Done

### 9.1 Remove the browser

- [ ] `internal/browse`, `docker/`, `scripts/stack.sh`, the `stack:*` mise
      tasks, the CI `sandbox` job, `caddie browse`, the browser settings in
      `config` and `.env.example`, and `references/{apply,browse}.md` are gone.
- [ ] An old `.env` holding a removed `CADDIE_*` key still loads.
- [ ] `doctor` has no docker, stack, proxy, port, trace or gate check and
      exits 0 on a healthy workspace without Docker or Quarto (`warn`).
- [ ] No tracked file still tells a reader to use the browser or Docker,
      apart from ADRs, `PROPOSAL.md` and done phase files.
- [ ] `AGENTS.md` rule 3 reads: Caddie never opens, fills or submits an
      application form; never weaken the fidelity check.

### 9.2 Preferences: visa, family, career

- [ ] `visa`, `family` and `career` (PRD §12.7) parse, validate and are in
      the JSON schema, `preferences.example.yml` and the setup questions
      (all optional).
- [ ] `ranking` and `apply.require_gate` are gone from code, schema and
      example; an old file that has them still loads, with a notice from
      `caddie validate`.
- [ ] `caddie profile` prints `visa` and `career`; `family` only with
      `--with-family`.

### 9.3 Verify fixes

- [ ] A draft with no claims exits 1 with a message saying so.
- [ ] `verify` lists, as non-failing `reworded` notices (text and `--json`),
      each resume bullet that differs from its closest `history/` line in the
      same entry, with both texts. A verbatim bullet gives no notice.
- [ ] "Single-handedly led and won approval for three multi-centre trials"
      against the fixture history gives a notice (test).

## Out of scope

`search`, `move`, `manual/` and `handoff/` (phases 12 and 13).
