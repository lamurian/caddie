// Package fit checks a requirement table the agent wrote against history/
// and computes the next-round and acceptance bands (ADR 0035, PRD §12.10).
// The agent judges each requirement; this package refuses evidence that
// history does not hold and does the arithmetic.
package fit
