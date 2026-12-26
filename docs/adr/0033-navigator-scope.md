# 0033. Caddie is a navigator, not a form-filler

- **Status:** Accepted
- **Date:** 2026-12-25
- **PRD refs:** §1–§9, D21, D22, D27, D28

## Context

Caddie started from a broad search and ended in a browser filling forms.
Both ends were weak. Boards keep pages up after a role closes, and `search`
has no open check. The submit gate was only an instruction: `caddie browse`
passes any click through. The browser also forces Docker on every user,
because `doctor` fails without it (ADR 0023).

What the user needs is guidance: what to know before applying to one job.

## Decision

- Work starts from **one posting**: a link or a pasted job description.
- Caddie answers with a **one-page briefing** that ends in *apply*, *ask
  first* or *skip*. Detail comes only when the user asks for it.
- **Caddie never opens, fills or submits an application form.** `browse`,
  `docker/`, the proxy, stored logins and the gate message are removed.
- `posting save` follows links from the posting **one hop**, at most five
  pages, and records which page each fact came from. It refuses private
  and loopback addresses. Pages it cannot read are pasted by the user.
- Every posting is `open`, `closed` or `unconfirmed`. Only the employer's
  own page or API gives `open`: a future deadline, or a current entry in
  its job listing (WHO's listing states no deadlines). A page that merely
  loads, or a job board's own expiry date, is `unconfirmed`.
- `search` becomes `similar <slug>`, seeded by a saved posting. Closed
  results are dropped; the order is computed by the binary.
- The skill stays in `.agents/skills/` alone. `AGENTS.md` points job
  seekers to it, so harnesses that do not scan that path need no copy.

Intake details (task 10.2):

- One HTTP client refuses private, loopback, link-local, multicast and
  carrier-grade NAT addresses, checking the address it dials; behind a
  proxy it checks the target's name and what it resolves to locally.
- A `no_fetch` site (ADR 0034) is never requested: a URL given by the user
  is exit 7, a followed link is recorded as not read. The user pastes it.
- Followed links are chosen by fixed word lists. Their text is quoted data
  under `## Linked pages`. A salary is taken only when the posting states
  none and the pages state exactly one.
- Pasted text never makes a job `open`; it can close it. It is never
  requested from its `--url`.

## Supersedes

[0002](0002-sandboxed-browser.md), [0003](0003-human-submit-gate.md),
[0005](0005-credentials.md) and [0023](0023-doctor-browser-stack.md) in
full; the application parts of [0006](0006-portals-and-manual.md),
[0011](0011-posting-state-machine.md) and
[0026](0026-move-archive-and-trace.md); the `search` command and ranking in
[0016](0016-job-ids-and-search-memory.md).

## Consequences

- The promise behind the submit gate gets stronger: Caddie has no way to
  submit. `AGENTS.md` hard rule 3 is reworded to say so.
- Docker is no longer needed. The user types form answers themselves;
  `answers show --form` still prints the stored ones to copy.
- Existing `applied/` and `manual/` files stay readable by `follow-ups`;
  nothing new is routed to `manual/`.
- Finding a first job to look at is the user's task.
