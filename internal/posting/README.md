# internal/posting/

`caddie posting save`, `add-page` and `check`: from a job page or pasted text to `postings/<slug>.md`
([PRD §6.1, §12.3–12.4](../../PROPOSAL.md),
[ADR 0017](../../docs/adr/0017-posting-extraction.md)).

| File | Holds |
|------|-------|
| `save.go`, `create.go` | `Save`: fetch, merge with the last search, write, mark `saved` in `seen.jsonl` |
| `textsave.go`, `textparse.go` | `SaveText`: labelled lines and sections of pasted text |
| `relevance.go` | Which links to follow: fixed word lists, at most five |
| `linked.go`, `linked_section.go`, `addpage.go` | Reading a page, `## Linked pages`, `AddPage` |
| `pdf.go` | `PDFToText`: `pdftotext` without a shell, with a timeout |
| `check.go` | Availability on save (`ErrClosed` unless `Force`) and `Check`, which rewrites only its three fields |
| `sections.go` | `Extract`: description blocks → Description, Responsibilities, Requirements, Perks and benefits (sub-headings and cues: [ADR 0039](../../docs/adr/0039-posting-fields.md)) |
| `files.go` | Finding a saved URL, free slugs (`-2`, `-3`…), `reviews/<company>.md` lookup |
| `manual.go` | `SetManualSteps` / `MergeManualSteps`: the `## Manual steps` checklist |

The frontmatter itself is written by `workspace.Posting.Frontmatter`, so
every command writes it the same way. Saving a URL that is already saved
rewrites nothing. The golden file is
`testdata/golden/posting-senior-data-scientist-at-acme.md`
(`go test ./internal/posting -update`).

## Portal URLs

`Options.Portals` holds every `portals/*.yml`, loaded by the CLI whether or
not `preferences.yml` enables it ([ADR 0019](../../docs/adr/0019-portal-config-schema.md)).
A URL a config matches (its `detail_url`, else its listing host) is saved
with source `portal:<org>`, ID `portal:<org>:<id>` (the URL hash when the
pattern captures no id), `ats` from the config and the organisation's
`name` as company unless the page names another. The page itself is read
like any careers page. An invalid config fails every save with exit 3,
naming the file: config typos are loud (ADR 0014). Without a remembered
search, `seen.jsonl` restores the source from the ID (`source.SourceOf`).

## Manual steps

`SetManualSteps(path, steps)` (behind `caddie posting steps`,
[ADR 0026](../../docs/adr/0026-move-archive-and-trace.md)) works on a
posting in `postings/` or `manual/`. Frontmatter bytes are kept as written;
only the body changes. A missing section is appended at the end; an
existing one keeps its items (order, text, tick) and other lines, and new
`- [ ]` items go after its last item. Steps match trimmed,
whitespace-collapsed and case-insensitive, so a ticked item is never
re-added or unticked and a second run rewrites nothing. `ErrNoSteps` and
`ErrEmptyStep` are usage errors.

## Pasted text and linked pages

Title and company come from `--title`/`--company`, else a `Title:` or
`Company:`-style line (title also from a `# ` heading); nothing is guessed
from a line's position. Links: navigation, login, apply, share, social and
mail links are skipped; links in the posting's text rank above chrome.
Page text is quoted under `## Linked pages`, without lines the posting
already has, up to 8000 characters a page. A salary is taken only when the
posting states none and the pages state one figure.

## Fields

`internal/source` reads them; `save` lists the empty ones as
`missing_fields` and refuses a page it could not read. `pages_test.go` holds
one job page per organisation: add a case when a site changes.

## Contributing

- A new section cue is one word in `cues` plus a case in `sections_test.go`;
  a new link word goes in `linkWords` or `skipWords` with a case too.
- Never overwrite an existing posting: it may already be tailored.
