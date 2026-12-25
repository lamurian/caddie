# Reading one job page

Two optional keys of `portals/<org>.yml` that only `posting save` and
`posting check` use ([ADR 0040](../docs/adr/0040-posting-fields.md)).

## headquarters

A city and country, such as `Manila, Philippines`. A location that names
only "Headquarters" gets it appended, when the page's text says the
headquarters is in that city.

## job

For job pages that need JavaScript: how to read one job from the employer's
own API. `{id}` in `url` or `body` is the id `detail_url` captures. When the
list the API returns has no such id, the page is read as usual.

| Key | Meaning |
|-----|---------|
| `url`, `method`, `body` | The request, `GET` (default) or `POST`; the portal's `headers` apply |
| `json_path` | Dotted path to the job, or to a list holding it |
| `fields` | Key paths: `id`, `title`, `description` (HTML), all required; `location`, `deadline`, `grade`, `contract` |
| `headings` | CSS selector of section titles inside the description |

`deadline_tz` applies to `fields.deadline`. See [`un.yml`](un.yml).

## Discovery, not application

These portals usually need accounts and CAPTCHAs. You apply there yourself;
Caddie never fills in a form ([ADR 0033](../docs/adr/0033-navigator-scope.md)).
