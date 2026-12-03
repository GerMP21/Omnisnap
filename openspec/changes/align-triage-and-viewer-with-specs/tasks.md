# Tasks

## 1. Records

- [x] 1.1 Point backlog B34, B35, B36 and B37 at this change (their **Status** says in progress here, for `v0.3.0-rc.2`, owner 2026-12-02). Verify: `grep -n 'align-triage-and-viewer-with-specs' tasks/backlog.md` finds four Status lines.
  - Note 2026-12-02: backlog Status lines point here.

## 2. Triage

- [x] 2.1 B34: `consequences.go`, the element's own `structural` check skips `display: inline` (design decision 1). Verify: a new test in `internal/triage` (an inline `span` moved 20 px gets no `structural`; a 100 px `div` moved 20 px does); `go test ./internal/triage/` passes.
  - Note 2026-12-02: TestStructuralSkipsInlineElement; fails with the inline test removed.
- [x] 2.2 B34 and B35 in `specs/SPEC-triage.md`: the consequences list says which size the 10% is of; K8's signature becomes "native form control whose width or height differs (engine defaults for padding, border and size)". Verify: `grep -n 'K8' specs/SPEC-triage.md` shows the new signature.
  - Note 2026-12-02: K8 signature reworded; the structural entry names the axis the 10% is of.

## 3. Viewer

- [x] 3.1 B37: number the boxes and the cause list in list order (design decision 3); `style.css` styles the label. Verify: `TestRenderInChrome` checks that r0's boxes carry the numbers its list shows.
  - Note 2026-12-02: causeNumbers in app.js; .box-num and .cause-num in style.css. TestRenderInChrome swaps r0 so the Info cause comes first in the summary and checks list and boxes read width=1, only-in-baseline=2; fails with numbering in summary order.
- [x] 3.2 B37 in `specs/SPEC-viewer.md`: boxes are numbered and drawn for the cause's own element; the evidence lists mechanism, consensus, perception, ink and intent relations; the verified fix and the noise floor go. Verify: `grep -n 'noise floor' specs/SPEC-viewer.md` finds nothing.
  - Note 2026-12-02: SPEC-viewer: numbered boxes for the cause own element, evidence list as the summary carries it, the shortcut guard; no noise floor or verified fix.
- [x] 3.3 B36: the global `keydown` handler ignores a focused `<select>`, a focused pane and Ctrl, Meta or Alt (design decision 4). Verify: `TestRenderInChrome` presses `j` with the host select focused (merged fixture), End with a pane focused, and Ctrl+End, and the focused result does not change.
  - Note 2026-12-02: One guard: Ctrl/Meta/Alt, INPUT, TEXTAREA, SELECT, editable, inside .pane. TestRenderInChrome checks Ctrl+End and End on a focused pane; TestMergedReportHostFilterInChrome checks j on the focused host select (a different test from the one the task names: the select exists only in the merged report). Each check fails with the guard removed.

## 4. Docs and verification

- [x] 4.1 Wiki: `Triage.md` and `Viewer.md` lose their "Where the code differs from the spec" entries for B34, B35 and B37 (B36's note in Viewer.md goes too), and describe the new behaviour. Verify: `go test ./test/internals/` passes.
  - Note 2026-12-02: Triage.md and Viewer.md lose their differs entries (Triage.md loses the section) and describe the new behaviour; README K8 line still holds. go test ./test/internals/ ok.
- [x] 4.2 Run `go vet ./...`, `go test ./...`, the viewer's browser tests and the planted gates. Verify: every command passes; the planted gates' expected outputs are unchanged.
  - Note 2026-12-02: go vet ./... (also -tags browsers e2e), go test ./..., go test -tags browsers ./internal/viewer/ and go test -tags "e2e browsers" ./test/e2e/... -run Planted (666 s) pass; testdata unchanged.
- [x] 4.3 Hand off to `release-v0-3-0` task 3.12: the release-note lines (inline elements no longer get `structural`; numbered boxes; the report's shortcuts leave focused controls alone). Backlog B34 to B37 become done when rc.2 ships. Verify: `grep -n 'align-triage-and-viewer-with-specs' openspec/changes/release-v0-3-0/tasks.md` finds it.
  - Note 2026-12-02: release-v0-3-0 3.12 lists the change and its lines.
