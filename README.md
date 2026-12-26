# Caddie

A caddie carries the bag, knows the course and advises on the shot, but the
player takes the swing.

Caddie helps you with one job application at a time. It is one command line
program, `caddie`, plus an Agent Skill that your coding agent follows. You
give it a job link or the job text; it answers with a one-page briefing that
says **apply**, **ask first** or **skip**, and why. Then it helps with pay,
your CV and letter, emails, follow-ups and similar jobs. It **never fills in
or submits an application form**: you apply yourself.

## Install

```bash
mise install      # pinned Go, Quarto (for PDFs), linters and git hooks
mise run init     # build caddie, then a short Q&A that writes your settings
```

Without mise: `go install ./cmd/caddie`, and install Quarto yourself if you
want PDFs.

## First run

1. Write your career history in **`history/`**, the only source of facts for
   every CV and letter ([schema](history/README.md)).
2. Answer the questions of `mise run init` (or let your agent ask them). They
   go to `preferences.yml` and `answers.yml`, which git ignores.
3. Optional: put API keys in `.env`.
4. Run `caddie scales fetch`: it downloads the official pay scales to this
   machine, for your own use. Reading PDFs needs `pdftotext` (poppler-utils).
5. Check: `caddie doctor` (`warn` lines are fine).

## Using it

Start your agent in this folder and talk to it:

```text
You:    https://careers.example.org/job/123  should I apply?
Agent:  (saves the posting, checks history, pay and the employer, then shows
         a one-page briefing)  Verdict: ASK FIRST. Your visa need is not
         settled. Details, a CV and letter, or similar jobs?
You:    what is it worth, and what can I negotiate?
Agent:  (the pay figures with their sources, and the facts you can lean on)
You:    write the CV and letter
Agent:  (asks what it does not know, shows checked drafts, renders PDFs)
You:    I applied          ... weeks later:  I got an interview
Agent:  (logs it, then prepares likely questions from your own history)
```

## Which agents

The skill has one home: [`.agents/skills/caddie/`](.agents/skills/README.md).

- Agents that scan `.agents/skills/` (for example Pi and Goose) find it.
- Agents that read [`AGENTS.md`](AGENTS.md) but not that folder (for example
  Claude Code) are sent to the skill by its first line.
- Any other: tell it "read `.agents/skills/caddie/SKILL.md` and follow it".

It needs a shell and file access. Web search is optional. In Claude Code, a
large and a small model gave the same verdicts, bands and pay in ten test
scenarios ([results](docs/harness-check/results.md)). Pi, Goose: not tried.

## Limits

- **Bands are not odds.** `strong`, `competitive`, `stretch` and `unlikely`
  count which requirements your history covers. Nobody knows the other
  applicants.
- **Pay** comes only from named sources. The Islamic Development Bank publishes
  no scale, so there is none. Current job adverts need free Adzuna keys
  (`CADDIE_ADZUNA_APP_ID`, `CADDIE_ADZUNA_APP_KEY` in `.env`).
- **McKinsey cannot be fetched**: its terms forbid automated collection. Paste
  the job text instead. World Bank and Bain have no listing search.
- Pasted text never proves a job is still open.
- `caddie verify` catches untraceable names, numbers, dates and skills, not
  every inflated phrase. Read your own documents.
- English only. No legal, tax or immigration advice.

## Where things go

`postings/`, `briefings/`, `findings/`, `resumes/`, `cover-letters/`,
`emails/` and `applied/`. All are private and ignored by git; `history/` is
tracked and public, except `about.md`. Every command also works by hand:

```bash
caddie validate
caddie similar <slug> --limit 10
caddie follow-ups
caddie help
```

Commands and exit codes: [`cmd/README.md`](cmd/README.md). Developing Caddie:
[`AGENTS.md`](AGENTS.md).

## Licence

The [MIT licence](LICENSE) covers Caddie, not data fetched from others: pay
scales are for your own use; never commit them
([ADR 0043](docs/adr/0043-pay-scales-not-tracked.md)).
