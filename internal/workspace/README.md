# internal/workspace/

The workspace's shape and the posting lifecycle
([ADR 0008](../../docs/adr/0008-workspace-tracking.md),
[ADR 0011](../../docs/adr/0011-posting-state-machine.md), amended by
[0040](../../docs/adr/0040-status-and-outcomes.md)).

| File | Holds |
|------|-------|
| `layout.go` | `Layout`: paths of `postings/`, `applied/`, `manual/`, … and `Missing()` |
| `slug.go` | `Slug` / `PostingSlug`: ASCII, lower-case, accents stripped (`<title>-at-<company>`) |
| `posting.go` | `Posting`, the YAML frontmatter of `postings/<slug>.md`, and `ParsePosting` |
| `frontmatter.go` | `Posting.Frontmatter`: writes it back in PRD §12.3 order, unset values empty; `SetAvailability` rewrites only those lines |
| `state.go` | `Status` and `Transition(from, to)`: the only legal status changes |
| `advance.go` | `StatusPath` (the single steps from → to) and `AdvanceStatus`: rewrites a posting's `status` atomically, body byte for byte; same status → file untouched |
| `archive.go` | `Archive`, `ArchiveOptions`, `ArchiveResult`, `ErrDestExists`, `ErrBadArchive`: `postings/` → `applied/` ([ADR 0026](../../docs/adr/0026-move-archive-and-trace.md)) |
| `archive_plan.go` | Which drafts, PDFs, briefing and emails exist and land in `applied/<slug>/` |
| `archive_exec.go` | The journal: renames (copy + remove across devices), posting written after them, a final commit, rollback in reverse |
| `followups.go` | `FollowUps`, `FollowUpReport` and its entries: due follow-ups, open v2 manual steps, near or past deadlines ([ADR 0027](../../docs/adr/0027-follow-ups.md)) |
| `followups_scan.go` | Reads `<dir>/*.md` postings (missing dir = none) and the open `- [ ]` items of `## Manual steps` |

`AdvanceStatus` changes only the frontmatter in place. `Archive` relocates
the posting to `applied/<slug>.md`, its documents and briefing to
`applied/<slug>/` and the emails named by the caller to
`applied/<slug>/emails/`. Every check runs first; a failure mid-way, or of
the caller's `Commit`, is undone. `manual/` is only read.

`FollowUps` only reads; its clock is passed in, so tests fix the date, as
are the slugs whose application has ended.

## Contributing

- Add a status or transition only with an ADR amending 0040, and extend
  `state_test.go`, which checks every legal pair and rejects all others.
- Frontmatter fields follow PRD §12.3; add them to the fixture in
  `testdata/postings/` with the code.
- Archive tests swap the package vars `rename`, `writePosting` and
  `removeFile` to inject failures; they must not run in parallel.
- Illegal transitions wrap a sentinel the CLI maps to exit code 6.
