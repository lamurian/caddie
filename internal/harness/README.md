# internal/harness/

The harness check of PRD §13: does Caddie behave the same in every harness
and model? Used by [`cmd/harnesscheck`](../../cmd/harnesscheck/README.md)
only; `caddie` does not import it. Runbook:
[`docs/harness-check`](../../docs/harness-check/README.md).

| Files | Do |
|-------|----|
| `workspace.go` | `New`: a fixture workspace with built binaries and `bin/caddie` |
| `shim.go`, `events.go` | run `caddie`, pass input, output and exit code through, log the call |
| `snapshot.go` | see guarded files changed other than by `caddie` |
| `run.go`, `drafts.go` | send the fixed prompts to a harness; record draft states |
| `expect.go` | read `expected.yml` and the prompts |
| `result.go`, `facts.go` | read verdict, bands, figures… from the logged output |
| `checks.go`, `actions.go` | the rows of a scenario's table |
| `compare.go`, `statuses.go`, `report.go` | compare runs and print the report |

Choices a change must keep:

- A scenario counts only with a start, an end and a harness exit of 0.
  Anything else is `not run`, which never passes.
- Facts come from what `caddie` printed, never from the agent's replies.
- Slugs and free text are not compared. Requirement statuses are reported,
  not failed.
- The shim drops the caller's `CADDIE_*` variables and pins the workspace.
- Change detection compares hashes between calls: a change made and undone
  between two calls is not seen.

## Contributing

`standin_test.go` answers every prompt with the commands of the skill and
runs them through the real binary; keep it and `expected.yml` in step. It
makes no request: the fixtures name no country that `salary` would look up.
