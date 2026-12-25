// Package outcome records what happened to each application in
// .caddie/outcomes.jsonl (PRD §12.10, ADR 0035): one JSON object per line,
// appended and never rewritten. It holds the rules of `caddie outcome add`,
// which also archives the posting on `applied`, and the counts of
// `caddie outcome stats`.
package outcome
