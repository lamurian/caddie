// Package finding keeps the sourced facts about employers in
// findings/<company-slug>.md (PRD §12.9, ADR 0034). A fact is stored only
// when its quote is on the source page, or marked unchecked when the page
// cannot be read. Only this package writes the files.
package finding
