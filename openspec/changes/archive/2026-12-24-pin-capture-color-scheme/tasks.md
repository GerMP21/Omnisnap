# Tasks

## 1. Before changing the product

- [x] 1.1 Get the owner's approval for the three "ask first" points in the proposal (a preference in `prefs.go`, WebKit's launch environment, an optional schema property). Then measure WPE on a dark desktop with and without `GSETTINGS_BACKEND=memory`. Verify: the approval and the measured values are written on this line. **Done 2026-12-22:** the owner approved the three points. On a dark desktop WPE is light with and without the variable, so `wpe.go` is unchanged.
- [x] 1.2 Compare WebKitGTK captures of the planted pages with and without `GSETTINGS_BACKEND=memory` (design decision 3). Verify: geometry is identical and screenshots differ only by theme; record the result here, and stop for the owner if anything else moved. **Done 2026-12-22:** 52 planted pages, 0 differences in geometry and 0 in pixels.

## 2. The theme in each engine

- [x] 2.1 Blink: send `Emulation.setEmulatedMedia` in `internal/drivers/cdp/session.go`. Verify: a conformance scenario (`browsers` tag) on a page with a cross-origin iframe reports light in both documents, and still does after a redirect; the recorded CDP transcripts are updated. **Done 2026-12-22:** the theme scenario passes in Chrome, iframe included; `testdata/drivers/transcripts/cdp/setup.jsonl` updated.
- [x] 2.2 Firefox: add the preference to `internal/process/prefs.go`. Verify: `prefs_test.go`'s golden list has it, and the conformance scenario passes in Firefox. **Done 2026-12-22:** `prefs_test.go` and the theme scenario pass.
- [x] 2.3 WebKitGTK, and WPE if 1.1 showed that it works: add the variable to the environments in `webkit.go` and `wpe.go`. Verify: a unit test checks the environment; the conformance scenario passes on a dark desktop, and fails there without the variable. **Done 2026-12-22:** `TestWebKitEnvIgnoresTheDesktop`; on a dark desktop the scenario failed in WebKitGTK without the variable and passes with it.

## 3. Record and warn

- [x] 3.1 Add `colorScheme` to `schema/capture.schema.json` and `internal/schema/capture.go`, and fill it in `internal/capture/page.go` (design decision 4). Verify: schema tests pass with and without the property, and a capture of a local page records `light`. **Done 2026-12-22:** schema and capture tests pass; captures record `light`.
- [x] 3.2 Add the warning to `internal/layoutdiff/warnings.go`. Verify: unit tests give one warning for light against dark, and none for equal or missing values. **Done 2026-12-22:** unit tests in `internal/layoutdiff/align_test.go`.

## 4. Docs and checks

- [x] 4.1 Update `specs/SPEC-capture.md`, `SPEC-process.md`, `SPEC-drivers.md`, the wiki pages found with `grep -rl '<path>' docs/internals/`, and the release notes. Verify: `go test ./test/internals/` passes. **Done 2026-12-23.**
- [x] 4.2 Run `go vet ./...`, `go test ./...`, the conformance suite and the planted gates (`go test -tags e2e ./test/e2e/... -run Planted`). Verify: all pass, with no change in the planted gates' results. **Done 2026-12-23:** vet with every tag, unit, conformance (Chrome, Firefox, WebKitGTK, WPE), browser and end-to-end tests pass on the final tree.
- [x] 4.3 Capture the six sites named in the proposal in Chrome and WebKitGTK on a dark desktop, with the build before this change and the build after it. Verify: every capture after records `light`; Report causes per site, before and after, are written on this line. **Done 2026-12-22:** measured with the three changes of B49 together, one capture per build; all record `light`. Report causes in WebKitGTK: git-scm 9 to 1, nodejs 15 to 2, shodan 7 to 0, sharethis 24 to 5, dondominio 22 to 6. hatena has no valid figure before (its whole page was ignored as changing); 11 after.

## Workflow follow-up

- `bench reuse-check` refuses captures made before this change. Capture the benchmark sets again once, after the three changes of backlog B49, not after each.
