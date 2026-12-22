# Design

## Context

- `internal/triage/consequences.go`: the element's own `structural` check has no inline test. The `children-moved` loop skips `k.N.D == "inline"`.
- `form-control-size` (`internal/triage/kbrules.go`) matches any native control whose width or height differs. The capture does not record whether a size is explicit.
- `internal/viewer/app.js`: the global `keydown` handler ignores only `INPUT`, `TEXTAREA` and editable content. `renderBox` draws an unnumbered box per side, and `summary.json` has no boxes for other instances and no verified fix or noise floor.

## Goals / Non-Goals

**Goals:** close B34 to B37 as the owner decided them. **Non-goals:** recording explicit control sizes in the capture, which would change the capture format; adding evidence fields to the summary.

## Decisions

1. **B34: the code follows the spec** (owner, ZANZIBAR-161). The own check reads `a.N.D != "inline"`, the same test the children loop already uses. An `inline-block` or `inline-flex` element still counts, as in the children loop.
2. **B35: the spec follows the code** (owner, ZANZIBAR-162). K8's signature in SPEC-triage becomes "native form control whose width or height differs (engine defaults for padding, border and size)". The fix text stays.
3. **B37: number in list order** (owner, ZANZIBAR-163). The number is the cause's position in the order the list shows: Report first, then Info, in the summary's order within each tier. The box shows it in a small label at its top-left corner, and the cause header shows it before the tier chip. Boxes for other instances, the verified fix and the noise floor leave SPEC-viewer.
4. **B36: one guard.** The handler returns when the target is a `SELECT`, is inside `.pane` (`closest('.pane')`), is a text field or editable content, or `e.ctrlKey || e.metaKey || e.altKey`. Shift is allowed, since some layouts need it to type `j`.

## Risks / Trade-offs

- [B34 demotes inline causes that were Report only through `structural`] → measured by the planted gates (unchanged expected) and the lab recall with B31.
- [Numbers clutter small boxes] → the label sits outside the box's top edge, uses the box colour, and is hidden for boxes under 12 px.

## Migration Plan

Ships in `v0.3.0-rc.2`. Rollback is a revert.

## Open Questions

None.
