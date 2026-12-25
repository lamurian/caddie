# Documents: CV, cover letter, emails, form answers

Do the steps of the one the user asked for.

## Rules for every draft

- Facts come only from `caddie profile` and stored answers. Add nothing.
- After every change run `caddie verify <file>`. An edit after a pass, even
  one character, needs a new pass.
- Exit 1 lists `<path>:<line>: <kind>: <text>`. Use the history's words or
  delete the claim. Never reword to slip past the check.
- `reworded (not a failure)` blocks: show each one to the user, word for word.
- Caddie misses lowercase claims and inflation ("led" for "supported").
- Greet with `Dear Hiring Team,`. A contact's name does not pass `verify`.
- No visa, family or salary-minimum detail unless the user asks for it.

## CV

1. Read `postings/<slug>.md` and `caddie profile`.
2. Write `resumes/<slug>.md`. No frontmatter, `#` title, name, contact, link
   or date. Copy entry lines exactly; add no month to a year:
```markdown
## About

One paragraph: the role you aim at, then why you fit.

## Employment

### <Entry title from history>
<Organisation>
<Location, only if history has one>
<Date range as written>
- <A history bullet, shortened at most>

## Skills

- <Label>: <item>, <item>
```
3. `caddie verify resumes/<slug>.md` until it exits 0.
4. `caddie keywords postings/<slug>.md resumes/<slug>.md`. `missing`: add only
   if a history entry shows it, then verify. `unsupported`: never add; report
   it as a gap, unless it is not a skill (a name, a team). `unbacked`:
   remove it, then verify.
5. Show the draft, the `reworded` blocks and the gaps. Ask "Approve or
   change?" and stop.
6. After approval: `caddie render resume <slug>`. Give the PDF path.

## Cover letter

1. `caddie answers show --for <slug>`.
2. Ask only for keys it does not list, at most five in one message, then
   stop: `why_org`, `why_role`, `lead_story`, `start_date`, `constraints`.
3. Store each reply in the user's words. For `why_org` use the `company`
   value from step 1:
```sh
caddie answers add --key why_org --scope company:<company> "<reply>"
caddie answers add --key why_role --scope posting:<slug> "<reply>"
```
4. Write `cover-letters/<slug>.md`, from salutation to closing, no heading,
   name, contact or date: `Dear Hiring Team,`, three to five short
   paragraphs, `Kind regards,`.
5. `caddie verify cover-letters/<slug>.md` until it exits 0.
6. Show it, ask "Approve or change?" and stop.
7. After approval: `caddie render cover-letter <slug>`. Give the PDF path.

## Emails

1. Write `emails/<slug>-<kind>.md`; kind is `enquiry`, `application`,
   `follow-up`, `thank-you` or `negotiation`. First line `Subject: …`, then
   the same shape as a letter.
2. `caddie verify emails/<slug>-<kind>.md` until it exits 0. Only a
   `negotiation` email may quote the posting's pay figures.
3. Show the text. The user sends it; you never do. Emails are not rendered.

## Form answers

`caddie answers show --for <slug> --form` prints stored answers to copy. The
user types them. `caddie answers list` shows everything stored.

`render` exit 7: verify again. Exit 8: run `caddie doctor`; Quarto missing:
the user runs `mise install`.
