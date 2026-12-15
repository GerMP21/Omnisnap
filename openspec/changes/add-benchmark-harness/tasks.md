# Tasks

## 1. Set manifests

- [ ] 1.1 Add `internal/bench` with the manifest type and its loader: set name, version and source; for each case its id, page, kind, engine family, expected elements, category, budget, provenance and licence. Rejection errors name the case and the field. Verify: unit tests accept a valid manifest, reject a `bug` case with no expected elements, reject an unknown kind, and reject a duplicate case id, each with the case named in the error.
- [ ] 1.2 Generate `bench/sets/planted/set.json` from `testdata/planted/expectations.json` with `omnisnap-lab bench planted-set`.
  - The 24 planted pages become `bug` cases in the Firefox family, with categories taken from the page names.
  - The 4 controls and the native page become `control` cases.
  - The 2 knowledge-base pages become `expected-difference` cases.

  Verify: a test regenerates the manifest and finds it byte-identical to the committed one, and `jq '.cases | length'` gives 31.

## 2. Scoring

- [ ] 2.1 Move the Wilson interval from `test/e2e/planted_test.go` into `internal/bench`, and have the gate call it. Verify: the unit test reproduces the gate's values for 24/24, 23/24 and 0/0, and `go test -tags e2e ./test/e2e/... -run Planted` still passes.
- [ ] 2.2 Implement case scoring as specified in `specs/benchmark-harness/spec.md`, from a case's captures and `findings.json`.
  - Recall counts Report-tier hits and Report-or-Info hits.
  - A Blink-family bug must be found in every compared pair.
  - Report causes beyond a bug case's budget count as false alarms, and so does any Report cause on a control or expected-difference case.

  Verify: unit tests on synthetic findings cover a hit, an Info-only hit, a budget overrun, a Blink bug found in one pair only (missed), and a control with one Report cause.
- [ ] 2.3 Add the stability comparison: match the runs' trees with `MatchTrees`, and compare causes by kinds, side and matched node (design decision 4). Verify: a unit test with two runs whose only difference is a cause on one element reports the case unstable, with that cause; a test where the same element moves in `:nth-of-type` between runs reports it stable.
- [ ] 2.4 Add the aggregation: per set, source, engine pair and category; first-run and worst-run values; the Wilson interval on every proportion; precision only when the set carries labels, with `unclear` counted apart. Verify: a unit test of a three-case fixture gives the expected counts and intervals in every breakdown.

## 3. The `bench` command and the report

- [ ] 3.1 Add `omnisnap-lab bench score --set <dir> --bundles <dir> --out <dir>`. It reads the bundles, runs the pipeline where `findings.json` is missing (as `omnisnap-lab diff` does), times diff and triage per case and engine, and writes `report.json` and `report.md`. A case without a bundle is listed as missing. Verify: on `bench/sets/planted` with `testdata/golden/planted`, the report lists 31 cases and none missing, and two runs give `report.json` files that differ only in the date.
- [ ] 3.2 Add the parity test in `test/e2e`. `bench score` on the golden captures must give the same Report-tier recall per pair, budget results, control results and knowledge-base results as `TestPlantedGates`. Verify: `go test -tags e2e ./test/e2e/... -run BenchParity` passes, and it fails when one expected id in a temporary copy of the manifest is changed.
- [ ] 3.3 Add `omnisnap-lab bench run --set <dir> --engines <list> --runs N --out <dir>`.
  - It serves local cases with the planted server.
  - It captures each case N times with the same capture path as `omnisnap-lab crawl`.
  - It then scores as `bench score` does.
  - It records the machine (OS, CPU model, logical CPUs, memory, CI or not), the engine versions, the version and commit, and a flag when the tree has uncommitted changes.

  Verify: a live run with `--runs 2` on the planted set on the maintainer's machine writes a report with two runs per case, a stability figure, and median and p95 times for Chrome, Firefox and WebKitGTK.
- [ ] 3.4 Write `bench/report.schema.json` (`bench-report/1`), and validate every report against it in the command's tests. Verify: `go test ./internal/bench/...` validates the fixture reports, and fails on a report with a missing `machine` field.

## 4. Publishing the numbers

- [ ] 4.1 Commit the first report under `bench/results/<date>-<version>/` (`report.json` and `report.md`, no captures), from a live `bench run --runs 2` on the planted set. Verify: the directory holds those two files only, and `report.md` names the commit it was run from.
- [ ] 4.2 Rewrite the README's "Measured results" to cite that report.
  - Rows whose value comes from the report carry their metric path in a code span (design decision 7).
  - A test in `test/internals` reads the cited report and fails on any difference, naming the row and both values.
  - The row "Precision on real sites" keeps saying it is not measured until `measure-real-site-precision` lands.

  Verify: the test passes, and fails after one value in a temporary copy of the README is changed.
- [ ] 4.3 Document the harness.
  - Add a new wiki page, `docs/internals/Benchmarks.md`: set format, metrics, stability, timing, report, and how to publish. Its `## Source files` lists every new file. Link it from `_Sidebar.md`, `Ground-Truth-and-the-Model.md` and `Testing-and-CI.md`.
  - Add a "Benchmarks" section and the `bench` command to `specs/SPEC-ground-truth.md` (Commands, Project structure).

  Verify: `go test ./test/internals/` passes, and `grep -rl 'internal/bench' docs/internals/` finds `Benchmarks.md`.

## 5. Integration

- [ ] 5.1 Run the whole suite as CI runs it, `go test ./...` and `go test -tags e2e ./test/e2e/...`, and check that `omnisnap-lab` is still not built by `tools/release`. Verify: both pass, and `grep -n 'omnisnap-lab' tools/release/*.go` finds no build target.
