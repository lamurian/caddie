package main

import (
	"errors"
	"fmt"

	"github.com/lamurian/caddie/internal/briefing"
	"github.com/lamurian/caddie/internal/config"
	"github.com/lamurian/caddie/internal/document"
	"github.com/lamurian/caddie/internal/finding"
	"github.com/lamurian/caddie/internal/fit"
	"github.com/lamurian/caddie/internal/memory"
	"github.com/lamurian/caddie/internal/outcome"
	"github.com/lamurian/caddie/internal/paydata"
	"github.com/lamurian/caddie/internal/posting"
	"github.com/lamurian/caddie/internal/profile"
	"github.com/lamurian/caddie/internal/salary"
	"github.com/lamurian/caddie/internal/scales"
	"github.com/lamurian/caddie/internal/setup"
	"github.com/lamurian/caddie/internal/similar"
	"github.com/lamurian/caddie/internal/source"
	"github.com/lamurian/caddie/internal/workspace"
)

// Exit codes: the contract documented in cmd/README.md and mirrored in
// .agents/skills/caddie/SKILL.md and
// .agents/skills/caddie/references/exit-codes.md. Change all four together.
const (
	exitOK           = 0
	exitCheckFailed  = 1
	exitUsage        = 2
	exitConfig       = 3
	exitMalformed    = 4
	exitNotFound     = 5
	exitIllegalState = 6
	exitRefused      = 7
	exitExternal     = 8
	exitInternal     = 9
)

var (
	errUsage       = errors.New("usage error")
	errCheckFailed = errors.New("check failed")
)

func usageErr(format string, args ...any) error {
	return fmt.Errorf("%w: %s", errUsage, fmt.Sprintf(format, args...))
}

// exitCodes maps sentinel errors to exit codes; the first match wins.
var exitCodes = []struct {
	err  error
	code int
}{
	{errCheckFailed, exitCheckFailed},
	{errUsage, exitUsage},
	{document.ErrKind, exitUsage},
	{finding.ErrInput, exitUsage},
	{setup.ErrAnswer, exitUsage},
	{config.ErrConfig, exitConfig},
	{profile.ErrMalformed, exitMalformed},
	{workspace.ErrBadPosting, exitMalformed},
	{workspace.ErrUnknownStatus, exitMalformed},
	{finding.ErrMalformed, exitMalformed},
	{memory.ErrMalformedAnswers, exitMalformed},
	{fit.ErrMalformed, exitMalformed},
	{workspace.ErrBadArchive, exitUsage},
	{outcome.ErrInvalid, exitUsage},
	{posting.ErrInput, exitUsage},
	{workspace.ErrIllegalTransition, exitIllegalState},
	{workspace.ErrDestExists, exitIllegalState},
	{outcome.ErrState, exitIllegalState},
	{posting.ErrNoPosting, exitNotFound},
	{errNotFound, exitNotFound},
	{fit.ErrNotFound, exitNotFound},
	{outcome.ErrNotFound, exitNotFound},
	{similar.ErrNoSeed, exitNotFound},
	{document.ErrNotVerified, exitRefused},
	{posting.ErrClosed, exitRefused},
	{finding.ErrQuoteAbsent, exitRefused},
	{finding.ErrRefused, exitRefused},
	{finding.ErrNoFetch, exitRefused},
	{briefing.ErrSlot, exitRefused},
	{source.ErrFetch, exitExternal},
	// `salary` reports most of these as gaps; the codes are for other callers.
	{salary.ErrInput, exitUsage},
	{paydata.ErrInput, exitUsage},
	{salary.ErrBadScale, exitConfig},
	{paydata.ErrNotConfigured, exitConfig},
	{salary.ErrNoScale, exitNotFound},
	{scales.ErrNoRecipe, exitNotFound},
	{scales.ErrNoneFetched, exitExternal},
	{salary.ErrUnknownGrade, exitNotFound},
	{salary.ErrNotCovered, exitNotFound},
	{salary.ErrNotFound, exitNotFound},
	{paydata.ErrNoData, exitNotFound},
	{salary.ErrExcluded, exitRefused},
	{document.ErrQuarto, exitExternal},
}

func exitCode(err error) int {
	if err == nil {
		return exitOK
	}
	for _, m := range exitCodes {
		if errors.Is(err, m.err) {
			return m.code
		}
	}
	return exitInternal
}
