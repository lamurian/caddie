# applied/

Submitted applications. `caddie outcome add <slug> applied` moves the posting
to `<slug>.md`, sets `applied_at` and `follow_up_after`, and moves what
exists of its documents into `<slug>/`: the resume and cover letter
(Markdown and PDF), `briefing.md` and `emails/<slug>-<kind>.md`. Nothing
moves unless all of it does, the outcome line included
([ADR 0026](../docs/adr/0026-move-archive-and-trace.md),
[0035](../docs/adr/0035-fit-bands-and-outcomes.md)).

`caddie follow-ups` reports entries past `follow_up_after`, until their last
logged outcome ends the process.

## Contributing

Runtime state: everything except this README and `.gitignore` is ignored
and blocked by `scripts/guard-workspace.sh`
([ADR 0024](../docs/adr/0024-workspace-readmes.md)). Fixtures belong in
`testdata/`.
