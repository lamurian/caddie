# cmd/harnesscheck/

A development tool for the harness check, not part of Caddie: `new`, `run`,
`compare` and the `shim` behind a fixture workspace's `bin/caddie`. How to
use it: [`docs/harness-check`](../../docs/harness-check/README.md).

It only reads its arguments and calls
[`internal/harness`](../../internal/harness/README.md). Exit codes: 0, 1
(`compare` did not pass), 2 bad command line, 9 any other error; `shim` exits
as `caddie` did.

## Contributing

Put logic in `internal/harness`, where it is tested.
