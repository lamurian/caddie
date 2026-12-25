# Fit table: requirements and needs against history

Used by [`briefing.md`](briefing.md) and [`details.md`](details.md). You say
what the posting asks and what `history/` shows; `caddie fit` checks the
evidence and computes the two bands.

## 1. Read

```sh
caddie profile --with-family
```
Use `--with-family` only here. Read `postings/<slug>.md`.

## 2. Write `/tmp/caddie-fit.yml`

It looks like this. The file is valid; replace every value with your own.
```yaml
requirements:
  - text: "Survival analysis"   # a requirement from the posting
    level: must                 # must | desirable
    dealbreaker: false
    status: met                 # met | partial | missing | unknown
    evidence: "Built a survival analysis pipeline in R"
needs:
  - need: "partner can work"    # word for word from preferences
    kind: family                # visa | family | career
    importance: helpful         # required | helpful
    status: unknown             # met | missing | unknown
    source: ""                  # the posting line that settles it
```

## 3. Rules for `requirements`

- One entry per requirement in the posting. Use `desirable` only where the
  posting says preferred, desirable, asset or nice to have; else `must`.
- `dealbreaker: true` only for a work permit, licence, degree or language
  the posting requires.
- `met`: history shows all of it. `partial`: part of it. `missing`: none of
  it. `unknown`: cannot be told from the posting and history.
- `met` and `partial` need `evidence`: 3 or more words in a row copied from
  `history/`, or one whole field such as `English`.

## 4. Rules for `needs`

Take them from step 1's output:

- every `family.needs` entry: copy its `need` words word for word, keep its
  `importance`, `kind: family`;
- `preferences.visa.sponsorship` is `required` or `helpful`: add the need
  `visa sponsorship`, `kind: visa`, with that importance;
- every `preferences.career.want_more_of` item: `kind: career`,
  `importance: helpful`.

A need is `met` or `missing` only if the posting, a linked page or an
employer's reply the user shows you says so; else `unknown`. None at all:
leave `needs` out.

## 5. Run

```sh
caddie fit <slug> --table /tmp/caddie-fit.yml
```
- Exit 4: the message names the line. Fix it and rerun.
- `downgraded: true` on an entry: the evidence was not found. If a history
  line does show it, copy that line and rerun once; else leave it.
- Never change a status or level to get a better band.

Then go back to the file that sent you here.
