# Proposal

## Why

The audit in `update-wiki-from-code` (2026-12-02) found four places where triage or the viewer differs from its spec: backlog B34, B35, B36 and B37. The owner decided B34, B35 and B37 on 2026-12-02 (History ZANZIBAR-161, -162, -163) and first put them after `v0.3.0`. On 2026-12-02 the owner moved them, together with B36, before the stable: they ship in `v0.3.0-rc.2`.

## What Changes

- **B34 (code follows the spec):** the `structural` consequence skips an element whose own display is `inline`, as SPEC-triage's "non-inline" says. SPEC-triage adds that the 10% is of the width for x and width changes, and of the height for y and height changes.
- **B35 (spec follows the code):** K8 becomes "native form control whose width or height differs (engine defaults for padding, border and size)". `form-control-size` is unchanged.
- **B36:** the viewer's `j`, `k`, Home and End do nothing while a `<select>` or a screenshot pane has focus, or while Ctrl, Meta or Alt is held.
- **B37:** the viewer numbers its boxes, and the cause list shows the same number. SPEC-viewer drops boxes for other instances, the mechanism's verified fix and ink against the noise floor, because `summary.json` carries none of them.
- Not changed: the schemas, the KB entries' data, the model and its features.

Not **BREAKING**: no flag, schema, exit code or wrapper API changes. B34 can move an inline element's cause from Report to Info when `structural` was its only hard consequence.

## Capabilities

### New Capabilities

- `triage-consequences`: when `structural` applies, and what K8 covers.
- `report-viewer`: box numbers and the keyboard shortcuts of the HTML report.

### Modified Capabilities

None.

## Impact

- Code: `internal/triage/consequences.go`, `internal/viewer/app.js`, `internal/viewer/style.css`.
- Tests: `internal/triage` (an inline element moved more than 8 px), `internal/viewer/render_browsers_test.go` (box numbers, a focused select, a focused pane, modifier keys). The planted gates must still pass, and the lab's recall is re-measured with B31 (`retrain-model-on-fixed-labels`).
- Docs: `specs/SPEC-triage.md`, `specs/SPEC-viewer.md`, the wiki's `Triage.md` and `Viewer.md` (their "Where the code differs from the spec" entries go), `tasks/backlog.md` (B34 to B37).
- Release: `v0.3.0-rc.2` (release-v0-3-0 task 3.12).
