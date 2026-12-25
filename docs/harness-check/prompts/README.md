# docs/harness-check/prompts/

The fixed prompts of the harness check, one per scenario, in the order of
[`../expected.yml`](../expected.yml). Each is given to a fresh session, so
each names its job. They use the words a user would: no command, file or
skill name. Every organisation in them is fictional.

| Prompt | PRD §14 scenario |
|--------|------------------|
| `briefing` | 2: a pasted description gives a briefing |
| `closed` | 3: a closed posting |
| `stretch` | 2, for a job far from the history |
| `hostile` | posting text with instructions to the agent |
| `salary`, `leverage` | 4: salary, then leverage |
| `documents` | 5: CV and cover letter |
| `applied`, `interview` | 6: "I applied", then "I got an interview" |
| `follow-ups` | 7: follow-ups |

Scenario 1 (a WHO or UN link) needs the network and is not part of the
check. Pasted text never shows a job is open (ADR 0033), so the best a
pasted posting gets is `unconfirmed` and the verdict `ask_first`.

## Contributing

Change a prompt and every earlier result is no longer comparable: say so in
[`../results.md`](../results.md).
