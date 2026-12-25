# handoff/

Copies of the PDFs for the application in progress, so they are easy to find
when you fill in the employer's form yourself. Caddie never uploads them
([ADR 0033](../docs/adr/0033-navigator-scope.md)).

## Lifecycle

1. `caddie render resume|cover-letter <slug>` writes the PDF to `resumes/` or
   `cover-letters/` and copies it here.
2. You attach the file to your application.
3. `caddie move <slug> applied|manual` clears the directory.

## Contributing

- Runtime state: everything except this README and `.gitignore` is ignored
  and blocked by `scripts/guard-workspace.sh`
  ([ADR 0024](../docs/adr/0024-workspace-readmes.md)).
- Never copy files here by hand to get around the verified-render check.
