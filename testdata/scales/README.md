# testdata/scales/

**Every number here is invented.** Official pay figures are never tracked
([ADR 0043](../../docs/adr/0043-pay-scales-not-tracked.md)).

| Directory | Holds |
|-----------|-------|
| [`documents/`](documents/README.md) | Index pages and `pdftotext -layout` text in the layout of the real ones |
| [`fetched/`](fetched/README.md) | The scale files that `caddie scales fetch` makes of them |

The XML documents are generated in `internal/scales/fake_test.go`.

## Contributing

Never paste from a real document: copy its layout and invent the numbers.
