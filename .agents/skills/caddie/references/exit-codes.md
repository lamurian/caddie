# Exit codes: what each command returns

Every `caddie` command exits with one of these codes; errors go to stderr
as one line, `caddie <command>: <message>`. Branch on the code, then read
the message. A code not listed for a command is exit 9: report it.

<!-- exit-codes:begin -->
| Code | Meaning | What the agent does |
|------|---------|---------------------|
| 0 | Success | Continue |
| 1 | A check failed (`doctor` found a problem; `verify` found an untraceable claim) | Read the output, fix the cause, rerun |
| 2 | Usage error: unknown command, bad flag or argument | Fix the command line |
| 3 | Configuration error: `.env`, an env var or `preferences.yml` is invalid or missing | Show the message to the user |
| 4 | Malformed input: `history/` or a posting breaks its schema; the message names file and line | Show the file and line to the user |
| 5 | Not found: no job posting at a URL, an unknown slug or a missing file | Check the URL, slug or path |
| 6 | Illegal posting status transition | Do not edit `status` by hand; follow the workflow |
| 7 | Refused by a safety rule: `posting save` of a closed job without `--force`; `render` on an unverified or edited draft; `finding add` with a quote not on the page; a request to a private address or a `no_fetch` site | Stop; never work around it |
| 8 | External tool or network failure: HTTP or `quarto` | Run `caddie doctor`, retry once, then tell the user |
| 9 | Internal error | Report it to the user |
<!-- exit-codes:end -->

## By command

Every command exits 0 on success, 2 on a bad flag or argument and 3 on an
invalid `.env`; those are left out below unless something else causes them.

- `caddie init`: 2 a reply that does not fit its question (or, with
  `--answers`, an unknown question id or bad JSON): ask again; 3 or 4 an
  existing `preferences.yml` or `answers.yml` is invalid (file named);
  5 the `--answers` file is missing.
- `caddie validate [preferences|answers]`: 3 a file is missing (run the
  first-run check in `setup.md`) or `preferences.yml` is invalid; 4
  `answers.yml` is malformed.
- `caddie doctor`: 1 a `fail` line: show it verbatim and stop (`warn` is
  fine).
- `caddie profile`: 3 `preferences.yml` missing or invalid; 4 `history/`
  breaks its schema.
- `caddie similar <slug>`: 2 a bad slug or `--limit`; 3
  `preferences.yml` or a `portals/*.yml` is invalid; 4 the posting is
  malformed; 5 no saved posting; 8 every source failed.
- `caddie seen add|list`: nothing else; a bad `seen.jsonl` line is a
  `problems` entry, not an error.
- `caddie posting save <url>|--text <file|->`: 2 not an http(s) URL, or
  unusable text; 3 a `portals/*.yml` is invalid; 5 the page has no job
  posting, or no such file; 7 the job is closed (show the evidence;
  `--force` only if the user asks; a page that is gone cannot be saved), or
  a private address or `no_fetch` site (paste the text instead); 8 the page
  could not be fetched: retry once, then give the user the URL.
- `caddie posting add-page <slug> <url>|--text <file|->`: 2 a bad slug, URL
  or text; 3 a `portals/*.yml` is invalid; 4 the posting is malformed; 5 no
  posting in `postings/` or no such file; 7 a private address or `no_fetch`
  site; 8 the page could not be fetched, nothing changed.
- `caddie posting check <slug>`: 2 a bad slug; 3 a `portals/*.yml` is
  invalid; 4 the posting is malformed; 5 no posting in `postings/`; 8 the
  page or listing could not be fetched, nothing changed. `closed` is exit 0.
- `caddie finding add|show`: 2 a bad argument or field; 3 a `portals/*.yml`
  is invalid; 4 the findings file is malformed; 7 (`add`) the quote is not
  on the page, or the source is a private address or a `no_fetch` site.
- `caddie salary <slug>`: 2 a bad slug, `--country` or `--isco`; 3 a
  `portals/*.yml` or pay scale file is invalid; 4 the posting is
  malformed; 5 no posting in `postings/`. No figure is still exit 0.
- `caddie answers add|show|list`: 2 bad `--key`, `--scope` or slug; 4
  `answers.yml` (file and line given) or the `--for` posting is
  malformed; 5 `--for` names no posting in `postings/`, `manual/` or
  `applied/`.
- `caddie verify <doc.md>`: 1 untraceable claims, one per line; 4
  `history/`, `answers.yml` or the posting is malformed; 5 no such file.
- `caddie keywords <posting.md> <doc.md>`: 0 whatever the coverage; 4
  `history/` is malformed; 5 a file is missing.
- `caddie render resume|cover-letter <slug>`: 2 unknown kind; 3 template
  missing or `preferences.yml` invalid; 4 `history/` or the posting is
  malformed; 5 no draft or no posting; 6 the posting is in `applied/` or
  `manual/`, or its status is past `rendered`; 7 the draft is unverified
  or changed since `caddie verify`: verify again; 8 quarto failed.
- `caddie outcome add <slug> <stage>`: 2 unknown stage, a bad or future
  `--on`, or a note of several lines; 3 `preferences.yml` invalid; 4 the
  posting, `history/` or the fit result is malformed; 5 no posting
  anywhere; 6 `applied` twice, a later stage before `applied`, anything
  after `accepted`, `rejected` or `withdrawn`, or `applied/<slug>`
  exists: tell the user, never delete anything.
- `caddie outcome list [<slug>]`: 5 an unknown slug; a bad
  `outcomes.jsonl` line is a `problems` entry. `caddie outcome stats`:
  nothing else.
- `caddie follow-ups`: 3 `preferences.yml` invalid (a negative
  `apply.deadline_warning_days`); 4 a posting in `applied/`, `manual/` or
  `postings/` is malformed or has a date that is not `YYYY-MM-DD` (file
  named): show it to the user.
