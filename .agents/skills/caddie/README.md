# .agents/skills/caddie/

The Agent Skill itself, the only copy. An agent loads [`SKILL.md`](SKILL.md):
when to use it, which reference to follow, the hard rules (PRD §8, verbatim),
where files live and the exit-code table. This README is for contributors;
agents read `SKILL.md`.

[`references/`](references/README.md) holds one file per workflow; see the
layout in [`.agents/skills/README.md`](../README.md).

## Contributing

- `SKILL.md` stays under 100 lines; move detail into `references/`.
- The exit-code table is mirrored verbatim from `cmd/README.md` in
  `SKILL.md` and `references/exit-codes.md`; a test in `cmd/caddie` fails
  if they differ. Others check the hard rules, the commands and the links.
- Every command shown must exist in the CLI with exactly that syntax.
