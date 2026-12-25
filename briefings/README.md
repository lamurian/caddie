# briefings/

One page per posting, `briefings/<slug>.md`, ending in **apply**, **ask
first** or **skip**. `caddie brief <slug>` writes it
([ADR 0039](../docs/adr/0039-briefing-page.md)).

```bash
caddie fit <slug> --table -   # needed first
caddie salary <slug>          # needed first
caddie brief <slug>           # writes the page, prints the verdict
```

`caddie outcome add <slug> applied` moves the page to `applied/<slug>/`.

## Slots

The agent writes only inside the four marked places: `career`, `leverage`,
`documents` and `contact`. Each takes one line of at most 160 characters:

```
<!-- slot:leverage -->(not written yet)<!-- /slot:leverage -->
```

Run `caddie brief <slug>` again after writing. It keeps the slot text and
refuses (exit 7, page untouched) a number that no input states, a second
line, or broken markers. **Anything written outside a slot is lost.**

## Contributing

Private data: the page names family needs, so everything except this README
and `.gitignore` is ignored ([ADR 0024](../docs/adr/0024-workspace-readmes.md)).
Fixtures belong in `testdata/briefing/`.
