# Proposal

## Why

Every known answer Omnisnap measures against is one the project wrote itself:
- the planted pages, the planted rules and the mutation operators were all designed here;
- even the labelled real-site corpus (`measure-real-site-precision`) is judged by the owner.

A benchmark that only uses the project's own answers can be fitted to them, and people reading the results cannot check them against anything they already trust.

Two kinds of outside answer exist:
- **Web Platform Tests (WPT).** These are the browser vendors' shared conformance suite. Its reftests come with their own oracle: a test page must render like its reference page. When a reftest passes in two engines and fails in the third, that test page has a real cross-engine rendering difference in that engine. When it passes in all three, the page should look the same everywhere. wpt.fyi publishes results per browser, and the yearly Interop focus areas mark the tests the vendors consider most important.
- **Published cross-browser datasets.**
  - The detection literature used real subject pages: X-PERT (ICSE 2013), XFix (ISSTA 2017), and the X-Diag work the owner named.
  - XBIDetective (ICSE 2026 SEIP, arXiv 2512.15804) evaluated on 1,052 cross-browser bug reports from Bugzilla and WebCompat.
  - A search on 2026-12-15 found no downloadable subject set for any of them: only tool code (XFix), an artefacts page (X-PERT) and bug-report sources (XBIDetective).

  Whether each can be used has to be checked, not assumed.

## What Changes

- **A WPT reference set** (`bench/sets/wpt`). It covers CSS reftests from the layout areas Omnisnap targets: flexbox, grid, tables, sizing, overflow, position, multi-column, writing modes, inline layout, and the Interop focus areas.
  - **Choosing cases.** Candidates come from one pinned set of aligned wpt.fyi stable runs (Chrome, Firefox, Safari). A test failing in exactly one engine is a `bug` candidate for that engine. A test passing in all three is a `control` candidate.
  - **Confirming them locally.** Every candidate is confirmed on the benchmark machine's own engines. The lab renders the test and its reference in each engine and compares their screenshots, using the test's declared fuzzy tolerance. A candidate whose local result disagrees with its wpt.fyi result is dropped and counted. The answer is then true for the engine versions measured, not for wpt.fyi's.
  - **Scoring.** A bug case counts as found when Omnisnap raises a Report cause on the test page in the failing engine's pair. A control counts a false alarm for every Report cause.
- **WPT is fetched, not vendored.** The set pins one WPT commit, and `omnisnap-lab bench wpt fetch` downloads only the listed tests and their resources into a cache. The manifest records the commit, the wpt.fyi run ids and the licence (BSD 3-Clause).
- **A spike on the published datasets.** X-PERT, XFix, X-Diag, XBIDetective and the public WebCompat reports are each checked for:
  - whether the pages or reports can be obtained;
  - their licence;
  - whether the pages still render, since the 2013 to 2017 subjects were web applications that need their own servers;
  - whether each answer names an engine and an element.

  Each source that passes becomes a set with its provenance and licence. Each that fails is recorded with the reason in the change and in the wiki. Nothing is imported without a licence that allows it.
- **Published results**, in a committed report (format from `add-benchmark-harness`):
  - recall per engine pair and per WPT area, with Wilson intervals;
  - false alarms per page on controls;
  - the confirmation counts (candidates, confirmed, dropped);
  - stability and time per page;
  - the same for each published dataset that passes the spike.

## Capabilities

### New Capabilities

- `reference-benchmarks`: benchmark sets whose answers come from outside the project. This covers how WPT cases are chosen from wpt.fyi and confirmed locally, how they are fetched and pinned, how they are scored, the rule that an outside source is used only with a licence that allows it, and how a rejected source is recorded.

### Modified Capabilities

None. The `benchmark-harness` capability (change `add-benchmark-harness`) is used as it stands: a WPT case's expected elements are the test page's body children, so the existing "Report cause on an expected element" rule applies. The normative spec `specs/SPEC-ground-truth.md` gains a "Reference sets" section.

## Impact

- **Code:**
  - `cmd/omnisnap-lab`: `bench wpt select` (wpt.fyi to candidates), `bench wpt fetch` and `bench wpt confirm`;
  - `internal/bench`: reading wpt.fyi results, and the screenshot comparison with fuzzy tolerance.

  The user binary does not change.
- **Network:** wpt.fyi's public API and a pinned WPT commit, read by the lab only, when building or refreshing the set. A benchmark run reads the local cache.
- **New files:**
  - `bench/sets/wpt/set.json` (test paths, the WPT commit, the wpt.fyi run ids, the confirmation results);
  - the report under `bench/results/`;
  - one set directory per published dataset that passes the spike.

  No WPT files are committed.
- **Docs:**
  - `specs/SPEC-ground-truth.md`;
  - the wiki pages `Benchmarks.md` and `Ground-Truth-and-the-Model.md`, which also record the spike's findings for each source;
  - the README's "Measured results", which gains rows that cite the report.
- **Depends on:** `add-benchmark-harness`.
