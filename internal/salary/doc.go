// Package salary looks up what a post pays: the posting, the downloaded
// official pay scales, current adverts and a survey, in that order (PRD
// §12.11, ADR 0036, 0043). It makes no LLM calls and never merges or converts
// figures.
package salary
