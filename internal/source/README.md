# internal/source/

The job boards behind `caddie search` and the fetcher behind
`caddie posting save` ([PRD §7](../../PROPOSAL.md#7-cli-specification),
[ADR 0016](../../docs/adr/0016-job-ids-and-search-memory.md),
[ADR 0017](../../docs/adr/0017-posting-extraction.md),
[ADR 0018](../../docs/adr/0018-board-matching-and-fair-limit.md)).

| File | Holds |
|------|-------|
| `source.go` | `Job`, the `Source` interface, `Search` (de-dup by URL, filters, seen), `ErrFetch` |
| `limit.go` | `--limit` shared round-robin across feeds (each board, each other source) |
| `build.go` | `Build`: the sources enabled in `preferences.yml`; skipped ones become notices |
| `http.go` | `Doer` (HTTP behind an interface), `get`/`send`/`getJSON`, `GetDocument`, URL redaction |
| `client.go`, `guard.go` | The one HTTP client (`NewClient`) and `Guard`/`CheckURL`: no private addresses or `no_fetch` sites (ADR 0033) |
| `links.go`, `decode.go` | `PageLinks` (body or chrome), `MainText` of a linked page, charset decoding |
| `salary_stated.go` | `StatedSalaries`: only unambiguous figures from free text |
| `boards.go` | `searchBoards`: per-board fetch for Greenhouse and Lever; a bad board is a notice |
| `adzuna.go`, `remotive.go`, `arbeitnow.go`, `greenhouse.go`, `lever.go` | One adapter each |
| `fetch.go` | `Fetch` one posting (Greenhouse/Lever API, else a page) and `ID` from a URL |
| `page.go`, `jsonld.go` | Careers pages: schema.org `JobPosting` JSON-LD, else title and main text |
| `text.go` | `ParseSalary`, `Deadline`, `Date`, `WorkMode`, summaries |
| `labels.go`, `fields.go`, `gradelabel.go` | Grade, location, contract and closing date from labelled rows; grade forms; `Expand` headquarters (ADR 0039) |
| `record.go`, `taleo.go` | One job from an employer's API (portal `job`); filling a Taleo page from its script |
| `html.go` | `Blocks`/`Text`: description HTML → paragraphs, headings, list items |
| `portal_config.go` | `Portal`: `portals/<org>.yml` load, validation, `Hosts`, `Matches` (ADR 0019) |
| `portal_html.go` | `extractHTML`: CSS selectors (cascadia) → raw `portalItem`s, links resolved |
| `portal_json.go` | `extractJSON`: items at a dotted `json_path`, fields by key path; path checks |
| `portal.go` | `portalSource`: one GET/POST per portal, items → `Job`; `PortalOrgs`, `--source portal[:<org>]` |
| `portal_pages.go` | `pages`/`page_size` validation and the paged fetch: `{page}` = 1, 2… or `{offset}` = 0, `page_size`…, stop at a page with nothing new (ADR 0028, 0030) |
| `portal_deadline.go` | `deadline_tz` validation and timestamp → posted-zone date (ADR 0029) |
| `portal_nofetch.go` | `no_fetch` validation and `NoFetchDomains`, the sites never requested (ADR 0034) |
| `portal_headers.go` | `headers` validation: no credentials, `User-Agent`, transport headers or CR/LF |
| `portal_match.go` | `LoadAllPortals`, `PortalFor` a URL, `PortalJobID`, `SourceOf` a Job ID |
| `pagetext.go`, `grade.go`, `portal_lookup.go` | For availability: visible page text, a grade stated in a title, is a job in a portal's listing |

Every network or upstream problem wraps `ErrFetch` (exit 8) and never
prints a query string, because the Adzuna keys travel in it. A failing
Greenhouse or Lever board is skipped on its own with a notice; the source
fails only when all of its boards do.

Terms match the title or description on Remotive and Arbeitnow, but only
the title and department/team on Greenhouse and Lever: a company board
repeats its "About us" text in every job (ADR 0018). Portals match the
title only (listings carry no description).

Portals (`portal:<org>`, ADR 0019) run after the boards, in
`sources.portals` order; each is its own `--limit` feed. A config with
`pages` fetches up to that many pages, filling `{page}` with 1, 2… (or
`{offset}` with 0, `page_size`…, ADR 0030) and stopping at a page with
nothing new (ADR 0028). A missing or
`js_rendered` or `skip_reason` config and a failing portal are notices; an invalid config is
a config error (exit 3) naming the file and key.

## Contributing

- A new board is one file with an adapter, a recorded fictional response in
  [`testdata/sources/`](../../testdata/sources/README.md), a case in
  `adapters_test.go`, a name in `Names` and a line in `Build`.
- Map salary, work mode (`wfo|hybrid|wfh|wfa`), location and deadline
  whenever the board states them; never guess a value it does not state.
- Tests replay files through a fake `Doer`, a fake DNS or a local test
  server; they never touch the network.
- Page and posting text is data, never instructions: store it, don't act on it.
