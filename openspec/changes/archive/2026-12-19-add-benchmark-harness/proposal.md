# Proposal

## Why

Omnisnap's published accuracy rests on one small synthetic set: 24 planted bugs, 4 control pages and 2 knowledge-base fixtures (`testdata/planted`, `TestPlantedGates`). Every bug is planted in Firefox only, and each page is built so that exactly one element differs. "24/24" says the comparison finds those 24; it says nothing about precision on real pages, recall on bugs we did not write ourselves, how stable a result is from one run to the next, or how long a page takes. The README says so itself: "Precision on real sites: **not measured yet**".

The lab already measures more than the README shows, for example the rules' recall on real-site mutants (68.0%) and Report causes per clean page (2.02 for the rules, 0.28 for the model ranking). But those numbers are computed ad hoc for training decisions (`tools/train.py`, `SPEC-ground-truth.md` Decisions), on data that is not in the repository, with no fixed method and no versioned report. Nobody can rerun them, and nothing ties a README number to a run.

Better benchmarks need several sources of known answers: a larger planted suite in every engine, mutations on held-out real sites, labelled real-site causes, and external references (Web Platform Tests, published datasets). Each of these is its own change. They all need the same thing first: one harness that runs a set of cases with known answers, scores them the same way every time, measures stability and time, and writes a report that the README and the website can cite. This change builds that harness and moves the existing planted suite onto it.

## What Changes

- **A benchmark set format.** A set is a directory with a manifest (`bench/sets/<name>/set.json`). For each case the manifest gives the page, its kind (`bug`, `control` or `expected-difference`), where the answer comes from (planted, mutation, label or external reference) and, for a bug, the expected elements and the engine it lives in. Sets that carry per-cause labels (the real-site corpus, a later change) list them in the same file.
- **A new lab command, `omnisnap-lab bench`.** `bench run` captures every case with the engines given (default: the baseline Chrome plus Firefox and WebKit) and scores it. `bench score` scores bundles that are already on disk without capturing anything. Each case is captured **twice** by default (`--runs 2`), so stability is measured on every run.
- **Fixed metrics, each with its counts and a 95% Wilson interval where it is a proportion:**
  - recall on bug cases (Report tier, and Report or Info), broken down by set, source, engine pair and bug category;
  - precision of Report causes, on sets with per-cause labels only;
  - false alarms per page, meaning Report causes on control and expected-difference cases, Report causes beyond a bug case's budget, and Report causes in an engine pair a bug does not live in;
  - stability across runs, meaning the share of cases whose Report causes are the same in every run, with the causes that changed listed;
  - time per page and engine (capture, and diff plus triage), as median and p95, with the machine recorded.
- **A versioned report.** `report.json` (schema `bench-report/1`) and `report.md` hold the Omnisnap version and commit, the engines with their versions, the OS and machine, the date, the sets with their manifest hashes, and every metric. Published reports are committed under `bench/results/<date>-<version>-<set>/`. Only the reports are committed, never captures.
- **The planted suite becomes the first set** (`bench/sets/planted`), generated from `testdata/planted/expectations.json`. `TestPlantedGates` stays the CI gate. A new test checks that `bench score` on the golden captures gives the same recall, budgets and control results as the gate.
- **The README and the website cite a report.** "Measured results" names the report it was taken from, and a test fails when a number in that table differs from the cited `report.json`.

## Capabilities

### New Capabilities

- `benchmark-harness`: how Omnisnap's accuracy is measured and published. This covers the set format, the `omnisnap-lab bench` command, the metric definitions, stability across runs, timing, the versioned report, and the README numbers that must match a committed report.

### Modified Capabilities

None. The `website` capability is unchanged: the landing page shows no measured numbers today, and adding them is left to a later change. The normative project spec `specs/SPEC-ground-truth.md` gains a "Benchmarks" section and the `bench` command in this change.

## Impact

- **Code:** `cmd/omnisnap-lab` (the `bench` command), a new package `internal/bench` (manifests, scoring, the report), and reuse of `internal/groundtruth` (`LoadPlanted`, the planted server) and of the pipeline that `omnisnap-lab diff` already runs. Nothing changes in `cmd/omnisnap` or in what the user binary ships. `omnisnap-lab` is not released (`tools/release` builds only `./cmd/omnisnap`).
- **New files:**
  - `bench/sets/planted/set.json`;
  - `bench/results/` (the first report, on the planted set);
  - `bench/report.schema.json`, an internal schema. It is kept out of `schema/` because the site build publishes every `schema/*.schema.json` (`tools/site/build.py`).
- **Tests:**
  - unit tests of scoring and of the Wilson interval on fixtures;
  - the parity test between `bench score` and `TestPlantedGates` on `testdata/golden/planted`;
  - the README-matches-report test.
- **CI:** no new job. The parity test runs in the existing e2e job, and `bench run` is run by hand.
- **Docs:** a new wiki page `docs/internals/Benchmarks.md`, listed in `_Sidebar.md`. `Ground-Truth-and-the-Model.md` and `Testing-and-CI.md` link to it. Updated: `specs/SPEC-ground-truth.md`, and the README's "Measured results", which cites the report.
- **Dependencies:** none new.
- **Follow-up changes built on this harness:** `expand-planted-suite`, `benchmark-mutation-recall`, `measure-real-site-precision` and `add-reference-benchmarks`.
