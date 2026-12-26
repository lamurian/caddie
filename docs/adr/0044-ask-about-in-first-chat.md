# 0044. Ask who the user is in the first chat; store nothing in the repository

- **Status:** Accepted
- **Date:** 2026-12-26
- **PRD refs:** §12.2, §12.7, D16

## Context

`history/about.md` holds the user's name, nationality and right to work, and
is git-ignored. A cloud session starts from a fresh clone, so the file is
missing there. `caddie validate` did not look at it and `caddie init` did not
ask for it, so the agent found out only when `fit` or `verify` failed.

Keeping the file in a private repository or an environment variable was
considered. The user prefers to answer again in each new session.

## Decision

- `history/about.md` is a third setup file next to `preferences.yml` and
  `answers.yml` ([ADR 0032](0032-setup-init-and-schemas.md)).
  `caddie validate` fails with exit 3 while it is missing and 4 when it is
  malformed; `caddie init` asks for it and writes it (mode 0600, never
  overwriting).
- Name and summary are required, because every document needs them. The agent
  drafts the summary from the tracked history files; the user approves it.
- Each question has a `core` flag. In the first chat the agent asks only the
  core questions; the others keep their default. A test checks that no
  question outside the core is required.
- `scripts/guard-workspace.sh` refuses `history/about.md`, `preferences.yml`,
  `answers.yml` and `.env`, so `git add -f` does not get past the hook.

## Consequences

- `caddie init --answers` with `{}` no longer works while `about.md` is
  missing: there is no default for a name.
- In the cloud, saved postings, applications and logged outcomes are lost with
  the session too. Work that must last needs a local checkout.
- The approved summary counts as a source for `caddie verify`, so an invented
  claim in it would pass. That is why the draft may use only tracked facts.
