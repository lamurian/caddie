# internal/briefing/

`caddie brief <slug>`: the one-page briefing (PRD §6.2,
[ADR 0039](../../docs/adr/0039-briefing-page.md)). It reads the posting, the
saved `fit` and `salary` results, the findings and the preferences. It
requests nothing and judges nothing.

| File | Holds |
|------|-------|
| `briefing.go` | `Run`, `Options`, `Result`, `ErrSlot` |
| `load.go` | Reading the inputs; which saved results are out of date |
| `needs.go` | Dealbreakers and needs, from the table and the preferences |
| `verdict.go` | The rules in order; the first that applies decides |
| `page*.go` | The page in PRD order, every list capped |
| `text.go` | Making untrusted text and links harmless; money |
| `slots.go` | Keeping the agent's slot text; the number check |

`Result`: `slug`, `path`, `at`, `verdict` (`apply`, `ask_first`, `skip`),
`rule`, `reason`, `also_applies`, `open_questions`, `next_round`,
`acceptance`, `out_of_date`, `empty_slots`.

## Rules

- At most 60 lines. A new line on the page needs `TestOversizedPage` to
  still pass; a new list needs a cap with "and N more: `<command>`".
- Text from a posting, finding, table or source goes through `md`, `flat` or
  `link`. Commands on the page contain slugs only.
- Family: name the need and its status, nothing else from the preferences.
- Same inputs and date give the same bytes.

## Contributing

A new verdict rule changes PRD §6.2: add an ADR, and a case in
`verdict_test.go` alone and combined.
