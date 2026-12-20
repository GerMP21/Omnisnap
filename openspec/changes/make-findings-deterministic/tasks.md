# Tasks

## 1. The order-dependent loops

- [x] 1.1 Make `internal/layoutdiff/analyze.go` (`byParent`) and `tables.go` (`byTable`) append causes in ascending parent uid order (design decision 1). Verify: a unit test with three parents, each with a child only in one engine, runs `Analyze` 50 times and gets the same causes in document order every time; the test fails when the sort is removed.
- [x] 1.2 Make the dominant line height (`internal/triage/kb.go`) and font (`internal/triage/evidence/calibration.go`) pick, among equal weights or counts, the candidate met first in the walk (design decision 2). Verify: unit tests with two tied candidates get the first one on 50 runs each.
- [x] 1.3 Add the guard test (design decision 3) over `internal/layoutdiff`, `internal/triage`, `internal/triage/evidence` and `internal/pipeline`, and mark each remaining order-free map range with `// order-free: <reason>`. Verify: the test passes, and fails naming the file and line when a temporary unmarked `range` over a map is added.

## 2. Determinism end to end

- [x] 2.1 Add a test that compares and triages a carousel-like fixture (slides only in Chrome, under different parents, with equal weight, visibility and height) 50 times through the pipeline. Verify: every run gives identical causes (ids, order, tiers, instances); the test fails on the code before 1.1.
- [x] 2.2 Score `t-altervista.org` of the first mutation measurement's run 2 five times with `TestRecomputedMutantsMatchTheSession` (`reuse-benchmark-captures`). Verify: the five runs agree with each other; record whether they agree with the stored causes in this task's line.
  - Done 2026-12-20: five runs with 4 workers, 2 min 39 s to 3 min 3 s each; the five outputs are byte-identical, and all 24 mutants agree with the stored causes (before the fix, two runs out of three disagreed on `t-altervista.org~firefox~7`).

## 3. Docs and checks

- [x] 3.1 Add the rule to `specs/SPEC-triage.md` (same captures, same findings; ties by document order) and to the wiki pages `Layout-Diff.md` and `Triage.md`, with the guard test under their Tests. Verify: `go test ./test/internals/` passes.
- [x] 3.2 Run `go vet ./...`, `go test ./...` and the planted gates (`go test -tags e2e ./test/e2e/... -run Planted`). Verify: all pass, with no change to the planted gates' results.

## Workflow follow-up

- The next release's notes say that a cause's id and the order of causes can change once on pages with ties.
- `reuse-benchmark-captures` task 3.3 is closed against this change: its differences are this bug, and after it two recomputations of run 2 agree.
