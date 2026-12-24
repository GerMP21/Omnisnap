# Tasks

## 1. The rule

- [x] 1.1 Add the exception to `tierOf` (design decision 1). Verify: a unit test for each scenario of the spec, and the golden parity test passes unchanged. **Done 2026-12-22:** `TestVerticalOverflowAloneDemotion`; `go test ./internal/triage/` passes, the golden test included.
- [x] 1.2 Measure the gain and the cost on the kept mutation runs, development half. Verify: natural Report causes per page and mutants found, before and after, per engine, are in `design.md`. **Done 2026-12-22.**
- [x] 1.3 Run the planted suite with the browsers. Verify: every planted bug is found as before. **Done 2026-12-22:** `TestPlantedGates` finds 24 of 24 on the kept planted captures (no control leaks, no budget breaks; intent pages 6 of 6), `TestPlantedBenchParity` passes, and `TestPlantedAppearanceBugs` passes with the browsers.

## 2. Docs

- [x] 2.1 Update `specs/SPEC-triage.md` § 3, `docs/internals/Triage.md`, `README.md` and the release notes. Verify: `go test ./...` passes, `test/internals` included. **Done 2026-12-23.**

## Workflow follow-up

- The final measurement (backlog B49) is scored with this rule.
