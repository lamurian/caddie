# internal/availability/

Is this job open? ([ADR 0033](../../docs/adr/0033-navigator-scope.md),
[PRD §6.1](../../PROPOSAL.md)). Every answer is `open`, `closed` or
`unconfirmed`, with one line of evidence naming the page or API.

| File | Holds |
|------|-------|
| `availability.go` | `Assess(Input)`: the rules, pure, no network |
| `closing.go` | The English phrases that say a job is closed |
| `sites.go` | The job boards and aggregators, matched by domain |
| `page.go` | `Look` (fetch one posting page) and `Page.Assess`, which reads the portal's listing when the page does not settle it |

`posting save` and `posting check` use `Look` and `Page.Assess`; `similar`
uses `Look` and `Assess`. A caller
with a job just read from a source's listing (no page) calls
`Assess(Input{Job: j, Listed: true, Today: today})`.

With `Input.Pasted` the "page" is text the user copied: rules 2 and 3 can
close the job, and otherwise it is unconfirmed.

## Rules, first match wins

1. HTTP 404 or 410: closed.
2. Closing text in the visible page: closed.
3. A deadline before today (the source's, the page's `validThrough` or one
   in the text): closed. A deadline of today has not passed. A recorded
   earlier deadline counts only when nothing states a new one.
4. A job board or aggregator (`sites.go`): unconfirmed, never open.
5. A current entry in the employer's listing or API (Greenhouse, Lever,
   `portals/*.yml`): open.
6. A deadline not yet passed: open. On a host that is neither a board nor
   a portal it must be written in the text; `validThrough` alone is not
   enough there.
7. Otherwise unconfirmed.

A UTC `validThrough` on a portal page is read in the portal's `deadline_tz`
([ADR 0029](../../docs/adr/0029-portal-deadline-timezone.md)). Skipped
portals (`js_rendered`, `skip_reason`) are never asked for a listing.

## Contributing

- A new job site goes in `sites.go`: in `jobSiteDomains` when one domain is
  meant, in `jobSiteNames` when the name is theirs under any TLD. Sites are
  matched on the domain, so `indeed.example.org` stays an employer's page.
- A new closing phrase needs a case in both lists of `TestClosingText`: what
  it must match and the harmless sentence nearest to it. A false `closed`
  makes a user skip a job, so prefer to miss a phrase.
- Text hidden by a CSS class cannot be told apart from visible text.
