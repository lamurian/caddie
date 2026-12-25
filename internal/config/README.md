# internal/config/

Loads Caddie's settings ([PRD §12.7–12.8](../../PROPOSAL.md)).

- **`.env` and env vars** (`config.go`, `dotenv.go`): `Load` reads `.env`
  from the current directory, then real environment variables. Precedence is
  env var > `.env` > built-in defaults; an empty value falls back to the
  default. Defaults equal `.env.example` (a test checks this). A malformed
  line is an error naming the file and line; an unknown key is an error too,
  except the removed v2 settings (browser, handoff), which are ignored.
- **`preferences.yml`** (`preferences.go`, `navigator.go`):
  `LoadPreferences` parses it strictly (typos are errors; negative amounts
  and day counts too). Removed keys (`ranking`, `roles.include`,
  `apply.require_gate`) are accepted, ignored and listed by `RemovedKeys`.
  [`schemas/preferences.schema.json`](../../schemas/README.md) mirrors the
  struct; `schema_test.go` keeps them in step. The `contact` and `family`
  blocks never serialise to JSON, so they cannot leak by accident.
- `Config.Resolve` turns a path relative to `CADDIE_WORKSPACE` into a real path.

Every error wraps `ErrConfig` or `ErrNoPreferences`, which the CLI maps to
exit code 3 ([ADR 0014](../../docs/adr/0014-cli-contract.md)).

## Contributing

- A new setting goes in `.env.example` (or `preferences.example.yml`, the
  schema and, if users should be asked, `internal/setup`), the defaults
  here and a test, in the same change.
- Never log or print secret values; never add a real value to a fixture.
- Never let a default weaken the fidelity check
  ([ADR 0004](../../docs/adr/0004-fidelity-check.md)).
