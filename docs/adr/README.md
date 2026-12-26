# Architecture Decision Records

Decisions that shape Caddie, derived from the PRD's decision table
([PROPOSAL.md §4](../../PROPOSAL.md#4-decisions-and-rationale)). Agents must
read the ADRs a task lists before starting it, and must not contradict an
accepted ADR without superseding it.

| ADR | Title | PRD |
|-----|-------|-----|
| [0001](0001-skill-plus-cli.md) | Skill + single Go CLI; judgment vs mechanics | D1–D3 |
| [0002](0002-sandboxed-browser.md) | Sandboxed headless browser behind an egress allowlist | D4–D7 |
| [0003](0003-human-submit-gate.md) | Human submit gate | D8 |
| [0004](0004-fidelity-check.md) | Mandatory fidelity check before rendering | D9 |
| [0005](0005-credentials.md) | Credentials never enter the agent's context | D10 |
| [0006](0006-portals-and-manual.md) | Portal adapters and the manual checklist | D11–D12 |
| [0007](0007-plain-file-memory.md) | Plain-file, user-editable memory | D13 |
| [0008](0008-workspace-tracking.md) | Tracked workspace dirs; public history, private contact | D14–D15 |
| [0009](0009-history-schema.md) | History schema and identity source | D16–D17 |
| [0010](0010-quarto-rendering.md) | PDF rendering with Quarto + Typst | D18 |
| [0011](0011-posting-state-machine.md) | Posting frontmatter as a state machine; MIT licence | D19–D20 |
| [0012](0012-agentic-docs-and-line-limits.md) | Agentic docs and line limits | — |
| [0013](0013-dev-tooling.md) | Dev tooling: mise, lefthook and Renovate | — |
| [0014](0014-cli-contract.md) | CLI contract: exit codes, output, configuration | §7, §12.7–12.8 |
| [0015](0015-history-parser-details.md) | History parser details | §12.1–12.2 |
| [0016](0016-job-ids-and-search-memory.md) | Job IDs, search filtering and search memory | §6.1, §7, §12.5 |
| [0017](0017-posting-extraction.md) | Posting fetch and section extraction | §6.1, §12.3–12.4 |
| [0018](0018-board-matching-and-fair-limit.md) | Company boards match titles; `--limit` shared across feeds | §6.1, §7 |
| [0019](0019-portal-config-schema.md) | Portal config schema, IDs and enabling | §7, §11, D11 |
| [0020](0020-answers-scopes-and-form-keys.md) | Answers: scopes, lookup, form keys, round-trip | §6.3–6.4, §12.5 |
| [0021](0021-claim-extraction-and-non-factual-prose.md) | Claim extraction and non-factual prose | §6.2–6.3, §13, D9 |
| [0022](0022-render-naming-and-gate.md) | Render: PDF naming, the verified gate, the render directory | §6.2–6.3, §12.6, D9, D18 |
| [0023](0023-doctor-browser-stack.md) | Doctor checks the browser stack; a stopped stack fails | §9, §10, §13 |
| [0024](0024-workspace-readmes.md) | Workspace directories carry a tracked README | §11, D14 |
| [0025](0025-skill-in-agents-dir.md) | The skill lives in `.agents/skills/` | §8, §11, D1 |
| [0026](0026-move-archive-and-trace.md) | Move: archive layout, rollback, trace mount, manual steps | §6.4–6.5, §12.3, D8, D11–D12 |
| [0027](0027-follow-ups.md) | Follow-ups: boundaries, past deadlines, report shape | §6.5, §12.3, §12.7 |
| [0028](0028-portal-pagination.md) | Portal pagination: `pages` and `{page}` | §7, §11, D11 |
| [0029](0029-portal-deadline-timezone.md) | Portal deadline time zone (`deadline_tz`) | §7, §6.5, D11 |
| [0030](0030-portal-offset-paging.md) | Portal offset paging: `{offset}` and `page_size` | §7, §11, D11 |
| [0031](0031-portal-detail-slug.md) | Portal `detail_url`: optional trailing `{slug}` | §7, §11, D11 |
| [0032](0032-setup-init-and-schemas.md) | First-run setup: `caddie init`, `validate`, JSON schemas | §12.5, §12.7, §13 |
| [0033](0033-navigator-scope.md) | Caddie is a navigator, not a form-filler | §1–§9, D21, D22, D27, D28 |
| [0034](0034-findings.md) | Employer facts live in `findings/`, apart from `reviews/` | §6.2, §12.9, D23 |
| [0035](0035-fit-bands-and-outcomes.md) | Selection chances are bands; outcomes are logged | §6.2, §6.5, §12.10, D24, D26 |
| [0036](0036-salary-sources.md) | Salary figures name their source, in a fixed order | §6.2, §12.11, D25 |
| [0037](0037-similar-matching-and-scoring.md) | `similar`: what counts as similar, the score, the page limit | §6.6, §7, D27 |
| [0038](0038-salary-lookup.md) | Which pay scale a posting gets, and where a scale applies | §7, §12.11, D25 |
| [0039](0039-briefing-page.md) | The briefing page: slots, gates and staleness | §6.2, §7, D22 |
| [0040](0040-posting-fields.md) | Fields a job page shows are read, never guessed | §6.1, §12.3 |
| [0041](0041-status-and-outcomes.md) | Posting status: applied from any open state, outcomes logged | §6.5, §12.3 |
| [0042](0042-duty-stations.md) | Placing a duty station, and saying when it is not placed | §12.11, D25 |
| [0043](0043-pay-scales-not-tracked.md) | Pay figures are downloaded by the user, never tracked | §7, §12.11, D25 |
| [0044](0044-ask-about-in-first-chat.md) | Ask who the user is in the first chat; store nothing in the repository | §12.2, §12.7, D16 |

## Writing a new ADR

1. Copy [`template.md`](template.md) to `NNNN-short-title.md` using the next
   number.
2. Fill it in: under 100 lines, one decision, consequences stated honestly.
3. Add it to the table above.
4. To reverse a decision, write a new ADR. Then set the old one's status to
   `Superseded by NNNN`; never delete or rewrite it.

Statuses: `Proposed` → `Accepted` → (`Deprecated` | `Superseded by NNNN`).
