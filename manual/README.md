# manual/

Postings you finish **by hand**, archived with `caddie move <slug> manual`.
Caddie never fills in a form and routes nothing here by itself
([ADR 0033](../docs/adr/0033-navigator-scope.md)); `caddie follow-ups` still
reads the files an earlier version put here.

## What a file holds

The posting `<slug>.md` (with `status: manual` and `manual_reason`), moved
together with its resume and cover letter. The posting may hold a
`## Manual steps` section of `- [ ]` items: what is left to do, as a
checklist.

## Lifecycle

1. `caddie posting steps <slug> "<step>"` writes the checklist, then
   `caddie move <slug> manual --reason "<one line>"` archives the posting.
2. The user applies on the portal and ticks the items.
3. `caddie follow-ups` lists entries with unticked items or a near deadline.

## Contributing

Runtime state: everything except this README and `.gitignore` is ignored
([ADR 0024](../docs/adr/0024-workspace-readmes.md)). Fixtures belong in
`testdata/`.
