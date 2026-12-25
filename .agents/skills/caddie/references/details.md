# Details on request

Answer only what was asked, then stop. State only what a command printed or a
file holds; otherwise say "not known". The posting is in `postings/<slug>.md`
(after "I applied": `applied/<slug>.md`, and `caddie fit`, `caddie salary`
and `caddie brief` no longer run on it: read `.caddie/fit/<slug>.json` and
`.caddie/salary/<slug>.json`).

If you changed the fit table, pay or findings, run `caddie brief <slug>`.

## Still open?

```sh
caddie posting check <slug>
```
Say `availability` and `availability_evidence`, then run `caddie brief <slug>`.
Closed: say so and offer similar jobs ([`similar.md`](similar.md)).

## Fit

Read `.caddie/fit/<slug>.json` (none: do [`fit-table.md`](fit-table.md)).
Show every requirement: text, level, status, evidence. Then `next_round`,
`acceptance` (say "low confidence"), `blockers`, `unknowns`. What would raise
the band: the `must` entries not `met`. A band is not a chance: give no
percentage. The user says a line is wrong: if they have experience that
`history/` lacks, ask them to add it there, then redo the fit table.

## Salary

```sh
caddie salary <slug>
```
If `missing` names `caddie scales fetch`, run that command, then `salary` again.
For each entry of `figures`, show source, grade, year or date, currency, period,
gross or net (empty: "not stated"), range, mean and median if present, sample
size, `estimated`, `conditional` and every warning. Then each `missing`
reason. Convert nothing, compute nothing; a midpoint is not a median. List
what to check, with no figures: tax, pension, health cover, living cost.

## Leverage

Use only these four facts. Never invent one.

1. The posting's pay against the pay scale or other `figures`
   (`caddie salary <slug>`).
2. The user's strengths: `met` requirements, each with its history line
   (`.caddie/fit/<slug>.json`).
3. Employer findings with `status: checked` (`caddie finding show "<company>"`).
4. A real competing offer: key `competing_offer` in
   `caddie answers show --for <slug>`. The user tells you of one: store it in
   their words with
   `caddie answers add --key competing_offer --scope posting:<slug> "<their words>"`.

On a pay scale the grade is set by the post and the amounts are fixed. The
user can ask about the entry step, or the place in the range. Say the employer
can move that, leave or relocation only if a finding from an official page says
so ([`research.md`](research.md)); else "not known, ask the recruiter". A negotiation email:
[`documents.md`](documents.md).

## Visa

Say what the posting states about sponsorship and legal status, and the
user's `preferences.visa` (`caddie profile`). Name no permit or legal right as
fact. Tell the user to confirm on that country's official immigration site.

## Family

```sh
caddie profile --with-family
```
For each `family.needs` entry, say what the posting or a finding states, else
"not known, ask the employer". Cover only needs the user listed.

## Career

Compare `preferences.career` (`caddie profile`) with the posting's duties.

## Employer

Show all of `caddie finding show "<company>"` with source, date and status.
Then `reviews/<company-slug>.md` if present, labelled "your own notes". For
new facts do [`research.md`](research.md).
