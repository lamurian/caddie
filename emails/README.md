# emails/

Email drafts, `<slug>-<kind>.md`, where kind is `enquiry`, `application`,
`follow-up`, `thank-you` or `negotiation`
([PRD §6.4](../PROPOSAL.md)). An optional first line `Subject: …` gives the
subject. `caddie verify emails/<slug>-<kind>.md` checks each one like a cover
letter ([ADR 0004](../docs/adr/0004-fidelity-check.md)). Emails are plain
text: they are not rendered, and you copy and send them yourself.
`caddie outcome add <slug> applied` moves the posting's emails to
`applied/<slug>/emails/`; later ones are written here again.

## Contributing

Runtime state: everything except this README and `.gitignore` is ignored
and blocked by `scripts/guard-workspace.sh`
([ADR 0024](../docs/adr/0024-workspace-readmes.md)). Fixtures belong in
`testdata/`.
