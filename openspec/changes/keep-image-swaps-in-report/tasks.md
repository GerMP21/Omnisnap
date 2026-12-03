# Tasks

## 1. Records

- [x] 1.1 Point backlog B28 at this change (in progress, for `v0.3.0-rc.2`, owner 2026-12-02). Verify: `grep -n 'keep-image-swaps-in-report' tasks/backlog.md` finds B28's Status line.
  - Note 2026-12-02: backlog B28 Status line points here.

## 2. Code and measurement

- [x] 2.1 `appearance.Recolored` and `Graphic.Recolored` (design decision 2). Verify: `TestRecolored` in `internal/appearance` (flat blue against flat yellow, one mark in other colours: recoloured; identical, white against light grey, a picture against a placeholder, different marks: not); `go test ./internal/appearance/` passes.
  - Note 2026-12-02: appearance.Recolored in ink.go, Graphic.Recolored set by Detect for graphics tags; TestRecolored passes.
- [x] 2.2 The pipeline passes the recoloured uids to triage, and `tierOf` keeps them out of the media exception (design decision 3). Verify: `TestLineHeightOnMediaDemotion` checks a recoloured `img` is Report and the same `img` without it is Info; `go test ./internal/triage/ ./internal/pipeline/` passes.
  - Note 2026-12-02: triage.Options/Context.Recolored, tierOf skips the media exception for them; TestLineHeightOnMediaDemotion checks both; go test ./internal/appearance/ ./internal/triage/ ./internal/pipeline/ ok.
- [x] 2.3 Measure the crawl: the media appearance causes that move to Report, per clean page, against the Report causes per page before. Verify: the counts are recorded here and in SPEC-triage §3.
  - Note 2026-12-02: Lab harness over crawl/crawl-out (457 clean pages, Chrome vs Firefox, probes and screenshots): 70 of 4,413 media appearance causes move to Report, on 24 pages; 3.48 to 3.64 Report causes per clean page. Mostly icons under an overlay or a fade in one engine. Recorded in SPEC-triage §3 and design.md.
- [x] 2.4 `TestPlantedAppearanceBugs` runs with probes (design decision 4). Verify: before 2.2 it fails on the four media pages with mechanism `lh`; after, it passes with the controls clean.
  - Note 2026-12-02: With probes, before 2.2: the four media pages failed (info, mechanism lh), background-swap report. After: ok (115 s), controls clean.

## 3. Docs and verification

- [x] 3.1 `specs/SPEC-triage.md` §3: the recoloured clause and the measured rationale; `specs/SPEC-appearance-diff.md`: the recoloured test. Wiki: `Triage.md`, `Appearance-Diff.md`, `Ground-Truth-and-the-Model.md`. Verify: `go test ./test/internals/` passes.
  - Note 2026-12-02: SPEC-triage §3, SPEC-appearance-diff (Recoloured), wiki Triage.md, Appearance-Diff.md, Ground-Truth-and-the-Model.md; go test ./test/internals/ ok.
- [x] 3.2 Run `go vet ./...`, `go test ./...` and the planted gates. Verify: every command passes.
  - Note 2026-12-02: go vet ./... (also -tags browsers e2e), go test ./... and the planted gates (go test -tags "e2e browsers" ./test/e2e/... -run Planted, 666 s) pass with the change.
- [x] 3.3 Hand off to `release-v0-3-0` task 3.12 (release-note line: an image, SVG, canvas or filter drawn in another colour stays in Report). Backlog B28 becomes done when rc.2 ships. Verify: `grep -n 'keep-image-swaps-in-report' openspec/changes/release-v0-3-0/tasks.md` finds it.
  - Note 2026-12-02: release-v0-3-0 3.12 carries the release-note line.
