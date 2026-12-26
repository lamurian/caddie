# Exit codes: what each command returns

Every `caddie` command exits with one of these codes; errors go to stderr
as one line, `caddie <command>: <message>`. Branch on the code, then read
the message. A code not listed for a command is exit 9: report it.

<!-- exit-codes:begin -->
| Code | Meaning | What the agent does |
|------|---------|---------------------|
| 0 | Success | Continue |
| 1 | A check failed (`doctor` found a problem; `verify` found an untraceable claim) | Read the output, fix the cause, rerun |
| 2 | Usage error: unknown command, bad flag or argument, or unusable pasted text | Fix the command line |
| 3 | Configuration error: `.env`, an env var, `preferences.yml`, a `portals/` file or a pay scale file is invalid or missing | Show the message to the user |
| 4 | Malformed input: `history/`, a posting, `answers.yml`, a fit table or a findings file breaks its format; the message names the file, and the line where it can | Fix a fit table you wrote; show any other file and line to the user |
| 5 | Not found: no job posting at a URL, an unknown slug, a missing file, or no `fit` or `salary` result for `brief` | Check the URL, slug or path; run the command the message names |
| 6 | Illegal posting status transition or outcome order | Do not edit `status` by hand; follow the workflow |
| 7 | Refused by a safety rule: `posting save` of a closed job without `--force`; `render` on an unverified or edited draft; `finding add` with a quote not on the page; `brief` with slot text it cannot keep; a request to a private address or a `no_fetch` site | Never work around it; do only what the message or the workflow says |
| 8 | External tool or network failure: HTTP, `quarto`, or no pay scale could be fetched | Run `caddie doctor`, retry once, then tell the user |
| 9 | Internal error | Report it to the user |
<!-- exit-codes:end -->

## By command

Every command exits 0 on success, 2 on a bad flag or argument and 3 on an
invalid `.env`; those are left out below unless something else causes them.

- `caddie init`: 2 no input at all, a reply that does not fit, no name or summary, or with
  `--answers` an unknown id or bad JSON; 3 or 4 an existing settings file is
  invalid; 5 no `--answers` file.
- `caddie validate [about|preferences|answers]`: 3 a file is missing (see
  `setup.md`) or `preferences.yml` is invalid; 4 `about.md` or
  `answers.yml` is malformed.
- `caddie doctor`: 1 a `fail` line: show it and stop (`warn` is fine).
- `caddie profile`: 3 `preferences.yml`; 4 `history/`.
- `caddie posting save <url>|--text <file|->`: 2 not an http(s) URL, or
  unusable text; 3 a `portals/*.yml`; 5 no job posting on the page, or no
  such file; 7 closed (`--force` only if the user wants it saved anyway; a
  page that is gone cannot be saved), a private address or a `no_fetch` site
  (paste the text); 8 not fetched: retry once, then ask for the text.
- `caddie posting add-page <slug> <url>|--text <file|->`: 3 a portal; 4 the posting;
  5 no posting in `postings/` or no such file; 7 private address or `no_fetch`
  site; 8 not fetched, nothing changed.
- `caddie posting check <slug>`: 3 a portal; 4 the posting; 5 not in `postings/`; 8 not
  fetched, nothing changed. `closed` is exit 0.
- `caddie finding add|show`: 2 a bad kind, date, URL or a short quote; 3 a
  portal; 4 the findings file; 7 (`add`) the quote is not on the page, or a private address
  or `no_fetch` site.
- `caddie fit <slug> --table <file|->`: 4 the table (file and line given),
  `history/` or `answers.yml`; 5 not in `postings/`, or no table file.
- `caddie salary <slug>`: 2 bad `--country` or `--isco`; 3 a portal or pay
  scale file; 4 the posting; 5 not in `postings/`. No figure is exit 0.
- `caddie scales fetch [<scale>…]`: 3 a recipe; 5 unknown scale name; 8 every
  scale tried failed. One failure among several is exit 0: show its `reason`.
  `caddie scales list`: 3 a recipe.
- `caddie brief <slug>`: 3 preferences or a portal; 4 the posting, a saved
  result or a findings file; 5 no `fit` or
  `salary` result (run the command named), or not in `postings/`; 7 a slot it
  cannot keep: fix that line, or delete the page to start over.
- `caddie similar <slug>`: 3 `preferences.yml` or a portal; 4 the posting; 5
  no saved posting; 8 every source failed.
- `caddie seen add|list`: nothing else.
- `caddie answers add|show|list`: 2 bad `--key`, `--scope` or slug; 4
  `answers.yml` or the posting; 5 `--for` names no posting.
- `caddie verify <doc.md>`: 1 untraceable claims, or none at all; 2 a bad
  email file name; 4 `history/`, `answers.yml` or the posting; 5 no file.
- `caddie keywords <posting.md> <doc.md>`: 0 whatever the coverage; 4 `history/`;
  5 a file is missing.
- `caddie render resume|cover-letter <slug>`: 3 template or preferences; 4
  `history/` or the posting; 5 no draft or posting; 6 the posting is already sent; 7 run `verify` again; 8
  quarto failed.
- `caddie outcome add <slug> <stage>`: 2 unknown stage, bad or future `--on`,
  note of several lines; 3 preferences; 4 the posting or `history/`; 5 no posting; 6 `applied`
  twice, a later stage before `applied`, or anything after `accepted`,
  `rejected` or `withdrawn`: tell the user, delete nothing.
- `caddie outcome list [<slug>]`: 5 unknown slug. `caddie outcome stats`:
  nothing else.
- `caddie follow-ups`: 3 `preferences.yml`; 4 a malformed posting or date.
