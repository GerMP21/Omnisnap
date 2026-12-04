# Proposal

## Why

Since the release review before `v0.2.0-rc.1`, every element inside an open shadow root is named by its outermost shadow host, because `document.querySelector` cannot reach inside a shadow root (`element-selectors`). So two different elements inside one component share one selector. `fix-lab-labels` fixed the lab half of backlog B15, which keyed causes by that selector. The half users see is still open (B15's success criterion 2):

- a cause's `instances` list repeats the host's selector once per element inside the component;
- the "Dynamic:" warning's selectors (and the "page changes over time" warning's region list) can repeat it;
- the symptoms list can carry the same (selector, kind) twice;
- the PR comment folds two different Report causes with the same title inside one component into one row, because it groups by page, title and selector.

The owner put it in a second candidate, `v0.3.0-rc.2`, before the stable (2026-12-02).

## What Changes

- A cause's `instances` lists each distinct selector once, in order, at most 50. `count` still counts the elements.
- The dynamic regions (`dynamic` in `summary.json` and `findings.json`, the viewer's "Dynamic:" line, the "page changes over time" warning) name each selector once, up to five per side, as now.
- The symptoms list carries each (selector, kind) once.
- The PR comment shows one row per Report cause: two causes of one result with the same title and selector stay two rows (owner, 2026-12-02). The same cause seen in several browsers and hosts is still one row.
- The viewer's "N instances" list says when fewer selectors than elements are listed because some share a selector.
- Not changed: cause ids (already unique, with a `|2` suffix), the number of causes, tiers, triage and the model's input, the selectors themselves, and every schema's structure. `instances`' description in `summary.schema.json` is reworded to say distinct selectors (`findings.schema.json`'s cause takes it through `allOf`); no property is added or removed.

No change is **BREAKING**: no flag, exit code, event, input or wrapper API changes, and a bundle written by `v0.3.0-rc.1` still validates.

## Capabilities

### New Capabilities

- `shadow-tree-output`: how the shipped output (instances, dynamic regions, symptoms, the PR comment) names several elements that share one selector because they are inside one shadow tree.

### Modified Capabilities

None. `element-selectors` keeps every requirement; this change only states what the outputs built on those selectors do with duplicates.

## Impact

- Code: `internal/triage/group.go` (instances), `internal/layoutdiff/warnings.go` (`topMasked`), `internal/layoutdiff/analyze.go` (symptoms), `internal/cli/comment.go` (`gatherPages`), `internal/viewer/app.js` (the instances summary).
- Tests: a shadow-DOM fixture in each package's tests; the existing golden and planted tests must pass unchanged on pages without shadow trees.
- Schemas: the `instances` description only, in `schema/summary.schema.json`, which `schema/findings.schema.json` inherits (`summary/1`, `findings/1` stay valid for every earlier bundle).
- Docs: `specs/SPEC-bundle-schema.md`, `specs/SPEC-ci-action.md` (the comment's grouping), `specs/SPEC-layout-diff.md` if it describes the lists, and the wiki pages naming the touched files.
- Release: ships in `v0.3.0-rc.2` (release-v0-3-0 gets a task for it); the stable is cut from rc.2. Backlog B15 closes with it.
