# manual/

**Read-only.** Postings an earlier version of Caddie archived to be finished
by hand. Nothing new is routed here
([ADR 0033](../docs/adr/0033-navigator-scope.md)), and a workspace does not
need this directory.

## What a file holds

The posting `<slug>.md` (with `status: manual` and `manual_reason`), beside
its resume and cover letter in `<slug>/`. The posting may hold a
`## Manual steps` section of `- [ ]` items: what was left to do.

## What still reads it

- `caddie follow-ups` lists entries with unticked items or a near deadline.
- `caddie outcome add <slug> applied` logs that you applied; the files stay
  here. Once the last outcome ends the process, `follow-ups` skips the entry.

## Contributing

Runtime state: everything except this README and `.gitignore` is ignored
([ADR 0024](../docs/adr/0024-workspace-readmes.md)). Fixtures belong in
`testdata/`.
