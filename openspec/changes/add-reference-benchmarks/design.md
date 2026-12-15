# Design

## Context

- **WPT reftests.** A reftest is a test page paired with one or more reference pages, each marked `match` or `mismatch`, and sometimes a `<meta name="fuzzy">` tolerance. wpt.fyi publishes results per run, and its API lists runs by product and channel. "Aligned" runs are runs of the same WPT revision across browsers.
- **What wpt.fyi runs on.** Its stable runs use Chrome, Firefox and Safari. Omnisnap on Linux uses WebKitGTK or WPE for WebKit. A search on 2026-12-15 found no WebKitGTK runs listed on wpt.fyi, so the local confirmation, not wpt.fyi, decides what holds for the engines measured.
- **Omnisnap compares engines against each other,** with Chrome as the baseline. It never compares a page against a reference. A failing reftest therefore matters to Omnisnap only because the failing engine renders the test page differently from the engines that pass it.
- **The published datasets** (as found on 2026-12-15):
  - XFix: tool code on GitHub;
  - X-PERT: an artefacts page at Georgia Tech;
  - XBIDetective: evaluated on bug reports from Bugzilla and WebCompat, with a tool artefact and no dataset release found;
  - X-Diag: not found yet.

## Goals / Non-Goals

**Goals:**
- Known answers that neither the project nor its owner produced.
- Answers that hold for the engine versions actually measured.
- A public record of every source checked, used or not.

**Non-Goals:**
- Running WPT itself, or its harness, in Omnisnap. The lab needs only the reftest's oracle, rendered in the engines Omnisnap already drives.
- Testharness (JavaScript) tests and crash tests. Omnisnap measures rendering.
- Importing any dataset whose licence is unknown.

## Decisions

1. **wpt.fyi selects, and the local render confirms.**
   - Selecting from wpt.fyi keeps the candidate list small and grounded in the vendors' own results.
   - Confirming locally makes the answer true for the measured versions, including WebKitGTK, which wpt.fyi does not appear to run.
   - Confirmation renders the test and its references in each engine with the same capture path as the benchmark, at a fixed 800×600 viewport (the WPT reftest size). It compares the screenshots pixel by pixel within the declared fuzzy range (maximum difference per channel, and number of pixels).
   - `mismatch` references are honoured.
   - Rejected: trusting wpt.fyi alone. Engine versions differ, and Safari is not WebKitGTK.

2. **Only the areas Omnisnap targets.** The candidates are restricted to these directories:
   - `css/css-flexbox`, `css/css-grid`, `css/css-tables`, `css/css-sizing`, `css/css-overflow`, `css/css-position`;
   - `css/css-multicol`, `css/css-writing-modes`, `css/css-inline`, `css/CSS2`;
   - the Interop focus-area labels of the pinned year.

   Per area, the set takes at most 60 `bug` cases per engine and 60 controls, chosen by a seeded hash of the test path, so no area dominates and the set stays capturable in a few hours.

3. **Scoring is page-level.**
   - WPT tests do not name the element that differs, and their pages are small.
   - The manifest therefore lists the body's descendant elements as the case's expected elements (any one is a hit), which fits the `benchmark-harness` rule unchanged.
   - Rejected: localising the difference from the reference screenshot. That is a different oracle, and pixel diffs locate effects, not causes.

4. **Fetch, cache and pin.**
   - `bench wpt fetch` downloads, at the pinned commit, each test, its references and the resources they link (fonts such as Ahem, images, `support/` files) from the WPT repository's raw files.
   - It writes them to `~/.cache/omnisnap/wpt/<commit>/`, and `omnisnap-lab serve` serves them from there.
   - Rejected: vendoring the tests (licence notices and repository size) and a full WPT checkout (several GB).

5. **The spike decides each dataset, and records it either way.** Each source gets a short entry in `Benchmarks.md`: where it is, what it contains, its licence, whether the pages run today, whether answers name an engine and an element, and the verdict.
   - WebCompat reports are the most likely to pass. They are public, they name a site and a browser, and many are confirmed by triagers.
   - A WebCompat-derived set would hold only the report URL and the triage outcome, with the site captured live, never the report text or screenshots.
   - If it passes, it becomes a later set built on this design, in its own tasks.

## Risks / Trade-offs

- [WPT pages are tiny, and unlike real sites] → They test exactly the engine differences Omnisnap claims to find. The report keeps them apart from the real-site sets and never blends their numbers.
- [Ahem and test fonts make every glyph a box, so typography-driven causes look different from real pages] → Per-area results show where that matters. The planted and real-site sets cover typography on real fonts.
- [wpt.fyi's API or URLs change] → The selection is run once per refresh, and its output (paths, run ids, outcomes) is committed. A benchmark run never calls wpt.fyi.
- [The spike may find that no paper dataset is usable] → That is an outcome, and it is recorded. The WPT set stands on its own.

## Open Questions

- How often should the WPT set be refreshed? A new pin changes the cases. Proposed: once a year with the new Interop focus areas, or when engines have moved enough that confirmation drops more than a quarter of the candidates.
