# Tasks

## 1. Set manifests

- [x] 1.1 Add `internal/bench` with the manifest type and its loader: set name, version and source; for each case its id, page, kind, engine family, expected elements, category, budget, provenance and licence. Rejection errors name the case and the field. Verify: unit tests accept a valid manifest, reject a `bug` case with no expected elements, reject an unknown kind, and reject a duplicate case id, each with the case named in the error.
- [x] 1.2 Generate `bench/sets/planted/set.json` from `testdata/planted/expectations.json` with `omnisnap-lab bench planted-set`.
  - The 24 planted pages become `bug` cases in the Firefox family, with categories taken from the page names.
  - The 4 controls and the native page become `control` cases.
  - The 2 knowledge-base pages become `expected-difference` cases.

  Verify: a test regenerates the manifest and finds it byte-identical to the committed one, and `jq '.cases | length'` gives 31.
  - Note 2026-12-15: `omnisnap-lab bench planted-set` writes `bench/sets/planted/set.json` (31 cases); `TestPlantedSetIsCurrent` regenerates it byte for byte and counts 24 bug, 4 control, 3 expected-difference. One deviation from the plan above: the native page `08-forms` is an `expected-difference` case, not a `control`. The gate ignores it, and its genuine form-control differences are what `expected-difference` means (the same examples `expand-planted-suite` lists for that kind). Expected elements are `#<id>` and match as the gate does (the selector or an instance contains them); `budget` is the page's `maxFindings`.

## 2. Scoring

- [x] 2.1 Move the Wilson interval from `test/e2e/planted_test.go` into `internal/bench`, and have the gate call it. Verify: the unit test reproduces the gate's values for 24/24, 23/24 and 0/0, and `go test -tags e2e ./test/e2e/... -run Planted` still passes.
- [x] 2.2 Implement case scoring as specified in `specs/benchmark-harness/spec.md`, from a case's captures and `findings.json`.
  - Recall counts Report-tier hits and Report-or-Info hits.
  - A Blink-family bug must be found in every compared pair.
  - Report causes beyond a bug case's budget count as false alarms, and so does any Report cause on a control or expected-difference case, or in a pair the bug does not live in.

  Verify: unit tests on synthetic findings cover a hit, an Info-only hit, a budget overrun, a Blink bug found in one pair only (missed), and a control with one Report cause.
- [x] 2.3 Add the stability comparison: match the runs' trees with `MatchTrees`, and compare causes by kinds, side and matched node (design decision 4). Verify: a unit test with two runs whose only difference is a cause on one element reports the case unstable, with that cause; a test where the same element moves in `:nth-of-type` between runs reports it stable.
- [x] 2.4 Add the aggregation: per set, source, engine pair and category; first-run and worst-run values; the Wilson interval on every proportion; precision only when the set carries labels, with `unclear` counted apart. Verify: a unit test of a three-case fixture gives the expected counts and intervals in every breakdown.

## 3. The `bench` command and the report

- [x] 3.1 Add `omnisnap-lab bench score --set <dir> --bundles <dir> --out <dir>`. It reads the bundles, runs the pipeline where `findings.json` is missing (as `omnisnap-lab diff` does), times diff and triage per case and engine, and writes `report.json` and `report.md`. A case without a bundle is listed as missing. Verify: on `bench/sets/planted` with `testdata/golden/planted`, the report lists 31 cases and none missing, and two runs give `report.json` files that differ only in the date and the `timing` sections.
  - Note 2026-12-15: one deviation: `bench score` always runs the pipeline and ignores any `findings.json` in the bundle. A findings file carries neither the intent violations nor a diff time, and the golden bundles hold stale ones. The comparison is the lab's (`bench.Compare`, which `omnisnap-lab diff` and `mutate` now share). On the golden captures: 31 cases, none missing, recall 24/24, one false alarm (a `children-moved` Report cause in WebKit on `08-forms`), and two scorings identical apart from `date` and `timing` (the owner's call: the spec now says so).
- [x] 3.2 Add the parity test in `test/e2e`. `bench score` on the golden captures must give the same Report-tier recall per pair, budget results, control results and knowledge-base results as `TestPlantedGates`. Verify: `go test -tags e2e ./test/e2e/... -run BenchParity` passes, and it fails when one expected id in a temporary copy of the manifest is changed.
  - Note 2026-12-15: `TestPlantedBenchParity` (`test/e2e/bench_parity_test.go`) compares, case by case and pair by pair, the bench scorer with the gate's own comparison (`goldenPair`, now shared with `TestPlantedGates`), and validates the report against the schema. It passes; with `#target` changed in a copy of the manifest it reports the difference. The lab path sets engine families and the gate's does not: on the golden captures that changes no result. The native page `08-forms` is left out, as the gate leaves it out. The name starts with `Planted` so that CI's `-run Planted` (job `planted gates`) runs it; `-run BenchParity` still selects it.
- [x] 3.3 Add `omnisnap-lab bench run --set <dir> --engines <list> --runs N --out <dir>`.
  - It serves local cases with the planted server.
  - It captures each case N times with the same capture path as `omnisnap-lab crawl`.
  - It then scores as `bench score` does.
  - It records the machine (OS, CPU model, logical CPUs, memory, CI or not), the engine versions, the version and commit, and a flag when the tree has uncommitted changes.

  Verify: a live run with `--runs 2` on the planted set on the maintainer's machine writes a report with two runs per case, a stability figure, and median and p95 times for Chrome, Firefox and WebKitGTK.
  - Note 2026-12-15: verified with a live `bench run --runs 2` on the planted set on the maintainer's machine (Chrome 158, Firefox 161, WebKitGTK 2.54.4): 2 runs per case, 31/31 stable, recall 24/24, one false alarm (WebKitGTK, `08-forms`), median and p95 capture times for the three engines and diff-and-triage times for the two compared ones. `--engines` defaults to `chrome,firefox,webkitgtk`: a first run left to discovery took Brave as the Blink baseline. Local pages are served from the set's pages directory (`internal/bench/serve.go`, only the pages the cases name); the crawl's capturer now takes the output directory per page.
- [x] 3.4 Write `bench/report.schema.json` (`bench-report/1`), and validate every report against it in the command's tests. Verify: `go test ./internal/bench/...` validates the fixture reports, and fails on a report with a missing `machine` field.
  - Note 2026-12-15: the validator is `internal/bench/benchtest` (test-only, like `internal/schema/schematest`); the schema's `$id` is `urn:omnisnap:bench-report:1`, since `bench/` is not published by the site build.

## 4. Publishing the numbers

- [x] 4.1 Commit the first report under `bench/results/<date>-<version>-<set>/` (`report.json` and `report.md`, no captures), from a live `bench run --runs 2` on the planted set. Verify: the directory holds those two files only, and `report.md` names the commit it was run from.
  - Note 2026-12-15 (open, the owner's call): the first report must come from a clean tree, so it waits for this change to be committed. Then: `go build -o /tmp/omnisnap-lab ./cmd/omnisnap-lab && /tmp/omnisnap-lab bench run --set bench/sets/planted --runs 2 --out /tmp/bench-planted` (about 20 minutes here), and copy `report.json` and `report.md` into `bench/results/<date>-<version>-planted/`. A run from the uncommitted tree gave 24/24, 31/31 stable and one false alarm (WebKitGTK, `08-forms`); it is not committed because its report names a commit that lacks the code.
  - Done 2026-12-16: `bench/results/2026-12-16-v0.3.0-10-g0c7ba42-planted/` holds `report.json` and `report.md` only, from a live `bench run --runs 2` built from the clean commit `0c7ba42` (no modified-tree banner). 24/24, 6/6 intent, 31/31 stable, one false alarm (WebKitGTK, `08-forms`). The directory carries the set name because the owner chose one directory per set (History ZANZIBAR-274).
- [x] 4.2 Rewrite the README's "Measured results" to cite that report.
  - Rows whose value comes from the report carry their metric path in a code span (design decision 7).
  - A test in `test/internals` reads the cited report and fails on any difference, naming the row and both values.
  - The row "Precision on real sites" keeps saying it is not measured until `measure-real-site-precision` lands.

  Verify: the test passes, and fails after one value in a temporary copy of the README is changed.
  - Note 2026-12-15: the test is written, `TestReadmeMatchesTheCitedReport` in `test/internals/readme_test.go` (with `TestMetricValue`); it checks that a changed value is caught. Until the README cites a report (4.1), it fails.
  - Done 2026-12-16: the section cites both published reports; every row from a report carries its metric path, and `test/internals/readme_test.go` reads every cited report (rows pick their set by name). `go test ./test/internals/` passes.
- [x] 4.3 Document the harness.
  - Add a new wiki page, `docs/internals/Benchmarks.md`: set format, metrics, stability, timing, report, and how to publish. Its `## Source files` lists every new file. Link it from `_Sidebar.md`, `Ground-Truth-and-the-Model.md` and `Testing-and-CI.md`.
  - Add a "Benchmarks" section and the `bench` command to `specs/SPEC-ground-truth.md` (Commands, Project structure).

  Verify: `go test ./test/internals/` passes, and `grep -rl 'internal/bench' docs/internals/` finds `Benchmarks.md`.
  - Note 2026-12-15: `Benchmarks.md` is linked from `_Sidebar`, Ground-Truth, Testing-and-CI, Repository-Layout and Architecture; SPEC-ground-truth has §4b "Benchmarks", the `bench` commands and the new files. Every wiki check in `test/internals` passes; the package's only failure is 4.2's README test, which needs the report of 4.1.

## 5. Integration

- [x] 5.1 Run the whole suite as CI runs it, `go test ./...` and `go test -tags e2e ./test/e2e/...`, and check that `omnisnap-lab` is still not built by `tools/release`. Verify: both pass, and `grep -n 'omnisnap-lab' tools/release/*.go` finds no build target.
  - Done 2026-12-16: `go test ./...` passes (30 packages). `go test -tags e2e ./test/e2e/... -run Planted -count=1`, the selection `ci.yml` runs, passes in 852 s (`-timeout 40m`; the default 10 minutes is shorter than the run). A run of the whole e2e package without `-run` hit that 10-minute limit inside `TestGoldenGeometry` with no failure. `omnisnap-lab` appears in `tools/release` only in a comment and in the test that fails if a lab binary is built.
  - Note 2026-12-15 (open until 4.1): `go test ./...` passes except `TestReadmeMatchesTheCitedReport`, which waits for the report of 4.1 (`TestStitchBudget` failed once while a live benchmark ran in parallel, and passes on an idle machine). Every e2e test passes, `TestPlantedBenchParity` included, except `TestProgressStreamWithinTheCap`, which fails the same way on a clean worktree of `c810319`: this machine's Firefox has no Japanese font, so the run emits three "missing font" warnings the recorded stream lacks. On this machine the e2e suite needs `-timeout 40m` (`TestGoldenGeometry` alone takes 14 minutes). `tools/release/main.go` builds only `github.com/GerMP21/Omnisnap/cmd/omnisnap`; `omnisnap-lab` appears only in its comment.
