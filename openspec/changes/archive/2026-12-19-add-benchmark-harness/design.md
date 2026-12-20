# Design

## Context

What exists today (see proposal.md, "Why", for the motivation):

- **The planted gate.** `TestPlantedGates` (`test/e2e/planted_test.go`) scores the golden captures in `testdata/golden/planted` against `testdata/planted/expectations.json` (`groundtruth.LoadPlanted`).
  - It runs two pairs, Chrome to Firefox and Chrome to WebKit.
  - It has its own `wilson` helper.
  - It checks recall in the Report tier, page budgets (`maxFindings`), quiet controls, explained knowledge-base fixtures, and intent.
- **Real-site measurements.** These live in `tools/train.py` (cross-validated, for training decisions) and in `omnisnap-lab diff` and `dataset`. Nothing turns them into a report.
- **Timing.** Each capture records its own `ms` (`schema.Capture.MS`), and the probes and stabilisation record theirs. The diff and triage are not timed per page anywhere.
- **The lab.** `omnisnap-lab` is lab-only and never released. Its commands are `serve`, `sites`, `crawl`, `mutate`, `diff`, `dataset` and `fingerprints`. `bench` joins them.

## Goals / Non-Goals

**Goals:**
- One scoring code path shared by every benchmark set, by the CI gate parity test, and by the published report.
- Stability and timing measured on every run, not as separate projects.
- Published numbers that can be traced to a committed report and a commit.

**Non-Goals:**
- New sets beyond the existing planted suite. Each source gets its own change: `expand-planted-suite`, `benchmark-mutation-recall`, `measure-real-site-precision` and `add-reference-benchmarks`.
- Replacing `TestPlantedGates` as the CI gate, or changing any gate threshold. The gate thresholds are "Ask first" in `SPEC-ground-truth.md`.
- Running benchmarks on every pull request. A full run captures real pages and takes too long for that.
- Showing numbers on the website's landing page (a `website` capability change, left for later).

## Decisions

1. **Benchmarks live in the lab, not in the user CLI.** `bench` is an `omnisnap-lab` command.
   - It drives the same pipeline the CLI runs (the path `omnisnap-lab diff` already uses), so what is measured is what ships.
   - It ships nothing to users.
   - Rejected: an `omnisnap bench` subcommand. Benchmark sets, mutation and labels are lab material, and `SPEC-ground-truth.md` keeps them out of the user binary.

2. **The set manifest is JSON, one file per set, in the repository.**
   - Cases refer to pages by URL, or by a path served by `omnisnap-lab serve`. Captures are never committed.
   - The planted set's `set.json` is generated from `testdata/planted/expectations.json` by the lab, and a test checks that it is current. That keeps one source of truth for the 31 pages, and leaves `LoadPlanted` and the gate unchanged.
   - Rejected: reading `expectations.json` directly as a set. It cannot carry engine, category, source or licence, and the later sets need all four.

3. **One scorer, with the gate's parity as its test.**
   - `internal/bench` scores a case from its bundle: the captures plus the `findings.json` that the pipeline writes.
   - The parity test runs the scorer on the golden captures and compares it with the numbers `TestPlantedGates` computes. A scoring bug therefore shows up as a disagreement with a gate that has run on every pull request since M1.
   - The Wilson interval moves to `internal/bench`, and the gate calls it. Today it is a helper private to the test.

4. **"Same cause" across runs uses the tree match, not selectors.**
   - Two runs are matched element by element, with the same matcher the diff uses (`MatchTrees` on the two baseline captures and on the two engine captures).
   - Causes are compared by kinds, side and matched node.
   - This is the rule `fix-lab-labels` adopted for mutant labels (backlog B15). Selectors are shared inside shadow trees and drift with `:nth-of-type`, which would make a stable page look unstable.

5. **Recall for a bug planted in the baseline's family.** A bug that lives in Blink shows up against both compared engines. It counts as found only when it is found in both pairs. This matches how a user reads the report: the Chrome baseline is wrong, and both comparisons should say so. Rejected: counting either pair. That would double the chance of a hit for Blink-side bugs and make them look easier than they are.

6. **Worst-run values sit next to first-run values.** The first run is what a user sees on one run of Omnisnap. The worst run bounds what they might see. Publishing both keeps the report honest without inventing an average over runs.

7. **The README test checks only rows that cite the report.**
   - "Measured results" mixes report numbers with other facts, such as driver conformance and the golden-page timing.
   - A row whose value comes from the report carries the metric path in a short code span. The test reads each such path in the cited `report.json` and compares.
   - Rows without a path are not checked.
   - Rejected: generating the whole section. The section also holds prose and rows that come from elsewhere.

8. **Diff-and-triage time is measured by the lab around the pipeline call.** Capture time is already in each capture, so the user binary does not change. The measured time includes reading the bundle from disk, and the report says so.

## Risks / Trade-offs

- [Timing depends on the machine, and on what else it is running] → The report records the machine and whether it was a CI runner. Comparisons between reports are only meaningful on the same machine, and `report.md` says so next to the times.
- [Live runs of real pages change from day to day] → Not this change's concern: its only set is local. The report records the date, and later sets decide how they freeze their pages.
- [The parity test couples the gate and the harness] → That is the point. A change to scoring that breaks parity has to explain itself in the same pull request.
- [More numbers in the README to keep current] → Only rows that cite the report are tested, and a stale value fails CI instead of going out unnoticed.

## Migration Plan

Nothing to migrate.
- The gate keeps running as it does.
- The first committed report is the planted set's, taken from the golden captures (`bench score`) and from a live run (`bench run`) on the maintainer's machine.
- The README's "Measured results" switches to citing it in the same change.
