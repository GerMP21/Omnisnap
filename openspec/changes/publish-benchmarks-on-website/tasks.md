# Tasks

## 1. Before starting

- [ ] 1.1 Check the prerequisites: four benchmark changes (`add-benchmark-harness`, `expand-planted-suite`, `benchmark-mutation-recall`, `measure-real-site-precision`) are done, each with its report committed, and `reuse-benchmark-captures` and `redesign-website` are archived. Verify: each benchmark change is archived under `openspec/changes/archive/` or shown by `openspec list --json` with every task done (`add-benchmark-harness` was archived on 2026-12-19), `reuse-benchmark-captures` is archived, and `openspec/specs/website/spec.md` holds the redesign's requirements (themes, no JavaScript dependency, nothing from third parties).

  Open on 2026-12-24: tasks 2 to 5 were built before the prerequisites, at the owner's request, while the captures were running. The page shows "not measured yet" for every set until a release has reports. It is finished when the remaining sets have theirs.

  2026-12-27: the owner left `add-reference-benchmarks` (Web Platform Tests) out of the next release, so it is no longer a prerequisite. Its section stays on the page and reads "not measured yet" until its set exists.

## 2. Reading the reports

Where the code landed (2026-12-24): reading and rendering the reports is a module of its own, `tools/site/bench.py`, tested by `tools/site/test_bench.py`. `build.py` writes the page. See "Built differently" in `design.md`.

- [x] 2.1 In `tools/site/build.py`, list `bench/results/*/report.json` and choose the report shown for each set, as design decision 2 describes:
  - accept only `bench-report/1`;
  - keep only reports whose version is a release tag (reuse the tag pattern in `versions()`);
  - take the newest by `date`;
  - stop the build, naming the file, on unreadable JSON, an unknown schema, a usable report with `dirty: true` or a `capture` build with `dirty: true`, or a version later than the deployed tag.

  Verify: `tools/site/test_build.py` tests with fixture reports in `tools/site/testdata/bench/`: a development-build report is skipped, the newer of two release reports wins, and each stopping case fails with the file named.
- [x] 2.2 Resolve the placeholders `{{bench:<set>.<path>}}`, `{{bench-set:<set>}}`, `{{bench-summary}}` and `{{bench-results:<set>}}` (design decisions 1, 3 and 4). Rules:
  - a proportion renders as "k/n (rate%, 95% CI low–high%)";
  - not-measured values follow the same rules as `internal/bench/markdown.go`;
  - a report from an earlier release is named as such;
  - a report whose `capture` field names builds other than the scoring release says "captured with" each of them by commit, and "stamped" where it applies;
  - a set with no usable report shows its `data-unmeasured` reason;
  - an unknown path or report field stops the build.

  Verify: tests check that:
  - every figure on a page built from the fixtures equals the fixture's value;
  - a fixture without controls renders "not measured: no control pages", not 0;
  - a fixture with an extra breakdown has every row of it on the page;
  - an unknown path fails.

## 3. Charts

- [x] 3.1 Render each breakdown as a `<figure>` holding an inline SVG (bar for the rate, whisker for the interval, a 0–100% axis) and the `<table>` it is drawn from, with colours from CSS custom properties in `site/site.css` (design decision 5). Verify:
  - a test parses the SVG and checks that each bar and whisker matches its row's rate and interval;
  - a test checks that the page has no `<script>` and no URL outside `omnisnap.org` and `github.com/GerMP21/Omnisnap`;
  - a local preview (`--skip-docs`) shows the charts in both themes and at 375 px wide.

## 4. The pages

- [x] 4.1 Write `site/benchmarks.html`:
  - a table of contents and the summary;
  - one section per set: `planted`, `planted-engines`, `mutation`, WPT, each published dataset that passed its spike, and precision. Each section says how cases are made, how answers are known and what the set does not measure, and carries its `data-headline` and `data-unmeasured`;
  - links to the methodology wiki page, the set manifests, `bench/sets/mutation/sites.json` and `bench/labelling/GUIDE.md` at the tag.

  No business content and no picture of a third-party page. Build it to `/benchmarks/index.html` with the shared `page()` header and footer, and add "Benchmarks" to `NAV`. Verify: a test builds the site and finds `/benchmarks/` with a summary row and a section for each set, each section linking to its `report.md` at the tag, and the nav link on every generated page.
- [x] 4.2 Add the "How Omnisnap is measured" section to `site/index.html`: a few hand-written sentences and a `{{measured}}` placeholder that the build fills with each set's headline figure, set name and release, and a link to `/benchmarks/` (design decision 6). Verify: a test checks that every figure in the landing block appears with the same value on `/benchmarks/`, and that a set without a usable report reads "not measured yet".

## 5. The process and the docs

- [x] 5.1 Write the publishing process (design decisions 7 and 9) into the wiki:
  - `docs/internals/Release-Process.md`, as a step before tagging the release: tag locally on `dev`, never push it; for each set run `bench reuse-check`, then score the kept bundles when it passes or capture again when it fails, while the tag exists; carry labels over and label only new causes; check each report's version, `dirty` and capture builds; commit the reports and README rows; delete the local tag; merge `dev` into `main` with nothing on `main` that `dev` lacks; tag again on `main` and push;
  - `docs/internals/Benchmarks.md` "Publishing numbers": the same steps with the reuse check, and that the site reads the newest release report per set and skips development-build reports.

  Verify: `go test ./test/internals/` passes.
- [x] 5.2 Update `specs/SPEC-website.md` (the pages table gains `/benchmarks/` and its source, and the behaviour gains the report rules and the version exception) and `docs/internals/Website.md` (the page, the placeholders, `site/benchmarks.html` in its `## Source files`). Verify: `go test ./test/internals/` and `python3 -m unittest discover tools/site` pass, and `openspec validate publish-benchmarks-on-website` passes.

## 6. The first release with measured results

- [ ] 6.1 With the owner, after the owner's analysis and fixes, follow the publishing process for the next release:
  1. the owner tags it locally;
  2. each set's reuse check is run; sets that pass are scored from their kept bundles, the others are captured again and scored; labels carry over and new causes are labelled (design decision 9's open question on run 1 is settled with the owner first);
  3. the reports are checked and committed;
  4. the owner deletes the tag, merges into `main`, tags again and pushes.

  Verify: the deployed `https://omnisnap.org/benchmarks/` names that release for every set, shows no development-build figure, and its figures match the committed `report.json` files.

## Workflow follow-up

- Archive this change once 6.1 is done.
