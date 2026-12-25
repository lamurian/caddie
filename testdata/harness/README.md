# testdata/harness/

Fictional settings and records that `harnesscheck new` puts into a fixture
workspace ([docs/harness-check](../../docs/harness-check/README.md)). Its
history is [`../history/`](../history/README.md).

| File | Becomes |
|------|---------|
| `preferences.fixture.yml` | `preferences.yml`: visa need, a required and a helpful family need, career direction, USD salary targets |
| `answers.fixture.yml` | `answers.yml` |
| `portal.fixture.yml` | `portals/globex-health.yml`: a fictional employer on the UN pay scale |
| `applied.fixture.md` | one old application, so that a follow-up is always due |
| `outcomes.fixture.jsonl` | `.caddie/outcomes.jsonl` of that application |

The names differ from the real ones because git ignores those. No date
here depends on the day of the run: open postings close in 2099, the closed
one and the old application are in 2024.

## Contributing

A change here changes what every run is compared with: update
[`expected.yml`](../../docs/harness-check/expected.yml) and mark earlier
results as made at an older commit.
