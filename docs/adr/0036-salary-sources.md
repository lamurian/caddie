# 0036. Salary figures name their source, in a fixed order

- **Status:** Accepted; scales are no longer tracked data:
  amended by [0043](0043-pay-scales-not-tracked.md)
- **Date:** 2026-12-25
- **PRD refs:** §6.2, §12.11, D25

## Context

The user wants a salary range with mean and median, by role and location.
International organisations matter most to them. Many publish pay scales, so
a posting's grade gives its pay almost exactly. Elsewhere the data is
adverts, partly estimated, or broad surveys that lag by years.

## Decision

- `caddie salary <slug>` uses the first source that answers, and lists the
  others for comparison:
  1. the posting or a page it links to;
  2. the employer's official pay scale;
  3. current adverts (Adzuna, when the user has set its free key);
  4. Eurostat's Structure of Earnings Survey, by occupation and country.
- Official scales are tracked data in `pay-scales/<scale>.yml`, each with
  source URL and effective date. `portals/<org>.yml` names its scale. The
  first is the UN common system, including post adjustment by duty station.
- Every figure carries source, date, currency, period, gross or net, and
  sample size when known. Gross and net are never mixed in one range.
- **Mean and median come only from data that has them.** On a pay scale
  Caddie shows the first step, last step and usual entry step, and says
  that mean and median do not apply. A midpoint is never called a median.
- Fewer than 10 salaries in a sample: show the values, no statistics.
- Estimated adverts are labelled as estimates.
- No source answers: say "no reliable figure" and suggest asking.

## Consequences

- Figures are the same in every harness, because the binary fetches them.
- Scales need updating by hand when an organisation publishes a new one;
  `salary` warns when a scale is more than 15 months old.
- Consultancies, internships and locally recruited posts are often off the
  professional scale; `salary` must not apply it to them.
- Survey figures are broad. They are context, not a negotiation target.
