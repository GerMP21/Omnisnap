# Design

## Context

`tierOf` (`internal/triage/tier.go`) puts every unexplained consequence in Report. Visible overflow is a soft consequence, and two exceptions already move causes nobody can see to Info: deliberate hiding, and a media box drawn differently.

`extract.js` records the overflow as `scrollHeight - clientHeight`. With a tight line height the glyphs reach past the line box. Chrome, and usually Firefox, count that in `scrollHeight`; WebKitGTK does not.

Measured on the two kept mutation runs, development half only (4,878 mutants, captured before the B49 fixes, applying the rule to the stored `findings.json`):

| Engine | Natural Report causes per page | Effective mutants found in Report |
|---|---|---|
| WebKitGTK | 13.55 to 12.07 | 66.7% to 66.4% (6 of 1,322 lost, all `nudge`) |
| Firefox | 8.42 to 8.12 | 67.2% to 67.0% (5 of 1,368 lost: 3 `nudge`, 2 `font-up`) |

The answer key here is the one stored with the runs, before `count-container-causes-as-found`.

## Goals / Non-Goals

**Goals:**
- A difference in how engines measure overflow, with nothing to see, is not in Report.

**Non-Goals:**
- Changing the overflow tolerances (`TolOvf`, `TolOvfDelta`) or what the capture records.
- Horizontal overflow, which can widen the page.

## Decisions

### 1. A tier rule, not a tolerance

The rule reads the cause: one kind, one consequence, an unchanged box. The owner approved it on 2026-12-22.

*Alternatives:*
- Raise `TolOvfDelta` above 15 px: it would also hide overflow on boxes that clip or scroll, where a few pixels matter.
- An expected knowledge-base entry: it would need the reason (a tight line height), which the capture does not record, and the causes would be the same ones.
- Limit it to the WebKit family: the same cause appears in Firefox on 22 of 106 sites, and it is as invisible there.

### 2. Do not ask for equal pixels

On pages with a moving or changing background the pixels under a heading differ for another reason, and the overflow is still invisible. That reason has its own cause.

## Risks / Trade-offs

- [Content overflows a fixed-height box and covers what follows, in one engine only] → Its text wraps differently or a child has another size, so the cause has another kind, or the child has its own cause. The eleven mutants lost are the measured price, 0.2 to 0.3 points.
- [Two released versions are compared] → The release notes state the change.
