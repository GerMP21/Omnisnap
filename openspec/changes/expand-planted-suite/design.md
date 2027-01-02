# Design

## Context

- **The current suite.** `testdata/planted` holds 31 hand-written pages, ported from the spike's generator (`spikes/layout-diff/planted/pages.mjs`).
  - Each bug page has an inline blocking script: `if (navigator.userAgent.includes("Firefox")) document.documentElement.classList.add("ff");`. One `.ff` rule then plants the bug.
  - Captures do not override the user agent: nothing in `internal/drivers` or `internal/capture` sets one, so the browser's own user agent reaches the page.
  - The answers live in `expectations.json`: `expect` ids (with `anyOf`), `maxFindings` and `kind`.
  - Golden captures for the 31 pages, in Chrome, Firefox and WebKit, are 11 MB in `testdata/golden/planted`.
- **CI's Safari access.** CI already runs Safari on macOS: `ci.yml` runs `sudo safaridriver --enable` for driver conformance. So a macOS job can capture with Safari.
- **The scoring.** Scoring, sets and reports come from `add-benchmark-harness` (capability `benchmark-harness`).

## Goals / Non-Goals

**Goals:**
- Recall measured on all three engine pairs, with enough cases per pair and category that the Wilson interval says something.
- A false-alarm rate on enough controls to mean something.
- A held-out half that keeps the published number from being a fit to the test.

**Non-Goals:**
- Changing triage or the rules to score better on the new pages. That is separate work, and it may look only at the development half.
- Replacing the 31-page gate, or adding golden captures for the new pages.
- Mutations of real sites (`benchmark-mutation-recall`) and labelled real sites (`measure-real-site-precision`).

## Decisions

1. **The engine family is detected from the user agent, as the current pages do.** The generated pages carry one inline blocking script that adds exactly one class:

   | User agent contains | Class |
   |---|---|
   | `Firefox/` | `gk` |
   | `Chrome/` or `Chromium/`, Edge and Brave included | `bl` |
   | `AppleWebKit/` without `Chrome/` (Safari, WebKitGTK, WPE) | `wk` |

   A template's planted rule is written once, against a placeholder class. The generator writes it against the page's engine class.
   - Rejected: CSS feature queries (`@supports`) to tell engines apart. They depend on engine versions and would break silently as engines ship features.
   - Rejected: serving a different page per engine from the lab server. The server cannot tell which engine is asking without the same user-agent check, and the pages would no longer be static files.

2. **Templates are data, and the generator is the lab's.**
   - A template is one HTML file. Its header comment holds the metadata: id, category, the source link, expected ids, budget and intent flag.
   - The page body is realistic markup (header, nav, cards, footer) in the style of the current pages, so element counts and layout context resemble real pages.
   - `omnisnap-lab planted gen` writes `pages/<id>-<engine>.html`, `pages/<id>-control.html` and the set manifest, in a fixed order with no timestamps, so regeneration is byte-identical.
   - Rejected: one page per template with all three rules active. Then every engine would differ from every other, and no case would have one known answer per pair.

3. **The held-out split is a hash of the template id.** The first byte of SHA-256(id) is even for the development half and odd for the held-out half.
   - The split is stable: adding a template never moves an existing one.
   - It needs no list to maintain.
   - The halves come out roughly equal over 40 or more templates. The generator prints the counts, and the proposal's target is checked on the totals.

4. **Expected-difference pages use known acceptable differences.** Examples are native `<select>`, date and range inputs; scrollbar gutters; and system font fallback for an unlisted font.
   - Their answer is "no Report cause". Info causes are allowed.
   - They are scored as `expected-difference`, so a Report cause on one counts as a false alarm (capability `benchmark-harness`).

5. **The new suite runs live, on a schedule, without golden captures.**
   - `.github/workflows/bench.yml` runs weekly and on `workflow_dispatch`.
   - It has two jobs: Linux with Chrome, Firefox and WebKitGTK under a private Weston display, as `ci.yml` sets it up; and macOS with Chrome, Firefox and Safari.
   - Each job serves the pages with `omnisnap-lab serve`, runs `bench run --runs 2`, and uploads `report.json` and `report.md`.
   - Thresholds are inputs that stay empty until the owner sets them. When set, the job fails below them.
   - Rejected: golden captures. That would add about 60 MB to the repository, and it would gate the comparison only, which the 31-page gate already does.

6. **Template ids never collide with the old slugs.** The new pages live in `testdata/planted-engines/`, served from their own directory, and their ids use a `pe-` prefix. The old suite, its server path and every consumer (`check_summary.py`, `e2e-report.yml`, `e2e-action.yml`) are untouched.

## Risks / Trade-offs

- [The templates are still ours: the rules can be fitted to them] → The held-out half is reported on its own, and triage work may look at the development half only. The real-site sets in the other changes are the stronger check.
- [User-agent detection can break when a browser changes its user agent] → The generator's test captures one template in each available engine and asserts that exactly one class is set. The scheduled run fails loudly when the planted class is missing, because every bug case would be missed.
- [Safari on a CI runner is slower and flakier than on a desktop] → The macOS job reports its times apart, and a failed capture is listed as missing (capability `benchmark-harness`), not as missed.
- [Weekly runs cost CI minutes] → About 160 pages × 3 engines × 2 runs per job. The workflow is not required on pull requests, and its schedule can be widened.

## Migration Plan

Nothing to migrate. The old suite and its gate keep working. Once the first two scheduled runs have reported, the owner sets the thresholds (task 4.3), and only then can the workflow fail.

## Open Questions

- Should the new suite also run on Windows (Edge as a Blink engine, and Firefox)? It adds no new engine family. It is left out until a Windows-only difference shows up.
