# Outcomes, follow-ups and interview preparation

## Log what happened

Only log what the user said happened.
```sh
caddie outcome add <slug> <stage>
```
Stages: `applied`, `test`, `interview`, `offer`, `accepted`, `rejected`,
`withdrawn`, `no_reply`. Add `--on <YYYY-MM-DD>` if it was not today, and
`--note "<one line>"` if useful.

- `applied` only after the user says they applied. It moves the posting,
  briefing and documents to `applied/`. Tell the user what `moved`.
- Exit 6: the message gives the order (usually: log `applied` first, if they
  did apply). Tell the user. Never delete or move files yourself.
- `caddie outcome list <slug>` shows what is logged.

## Follow-ups

```sh
caddie follow-ups --json
```
All three lists empty: say "Nothing to follow up." Otherwise show:

- `follow_ups`: title, company, `days_overdue`. Ask what happened and offer
  to log it, or to draft a `follow-up` email
  ([`documents.md`](documents.md)).
- `deadlines`: title, company, date, days left; passed ones marked PASSED.
- `manual_steps`: old checklists. Tick a `- [ ]` item only if the user says
  they did it.

Then stop.

## How am I doing

```sh
caddie outcome stats
```
Show the counts. Show `rate` only when it is not empty, else show `note`.
Never work out a percentage.

## Interview preparation

1. The user got an interview: `caddie outcome add <slug> interview`.
2. Read `applied/<slug>.md`, `.caddie/fit/<slug>.json`, and run:
```sh
caddie profile
caddie answers show --for <slug>
caddie finding show "<company>"
```
3. Give: likely questions, one per requirement (at most eight), each with the
   user's matching history line; for each gap an honest answer; three
   questions for them about what the posting leaves out. Add no other fact.
4. After the interview offer a `thank-you` email
   ([`documents.md`](documents.md)).
