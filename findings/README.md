# findings/

Sourced facts about employers, one file per company:
`findings/<company-slug>.md`. **Only `caddie` writes here**; your own
opinions belong in [`reviews/`](../reviews/README.md)
([ADR 0034](../docs/adr/0034-findings.md)).

## Commands

```bash
caddie finding add "Acme" --kind funding --date 2026-11-30 \
  --source https://acme.example/budget \
  --quote "<at least five words copied from that page>" "<one-line fact>"
caddie finding show "Acme"
```

Kinds: `funding`, `stability`, `news`, `structure`, `hiring`. `--date` is
when the fact was published or stated. The company may be a name, a slug or
a [portal](../portals/README.md) org such as `who`, which resolves to the
portal's name.

## What `add` checks

| The source page | Result |
|-----------------|--------|
| holds the quote | stored as `checked` |
| is readable but lacks the quote | refused (exit 7), nothing written |
| cannot be read (HTTP error, PDF, no text) | stored as `unchecked` |
| is on a private, loopback or link-local address | refused (exit 7) |
| is on a `no_fetch` portal's domain (terms forbid it) | not requested; refused (exit 7): read it yourself |

Matching ignores whitespace, case, HTML entities and typographic quotes and
dashes. It proves the words are on the page, not that the summary is fair.

## Staleness

Computed when read, counted from the checked date: `news` and `hiring` after
30 days, the rest after 180. Stale findings are marked, never deleted. Adding
the same fact and source again refreshes the checked date.

## Format (PRD §12.9)

Do not edit by hand: an unreadable line is exit 4 with its file and line.
Never record facts about named private individuals.

## Contributing

Personal data: everything except this README and `.gitignore` is ignored
([ADR 0024](../docs/adr/0024-workspace-readmes.md)). Fixtures belong in
`testdata/`.
