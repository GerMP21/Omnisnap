# Tasks

## 1. Before starting

- [x] 1.1 Archive `add-benchmark-harness` (14/14 tasks done) with its specs synced, so this change's `benchmark-harness` delta lands on that capability's main spec. Verify: `openspec/specs/benchmark-harness/spec.md` exists and `openspec validate reuse-benchmark-captures` passes.

## 2. Recording the capture build (design decisions 1 and 2)

- [x] 2.1 Add `capture` (version, commit, dirty, stamped) to `internal/groundtruth.SessionRecord`, filled from `bench.BuildInfo` when a mutation session finishes a site, and write `capture.json` inside `bench run`'s `<out>/bundles/`. Verify: unit tests on a fixture session and a fixture `bench run` output find the build; a `session.json` written before this change still reads, with no build.
- [x] 2.2 Add the optional `capture` array to `bench.Report` and `bench/report.schema.json`, filled by `bench score` from the bundles' records (one entry per distinct build, cases counted, an empty-commit entry for cases with no record) and omitted when the scoring build captured every case; add the "Captured with" line to `report.md`. Verify:
  - unit tests score fixture bundles captured by another build, by the scoring build, and with no record, and check the field and the Markdown line;
  - every committed `bench/results/*/report.json` still validates against the schema, and `bench score` twice on the same bundles still gives reports that differ only in date and timing.

## 3. Scoring mutants from their captures (design decision 5)

- [x] 3.1 In `internal/bench`, add one function that scores a mutant from its captures: the answer key from `labels.json` (`positives`, `positiveUids`, `effective`), the cross-engine diff against the baseline engine's clean run, the clean diff once per page and engine, and the positive causes by `groundtruth.PositiveCauses`. `scoreMutant` uses it instead of `findings.json` and `labels.json` `causes`; the lab's `mutantFindings` calls it too and keeps writing both files. Verify: unit tests on a fixture mutant: the scored positives equal its stored `causes`, and a fixture whose stored `causes` were edited still scores the recomputed ones.
- [x] 3.2 Update `benchmark-mutation-recall`'s requirement "A mutant counts as found by its label" and its design decision 5 to say the positive causes are the scoring build's causes on the label's elements. Verify: `openspec validate benchmark-mutation-recall` passes.
- [x] 3.3 Check the recomputation on real bundles: an opt-in test (skipped unless an environment variable names a mutation run) scores every mutant of `~/omnisnap-data/mutation/run-2` with the current code, which has the capture build's triage, and compares with the stored `causes`. Verify: no mutant differs, or every difference is explained and fixed; record the counts and the time it took in this task's line. The first partial run found differences from a pre-existing bug, map order in the findings code (backlog B47, change `make-findings-deterministic`); this task is closed after that change, with two recomputations of run 2 agreeing.
  - Done 2026-12-20, after `make-findings-deterministic`, with 4 workers on the maintainer's machine (8 logical CPUs, 15 GB): two recomputations of run 2's 5,114 mutants, 4 h 05 min and 5 h 31 min (the second shared the machine with other checks). Their outputs are byte-identical.
  - 49 mutants differ from the causes their session stored, the same 49 in both passes. In 40 the number of positive causes is the same and one cause's id names another instance of the same group (36 `only-in-chrome`, the rest `children-differ`, `width`, `children-moved+overflow-y`); in 8 the count differs by one or two, and in 1 the session stored none.
  - Both kinds are the map-order bug (backlog B47): scoring the 9 sites of the count differences 5 times with the old code gave 5 different outputs, and the positive count of 7 of those 9 mutants changed between runs (liteapks.com 1, 2, 2, 1, 1; canonical.com 1, 0, 0, 1, 0). For sharethis.com and meteored.com.ar the fixed code's value did not appear in the 5 old runs, which order dependence with many ties allows but these runs do not show directly.
  - So what a session stored was one random draw of that order; reports scored after the fix differ from it on about 1% of mutants and are reproducible.

- [x] 3.4 Add `--workers <n>` (default 1) to `bench score` and `bench run`: cases grouped by site, a pool of `n` workers, outcomes in manifest order, engine maps merged in group order, the first error in group order; `workers` in `report.json` (schema) and a note in `report.md`'s timing section when `n` > 1 (design decision 6). Verify: a unit test scores the same fixture bundles with 1 and 4 workers and gets the same report apart from date, times and `workers`; the parity test still passes.

## 4. The reuse check (design decision 3)

- [x] 4.1 Write `bench/capture-paths.txt` (one glob per line, comments allowed, an exclusion only with its reason) and a coverage test: the module packages the lab's capture entry points import (`go list -deps`) must each be matched by a glob. Verify: the test passes on today's tree, and fails naming the package when a temporary change removes a needed glob.
- [x] 4.2 Add `omnisnap-lab bench reuse-check --bundles <dir>`: per capture build, fail on a missing build, a dirty build, a commit that is not an ancestor of `HEAD`, a diff touching a listed path, or an engine whose version on this machine differs from the captures'; one line per build; exit 0 only when all pass. Verify: unit tests on a temporary git repository and fixture bundles cover a triage-only diff (passes), a diff under `internal/capture/` (fails naming the path), a changed engine version (fails naming both versions), bundles with no build (fail and point at `bench stamp`), and a dirty build.

## 5. Stamping older bundles (design decisions 4 and 7)

- [x] 5.1 Add `omnisnap-lab bench stamp --bundles <dir> --binary <path> [--sites <file>]`: the build from the binary's `debug/buildinfo`, the version from `git describe --tags` of its revision, `stamped: true`; refuse a modified tree, a binary with no VCS information, and a site that started before the binary's modification time; never overwrite a recorded build. Verify: unit tests with clean, modified and missing build information, a site older than the binary, and a site that already has a build.
- [x] 5.2 Stamp the first mutation measurement: run 2 whole, and run 1's 55 redone sites (`lost.txt`), from `~/omnisnap-data/mutation/bin/omnisnap-lab-e202b5f`; then run `bench reuse-check` on both at `HEAD`. Verify: run 2 passes or names what blocks it; run 1 fails naming 245 sites with no build. Record both outputs in this task's line.
  - Done 2026-12-19/20 with `omnisnap-lab-e202b5f` (`vcs.revision` e202b5f, clean), after copying every `session.json` it rewrote to `~/omnisnap-data/mutation/session-backup/`: run 2 whole (300 sites, 2026-12-19), run 1's 55 redone sites (`lost.txt`, 2026-12-20).
  - `bench reuse-check` on run 2 passed on 2026-12-19 ("can be scored again (300 sites)"). On 2026-12-20 it fails on run 1 and run 2 alike: Firefox 161.0.1 → 162.0.1 and WebKitGTK 2.54.4 → 2.54.5 on this machine (pacman, 2026-12-19 08:45–08:52), and run 1's other 245 sites name no build. So no part of the first measurement can be reused now; it can still be scored as it was captured.
  - The upgrade came during run 1's redo (06:10–15:57). No browser was relaunched afterwards, and all 46 Firefox captures taken after it report `Firefox/161.0` in their user agent. WebKitGTK starts a web process per session from disk, so the redo's WebKitGTK captures after 08:52 may have used 2.54.5's web process; their user agent does not carry the version, so this cannot be checked from the captures. A capture's recorded version comes from discovery at lab start, not from the running browser.

## 6. Docs

- [x] 6.1 Document the capture build, the report's `capture` field, `bench reuse-check`, `bench/capture-paths.txt` and `bench stamp` in `docs/internals/Benchmarks.md`, `bench/capture-paths.txt` in `docs/internals/Repository-Layout.md`, and the rule in `specs/SPEC-ground-truth.md`; name every new file in `## Source files`. Verify: `go test ./test/internals/` passes.
- [x] 6.2 Run the checks: `go vet ./...`, `go test ./cmd/... ./internal/bench/... ./internal/groundtruth/ ./test/internals/`, and `openspec validate reuse-benchmark-captures`. Verify: all pass.

## Workflow follow-up

- `publish-benchmarks-on-website` uses `bench reuse-check` in its publishing process, and its page names the capture builds from the report's `capture` field.
- `measure-real-site-precision` carries labels over when the reuse check passes (its design decision 8).
- Archive this change once its tasks are done, before `publish-benchmarks-on-website` is applied.
