# Tasks

On hold since 2026-12-27: the owner left this change out of the next release. Groups 2 to 5 have not been started, and `publish-benchmarks-on-website` does not wait for them.

## 1. Spike: published datasets

- [x] 1.1 Check each source and record what it contains, where it is, its licence, whether its pages render today, whether its answers name an engine and an element, and a verdict (design decision 5):
  - X-PERT: the Georgia Tech artefacts page;
  - XFix: the authors' GitHub repository;
  - X-Diag: find the paper first;
  - XBIDetective: arXiv 2512.15804 and its artefact;
  - the public WebCompat reports.

  Verify: each source has an entry in `docs/internals/Benchmarks.md` with a verdict, and this task's line names the sources that passed.
  Done 2026-12-24: none of the five as listed. A sixth source passed, by reference and at page level: Mozilla Bugzilla's "Web Compatibility: Site Reports", where WebCompat's reports are tracked now (52 usable reports, Firefox only). The entries are in `docs/internals/Benchmarks.md`, "Outside sources checked". Rendering was judged from what could be obtained and from plain requests, not in a browser, because the recapture was running.
- [x] 1.2 For each source that passed, ask the owner whether to build its set in this change or in a follow-up, and record the answer in this task's line. Verify: the answer is recorded. If it is "in this change", add a numbered group for that set before group 5, with its own tests.
  Done 2026-12-24: the owner decided not to build the Bugzilla set, neither here nor in a follow-up. No group is added.

## 2. Choosing WPT candidates

- [ ] 2.1 Add `omnisnap-lab bench wpt select --year <interop year>`. It finds one set of aligned stable runs for Chrome, Firefox and Safari on wpt.fyi, and keeps reftests in the areas of design decision 2. It classifies them as one-engine failures or all-pass, caps each area with a seeded hash, and writes the candidates with the run ids and the WPT commit. Verify:
  - a unit test on a recorded wpt.fyi response (a fixture, no network) classifies a one-engine failure, an all-pass and a two-engine failure correctly;
  - a live run writes a candidates file and records its counts in this task's line.
- [ ] 2.2 Add `omnisnap-lab bench wpt fetch`, which downloads the candidates, their references and their linked resources at the pinned commit into the cache (design decision 4). Verify: after a fetch, the planted server serves a candidate and its reference with their fonts and images, with the network turned off.

## 3. Confirming and scoring

- [ ] 3.1 Add `omnisnap-lab bench wpt confirm --engines <list>`. It renders each test and its references at 800×600 in each engine, compares the screenshots within the fuzzy tolerance (honouring `mismatch`), keeps the candidates whose local outcome matches wpt.fyi, and writes `bench/sets/wpt/set.json` with the engine versions. Its expected elements are the body's descendants (design decision 3). Verify:
  - unit tests of the comparison cover a match within tolerance, one outside it, and a `mismatch` reference;
  - a live run with Chrome, Firefox and WebKitGTK records candidates, confirmed and dropped per engine in this task's line.
- [ ] 3.2 Check page-level scoring against the harness. Verify: a unit test on a fixture WPT case with a Report cause on a nested element counts it as found, and a control with one Report cause counts one false alarm.

## 4. Running and publishing

- [ ] 4.1 Run `omnisnap-lab bench run --set bench/sets/wpt --runs 2` on the maintainer's machine (Chrome, Firefox and WebKitGTK), and on macOS with Safari when available. Commit the report: recall per pair and area with Wilson intervals, false alarms on controls, the confirmation counts, stability and times. Verify: the report lists the WPT commit and the run ids, and `git status` shows no WPT file outside the cache.
- [ ] 4.2 Add README rows that cite the report: WPT recall per engine pair, and false alarms on WPT controls. Verify: the README test from `add-benchmark-harness` passes.
- [ ] 4.3 Document the WPT set in `docs/internals/Benchmarks.md` (selection, confirmation, cache, refresh) and `Ground-Truth-and-the-Model.md`, add a "Reference sets" section to `specs/SPEC-ground-truth.md`, and name every new file in a page's `## Source files`. Verify: `go test ./test/internals/` passes.

## 5. Integration

- [ ] 5.1 Check that a benchmark run makes no network call to wpt.fyi or GitHub. Verify: a run of the WPT set with the network blocked, apart from loopback, scores every case. Record that in this task's line.
