# Tasks

## 1. The comparison

- [x] 1.1 Make `pipeline.Inputs` take the evidence as a function of the run, call it after `PairRuns`, and return the chosen runs in `Pair` (design decisions 1 and 3). Verify: a test with two runs of different height, where run b is chosen, fails before the change and passes after it; another has no picture for run b and gives no picture evidence. **Done 2026-12-28:** `TestPicturesComeFromTheComparedRun`, `TestAMissingPictureIsNotReplaced`.
- [x] 1.2 Move the lab to it (`internal/bench/bundle.go`, mutants included). Verify: rescoring the 30 affected development sites gives 930 Report causes for the half, as the prototype did, or the difference is explained here. **Done 2026-12-28:** the whole half was rescored: 930, the same causes as the prototype, one by one.
- [x] 1.3 Review the golden pairs that choose run b. Verify: each changed cause is listed here with its reason; `go test ./internal/...` passes. **Done 2026-12-28:** three pairs choose run b, all real pages; no planted pair does. python-org/webkit: the same 18 causes. stripe/firefox: 92 causes to 14, and tailwindcss/webkit: 43 to 9; every cause that went (6 Report and 72 Info, and 34 Info) is an `appearance` one. The reference folder holds no picture of run b, so these pairs now get no picture evidence instead of evidence from the wrong run. No test or stored result changed, because the tests on these pages compare layout only.

## 2. The product

- [x] 2.1 Take `shots`, the change warning, the blocked hosts and the audit from the chosen run in `internal/cli/bundle.go` (design decision 2). Verify: a CLI test whose fake engine needs run b finds `<engine>-b.png` in `summary.json`, with its size. **Done 2026-12-28:** `TestTheBundleShowsTheComparedRun`.
- [x] 2.2 Check the report in a browser on a page that chooses run b. Verify: the viewer's browser test finds each box on its element. **Done 2026-12-28:** `TestBoxesSitOnTheSecondRunsPicture`, in Chrome.
- [x] 2.3 Check that merge and the Action keep the second run's picture. Verify: a merged bundle of the page in 2.1 opens with both pictures. **Done 2026-12-28:** `TestMergeKeepsTheSecondRunsPicture`; the Action uploads the bundle that merge writes.
- [x] 2.4 Update the three specs of the proposal, the wiki pages found with `grep -rl '<path>' docs/internals/`, and the release notes. Verify: `go test ./test/internals/` passes.

## 3. The labels

- [x] 3.1 Take the crops from the compared runs, record them in packets and labels, and apply design decision 4. Verify: unit tests for a label without a recorded run, on a pair that uses run a and on one that does not. **Done 2026-12-28:** `TestALabelFromOtherCapturesIsMadeAgain`.
- [x] 3.2 Describe it in `docs/internals/Benchmarks.md`. Verify: `go test ./test/internals/` passes.

## 4. Integration

- [x] 4.1 Run `go vet ./...`, `go test ./...` and the planted gates. Verify: every planted bug is found as before. **Done 2026-12-28.**

## Workflow follow-up

- Point backlog B55 at the result when this is archived.
