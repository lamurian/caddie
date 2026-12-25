# Setup: the first-run check

## 1. Check

Run `caddie validate`.

- Exit 0: go back to the user's request.
- `command not found`: run `mise run compile` (no mise:
  `go install ./cmd/caddie`), add Go's `bin` folder to `PATH`, try again.
- `file not found`: go to step 2.
- Another message: show it (file, key or line), fix the file with the user,
  run `caddie validate` again.

## 2. Ask

1. Run `caddie init --questions`. It prints `missing` and `questions`, each
   with `id`, `prompt`, `kind`, `default` and `options`.
2. Ask them all in one message, as a numbered list with defaults and options.
   Say an empty reply keeps the default. Stop and wait.
3. Ask for no password or API key: the user types keys into `.env` themselves.

## 3. Write

1. Write the replies as JSON to a new file outside the repository, keyed by
   `id`. Lists are arrays, numbers are numbers, skipped questions are left
   out. Example: `{"roles.exclude": ["intern"], "salary.minimum": 60000}`.
   All skipped: `{}`.
2. Run `caddie init --answers <file>`, then delete the file. Exit 2: ask the
   question it names again.

## 4. Confirm

1. `caddie validate` must exit 0.
2. Run `caddie scales fetch` once: it downloads the official pay scales to
   this machine, for the user's own use. Show the `reason` of any that failed,
   and go on.
3. `caddie doctor`: show each `fail` line and stop. `warn` is fine.
4. No `history/about.md`: ask the user to add their history first
   ([`history/README.md`](../../../../history/README.md)). Without it no
   fit or document can be made.
