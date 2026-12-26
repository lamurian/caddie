# Setup: the first-run check

The files about the user are private and git-ignored. A new session in the
cloud starts from a fresh copy without them, so ask again each time.

## 1. Check

Run `caddie validate`.

- Exit 0: go back to the user's request.
- `command not found`: run `mise run compile` (no mise:
  `go install ./cmd/caddie`), add Go's `bin` folder to `PATH`, try again.
- `file not found`: go to step 2. Do this before the user's request, even if
  they already shared a job; keep the link for afterwards.
- Another message: show it (file, key or line), fix the file with the user,
  run `caddie validate` again.

## 2. Ask

1. Run `caddie init --questions`. It prints `missing` and `questions`, each
   with `id`, `prompt`, `kind`, `default`, `options`, `required` and `core`.
2. If `about.summary` is asked: read the files in `history/` and draft a
   summary of two or three sentences. Use only facts written there.
3. Ask every question with `core: true`, and no other, in one message, as a
   numbered list with defaults and options. Show your draft at
   `about.summary` and say "OK" accepts it. Say which answers are required,
   that the rest may be skipped, that the answers are not committed, and that
   other settings keep their defaults until they ask. Stop and wait.
4. A required answer is missing: ask for it again. Never guess a name,
   nationality or right to work, and never take one from another file.
5. Ask for no password or API key: the user types keys into `.env` themselves.

## 3. Write

1. Write the replies as JSON to a new file outside the repository, keyed by
   `id`. Lists are arrays, numbers are numbers, skipped questions are left
   out. Example: `{"about.name": "Jane Doe", "about.summary": "…",
   "about.languages": ["English (C2)"], "salary.minimum": 60000}`.
2. Run `caddie init --answers <file>`, then delete the file. Exit 2: ask the
   question it names again.
3. Never commit `history/about.md`, `preferences.yml` or `answers.yml`, never
   use `git add -f`, and never copy these answers into another tracked file.

## 4. Confirm

1. `caddie validate` must exit 0.
2. Run `caddie scales fetch` once: it downloads the official pay scales to
   this machine, for the user's own use. Show the `reason` of any that failed,
   and go on.
3. `caddie doctor`: show each `fail` line and stop. `warn` is fine.
4. Go on with what the user first asked for. If they already
   pasted a job, save that text; do not ask for it again.

To change a setting later, edit `preferences.yml`, `answers.yml` or
`history/about.md` with the user, then run `caddie validate`.
