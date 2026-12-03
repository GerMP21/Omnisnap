# Tasks

## 1. Records

- [x] 1.1 Point backlog B15 at this change: its **Status** line in `tasks/backlog.md` says criterion 1 is done in `fix-lab-labels` and criterion 2 is in progress in OpenSpec change [`dedupe-shadow-tree-output`](../openspec/changes/dedupe-shadow-tree-output/tasks.md), for `v0.3.0-rc.2` (owner, 2026-12-02). Verify: `grep -n 'dedupe-shadow-tree-output' tasks/backlog.md` finds the B15 line.
  - Note 2026-12-02: B15's Status line points here; `grep -n dedupe-shadow-tree-output tasks/backlog.md` finds it.

## 2. Each list of selectors names a selector once

- [x] 2.1 `internal/triage/group.go`: build `instances` from the distinct selectors of the cause's findings, in order, at most 50 (design decision 1); `Count` stays `len(inst)` (decision 2). Verify: a new test in `internal/triage` with three findings sharing one selector and one with another gives `Count` 4 and two instances; `go test ./internal/triage/` passes.
  - Note 2026-12-02: `distinctSelectors` in group.go; `internal/triage/instances_test.go` (count 4, two instances; the cap counts distinct selectors); `go test ./internal/triage/` passes, golden parity unchanged.
- [x] 2.2 `internal/layoutdiff/warnings.go`, `topMasked`: collect up to five distinct selectors; the boxes are unchanged. Verify: a test with two masked top elements that share a selector gives one selector and two boxes; `go test ./internal/layoutdiff/` passes.
  - Note 2026-12-02: `topMasked` skips a selector it already lists; `TestTopMaskedNamesASharedSelectorOnce` in `internal/layoutdiff/shadow_dedupe_test.go` (one selector, two boxes); fails without the fix.
- [x] 2.3 `internal/layoutdiff/analyze.go`: append a symptom only when the same (selector, kind) is not already in the list. Verify: a test with two overflowing children of one shadow host, each explained, gives one `overflow-x` symptom; `go test ./internal/layoutdiff/` passes.
  - Note 2026-12-02: `Analysis.addSymptom` keeps one per (selector, kind); `TestSymptomsOncePerSelectorAndKind` (two overflowing divs inside `my-card#card`, each explained by its paragraph, give one `overflow-x`) and `TestAddSymptomKeepsDistinctPairs`; both fail without the fix.

## 3. The PR comment shows one row per Report cause

- [x] 3.1 `internal/cli/comment.go`, `gatherPages`: key an issue by slug, title, selector and the cause's occurrence among the result's earlier Report causes with that title and selector (design decision 3). Verify: new cases in `internal/cli/comment_test.go`: two Report causes with one title and selector in one result give two issues; the same cause in Firefox and WebKitGTK gives one issue naming both; the existing comment tests pass unchanged.
  - Note 2026-12-02: Key gains the occurrence `seen[title+selector]`; `TestRenderCommentTwoCausesInOneComponent` (two rows, each naming Safari and Firefox; with the second cause in Firefox only, the first still folds); it fails without the fix; `TestRenderComment` (one cause in two browsers, one row) passes unchanged.

## 4. The viewer

- [x] 4.1 `internal/viewer/app.js`: when `instances.length < min(count, 50)`, the instances list adds "some elements share a selector: elements inside one shadow tree are named by their host" (decision 4). Verify: the viewer's tests pass (`go test ./internal/viewer/`), and a rendered report of a fixture with `count` 3 and one instance shows the note.
  - Note 2026-12-02: Note `p.instances-note` in app.js (style.css `.instances-note`); `TestRenderInChrome` (browsers tag) sets r0's Report cause to count 3 and one instance and checks "3 instances" and the note; passes in Chromium; `go test ./internal/viewer/` passes.

## 5. Schemas, specs and wiki

- [x] 5.1 Reword `instances`' description in `schema/summary.schema.json` (which `schema/findings.schema.json`'s cause inherits) to "Distinct selectors of the elements with this cause, at most 50; `count` counts the elements. Elements inside one open shadow tree share their host's selector." No other schema edit (decision 5). Verify: `go test ./internal/schema/...` passes, and `git diff schema/` shows description lines only.
  - Note 2026-12-02: Only `schema/summary.schema.json` changes: `findings.schema.json`'s cause is `allOf` summary's `$defs/cause`, so it inherits the description. `git diff schema/` is one description line; `go test ./internal/schema/...` passes.
- [x] 5.2 Specs: `specs/SPEC-bundle-schema.md` (what `instances` and `count` hold), `specs/SPEC-ci-action.md:142` (the comment shows each Report cause once; two causes of one result with one title and selector are two rows), and any line in `specs/SPEC-layout-diff.md` or `specs/SPEC-triage.md` that describes these lists. Verify: `grep -n 'instances' specs/SPEC-bundle-schema.md` shows the new wording.
  - Note 2026-12-02: SPEC-bundle-schema (a row for `count`, `instances`, `dynamic`, `symptoms`), SPEC-ci-action (the grouping), SPEC-layout-diff step 8 ("Shared selectors"), SPEC-triage step 6 (instances is the element count in `impact`; `instances` lists distinct selectors).
- [x] 5.3 Wiki (rule 7): every page `grep -rl` finds for the touched files (`group.go`, `warnings.go`, `analyze.go`, `comment.go`, `app.js`, the two schemas), at least `Merge-and-PR-Comment.md` (the `gatherPages` bullet), `Triage.md`, `Layout-Diff.md`, `Viewer.md` and `Data-Contracts.md`. Verify: `go test ./test/internals/` passes.
  - Note 2026-12-02: Triage.md (grouping, `instances_test.go`), Layout-Diff.md (Selectors, `shadow_dedupe_test.go`), Merge-and-PR-Comment.md (`gatherPages`, the new test), Viewer.md (the note, the Chrome check), Data-Contracts.md (`count` and `instances`). Wrappers, Extending-Omnisnap and CLI-and-Orchestration name the touched files but not these lists. `go test ./test/internals/` passes.

## 6. Verification and hand-off

- [x] 6.1 Run `go vet ./...`, `go test ./...`, the npm and PyPI wrapper tests, `python3 -m unittest discover tools/site` and `openspec validate --all --strict`. The planted gates' expected outputs do not change (no planted page has a shadow tree). Verify: every command passes, and the counts are recorded here.
  - Note 2026-12-02: gofmt clean; `go vet ./...` clean; `go test ./...` 28 packages ok; `go test -tags browsers ./internal/viewer/ -run TestRenderInChrome` passes (Chromium); `export-planted.mjs --check` (31 pages); `go test -tags e2e ./test/e2e/... -run Planted -count=1 -timeout 60m` passes all five (TestPlantedGates, Selectors, AuditPages, AppearanceBugs, AppearancePages; 1303 s here, past the default 10-minute timeout); npm wrapper 16/16 (default TMPDIR); PyPI wrapper 24 passed; `python3 -m unittest discover tools/site` 45 OK; `openspec validate --all --strict` 19 passed.
- [x] 6.2 Hand off to `release-v0-3-0`: a `v0.3.0-rc.2` task there names this change, its release-note lines (`instances` lists distinct selectors; the PR comment keeps two causes inside one component apart; the viewer notes shared selectors), and that the stable is cut from rc.2. B15's Status becomes done once rc.2 ships. Verify: `grep -n 'dedupe-shadow-tree-output' openspec/changes/release-v0-3-0/tasks.md` finds it.
  - Note 2026-12-02: release-v0-3-0 task 3.12 (rc.2: the change, its release-note lines, the bump, the checks of 3.11, B15 done with the tag); section 4 says rc.N is rc.2; 4.1 takes the rc.2 lines. `grep -n dedupe-shadow-tree-output openspec/changes/release-v0-3-0/tasks.md` finds it.
