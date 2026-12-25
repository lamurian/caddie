# Similar jobs

## 1. Start from a saved posting

No `<slug>` in `postings/` or `applied/`: do step 1 of
[`briefing.md`](briefing.md) first.

## 2. Search

```sh
caddie similar <slug> --limit 10
```
Exit 8: every source failed; try once more later. Exit 3 or 4: show the
message.

## 3. Show

In the order printed, numbered: title, company, location, `availability` with
`availability_evidence`, and `score` with its `points`. Then say how many were
closed (`closed_dropped`) and hidden (`hidden_seen`), and list `notices`.
`unconfirmed` means it may be closed. No results: say so, show the notices.

Then record what you showed:
```sh
caddie seen add <id> <id> --shown
```
and stop.

## 4. The user answers

- Rejects some: `caddie seen add <id> --rejected`. They stay hidden.
- Picks one: `caddie posting save <url>`, then follow
  [`briefing.md`](briefing.md) from step 1's exit handling.
- Wants hidden ones: `caddie similar <slug> --include-seen`.
- Asks what was rejected: `caddie seen list --rejected`.
