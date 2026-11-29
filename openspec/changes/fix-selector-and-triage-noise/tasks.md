# Tasks

For `v0.2.0-rc.6` (owner, 2026-11-29). Backlog B12 (group 1) and B13 (group 2). Each group lands its own tests, spec edits and wiki pages (CONTRIBUTING rule 7). design.md's Open Questions 1 and 2 are owner decisions. The tasks follow the recommendations.

## 1. A class with a non-breaking space stays one class (B12)

- [ ] 1.1 Open Question 1 (recommended): in `assets/inject/extract.js` and `spikes/layout-diff/inject/extract.js`, normalize `class` with `normClass` (ASCII whitespace only, design Decision 1), and keep `norm` for text and names. Regenerate `assets/inject/SHA256SUMS`. If `align-specs-with-code`'s `bg` edit landed first, rebase onto it. Verify: `go test ./assets/inject/` passes, and `go test -tags browsers ./internal/drivers/ -run Conformance` passes with a new case: a page with `class="a&nbsp;b c"` gives `c` equal to `a` U+00A0 `b c` in Chrome, Firefox and WebKitGTK.
- [ ] 1.2 Add `selector.Classes` (ASCII-whitespace split) and use it in `selector.Segment`, `layoutdiff.intentSig` and `triage.signature`, in place of `strings.Fields`. Verify: unit tests:
  - `Classes("a b c")` is `["a b", "c"]`, and `Classes("a\tb\nc")` is `["a", "b", "c"]`;
  - `Segment` of that node names `a\a0 b` and `c`;
  - two siblings with that class get the same `signature` and the same `intentSig`.
- [ ] 1.3 Open Question 2 (recommended): `selector.Ident` writes runes ≥ U+0080 with `unicode.IsSpace`, and U+FEFF, as hex escapes (design Decision 2). Add `TestIdentEscapesUnicodeSpaces`, and name the exception in the package comment. Verify: `go test ./internal/selector/` passes, with `TestIdentMatchesCSSEscape` unchanged and U+00A0 → `\a0 `, U+3000 → `\3000 `, U+FEFF → `\feff `.
- [ ] 1.4 Planted fixture: add `testdata/planted/selector-nbsp-class.html`. It has a planted difference (a `.ff` rule) on `<button class="btn&nbsp;primary" data-expect="…">` inside an element with an id. Add it to `TestPlantedSelectors`' slugs (`test/e2e/selector_test.go`). Verify: `go test -tags e2e ./test/e2e/ -run PlantedSelectors` passes on Chrome and Firefox, and the cause's selector contains `btn\a0 primary` and selects the button in the baseline page.
- [ ] 1.5 No change for old captures: count the class values with a non-ASCII space in the golden captures and in the shipped corpus (`testdata/golden/**/*.json`, and any lab bundles the owner keeps). Verify: the count (0 expected) is recorded in this task's line, and `go test -tags e2e ./test/e2e/...` and `go test ./internal/triage/...` pass with no golden file edited (`git diff --stat testdata/golden/` is empty).
- [ ] 1.6 Docs:
  - `specs/SPEC-layout-diff.md` §8, "Selectors": the ASCII-whitespace class rule, and the escaping exception for non-ASCII spaces.
  - `specs/SPEC-capture.md` §1 step 4, "Extract": classes are split as HTML splits them.
  - The developer wiki: `Layout-Diff.md`, `Capture-Pipeline.md`, `DOM-Audit.md`, `Glossary.md` and `Triage.md` (every page `grep -rl 'internal/selector\|extract.js\|internal/triage/group.go' docs/internals/` returns). The new fixture goes where the planted pages are listed.
  - Backlog B12's **Status**: "planned, OpenSpec change [`fix-selector-and-triage-noise`](../openspec/changes/fix-selector-and-triage-noise/tasks.md) (since 2026-11-29), for `v0.2.0-rc.6`". It becomes "done in code" when this group is ticked.

  Verify: `go test ./test/internals/` passes, and `grep -n 'fix-selector-and-triage-noise' tasks/backlog.md` finds B12's line.

## 2. Each engine family counts once in design intent (B13)

- [ ] 2.1 Reproduce first: in `test/e2e` (`e2e` tag, golden captures), run `pipeline.Run` for `28-table-layout`, Chrome against Firefox, with eight thirds made from the goldens: Chrome's captures as `brave`, `chromium` and `edge`, Firefox's as `firefox-esr`, and WebKit's as `webkitgtk` and `wpe`, with their families. Verify: on today's code the test fails with more than 3 causes, and the count is recorded in this task's line. If the clones do not reproduce the flood, record that, and use the eight-engine bundle from `cap-live-browsers` task 3.7 (or a new live run) as the fixture instead.
- [ ] 2.2 Add `Family` to `pipeline.ThirdCapture`, `BaselineFamily` and `EngineFamily` to `pipeline.Inputs`, and `discovery.FamilyOf(id)`. Verify: a `discovery` unit test gives the family of every catalog id, `webkitgtk`, `wpe` and `safari`, and an empty family for an unknown id.
- [ ] 2.3 `pipeline.Run`: call `prepThirds` once, then `pickThirds` (design Decision 3), and feed the picked set to `IntentViolations`, triage's `Thirds` and `HasThirds`. Verify: `internal/pipeline` unit tests:
  - A's and B's families are dropped;
  - one third per remaining family, the best-matching one, with ties broken by the lower id;
  - thirds with no family each count as their own family;
  - an all-Blink pair gets "needs a third engine family";
  - 2.1's test passes: at most 3 causes, and the planted target found.
- [ ] 2.4 Pass the families from `writeBundle` (`internal/cli/bundle.go`, from `p.engines`) and from the lab's `compare` (`cmd/omnisnap-lab/diff.go`, through `discovery.FamilyOf`). Verify:
  - a fake-environment `run_test.go` case with chrome, brave, edge, firefox and webkitgtk: the Chrome-Firefox result's intent `keptBy` never names brave or edge;
  - `TestGoldenCauseParity`, `TestPlantedGates`, `TestGoldenTriageParity` and `TestProgressStreamWithinTheCap` pass unchanged;
  - `go test ./cmd/omnisnap-lab/...` passes.
- [ ] 2.5 Live, on the owner's machine: the planted suite with every engine (Brave, Chrome, Chromium, Edge, Firefox, Firefox ESR, WebKitGTK, WPE) and `--max-browsers 3`, as in `cap-live-browsers` task 3.7. Verify: `28-table-layout` has at most 3 causes for every engine, Firefox and Firefox ESR find 24/24 planted bugs in the Report tier, and the control and KB pages have 0 Report causes. All of it is recorded in this task's line, next to 3.7's numbers.
- [ ] 2.6 The Windows runner (Chrome, Edge and Firefox, two of them Blink): compare the intent causes in the pull request's `e2e-action.yml` Windows bundle with rc.5's (run 46197780696). Verify: both counts and the run IDs are recorded in this task's line, and the merged report still has intent results from Linux and macOS.
- [ ] 2.7 Docs:
  - `specs/SPEC-layout-diff.md` §6: one third per other family, the best-matching engine; several engines of a family count once; an all-Blink pair has no intent check.
  - `specs/SPEC-triage.md`'s `consensus` row: the same rule.
  - The developer wiki: `Layout-Diff.md`, `Triage.md`, `CLI-and-Orchestration.md`, `Architecture.md`, `Ground-Truth-and-the-Model.md` and `Discovery.md` (`FamilyOf`).
  - Backlog B13's **Status** points here, and its two open questions are answered with design Decision 3.

  Verify: `go test ./test/internals/` passes, and `grep -n 'fix-selector-and-triage-noise' tasks/backlog.md` finds B13's line.

## 3. Integration and hand-off

- [ ] 3.1 CI on the change's pull request: the unit tests on Linux, Windows and macOS, the conformance job (1.1's case), the planted-gates job (`go test -tags e2e ./test/e2e/... -run Planted`, which includes 1.4), and `e2e-action.yml` dispatched by hand (for 2.6). Verify: the run IDs are recorded in this task's line, and `openspec validate fix-selector-and-triage-noise --strict` passes.
- [ ] 3.2 Hand off to `release-v0-2-0`'s rc.6 candidate. Do not tag anything here. Give it design Decision 4's two release-note lines and B12's and B13's closing Status lines for the tag. Verify: `release-v0-2-0`'s rc.6 task names this change, and its notes draft carries both lines.

## Workflow follow-up

- Ships in `v0.2.0-rc.6`. The stable `v0.2.0` is cut from that candidate.
- B12 and B13 close with the rc.6 tag. Their Status lines then say done, pointing at this change.
- Archive the change once `v0.2.0` is out.
