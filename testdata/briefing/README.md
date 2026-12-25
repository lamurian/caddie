# testdata/briefing/

Fictional inputs of the golden briefing page
(`../golden/briefing-health-data-lead-at-globex-institute.md`):

- `posting.md`: a saved posting with four duties.
- `table.yml`: its fit table, checked against `../history/`. One claim is
  invented on purpose, and one required family need is unknown.
- `preferences.fixture.yml`: salary, visa, family and career.
- `findings.md`: one fresh and one stale finding; stability is missing.

The test runs `fit` and `salary` on them (HTTP answers 404), so no saved
result is checked in.

## Contributing

Change a fixture, then `go test ./internal/briefing -update` and read the
diff of the golden page as a user would.
