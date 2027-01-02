# Tasks

## 1. Dialogs

- [x] 1.1 Dismiss dialogs in the CDP driver and set the prompt behaviour in the Classic one (design decision 1). Verify: a conformance scenario (`browsers` tag) with dialogs during load, 300 ms after it and before leaving, in Chrome, Firefox, WebKitGTK and WPE; it fails in Chrome and WebKitGTK on the code before the change. The recorded transcripts are updated. Result: `TestConformancePages` passes in Chrome, Firefox, WebKitGTK and WPE. With the old drivers its dialog scenario fails in Chrome, WebKitGTK and WPE, and passes in Firefox, which dismisses dialogs itself.
- [x] 1.2 Capture a page with an `alert` with the product. Verify: an `e2e` test finds a result in every engine and no `failed.json`. Result: `TestPlantedProductPages`.
- [x] 1.3 Update `specs/SPEC-drivers.md` and the wiki page Drivers. Verify: `go test ./test/internals/` passes.

## 2. Strict policies

- [x] 2.1 Use constructed style sheets in `stabilize.js`, `probes.js` and `stitch.go` (design decision 2). Verify: conformance scenarios under `style-src 'self'` for the scrollbar, the font probe and a fixed header, and one for a page with its own constructed sheets.
- [x] 2.2 Put inline styles back under a strict policy (design decision 3). Verify: a conformance scenario with a page that changes a height on scroll, in Chrome and WebKitGTK; the attribute's text is the original one afterwards.
- [x] 2.3 Use a constructed style sheet in `mutate.js`. Verify: a browser test injects a bug under a strict policy in Firefox and WebKitGTK, measures its effect, and finds the page as before after the revert. Result: `TestMutateStrictAndLatePages`, in Brave, Firefox and WebKitGTK.
- [x] 2.4 Compare the planted pages, and the mutants of 5 development sites, with the build before and after. Verify: the geometry of the clean pages is identical; the number of effective mutants before and after is on this line. Result: the geometry of the 55 planted pages is identical in the three engines; akismet.com, mapbox.com, hetzner.com, git-scm.com and nodejs.org with 4 mutants per engine have 25 effective mutants of 32 before and 25 after (akismet.com navigates away while it is captured and is excluded by both builds).
- [x] 2.5 Update `specs/SPEC-capture.md`, `specs/SPEC-ground-truth.md` and the wiki pages Capture-Pipeline and Ground-Truth-and-the-Model. Verify: `go test ./test/internals/` passes.

## 3. Loading

- [x] 3.1 Load through a blank page when only the fragment differs (design decision 4). Verify: a conformance scenario for the same address and for another route, in the four engines. Result: WebKitGTK and WPE reloaded the same address but not another route, so the Classic driver goes through the blank page as well.
- [x] 3.2 Let the caller's deadline limit a WebDriver call (design decision 5). Verify: a unit test with a slow fake server and a client limit shortened for the test.
- [x] 3.3 Update `specs/SPEC-drivers.md`, the wiki page Drivers and the release notes for the whole change. Verify: `go test ./test/internals/` passes.

## 4. Integration

- [x] 4.1 Run `go vet ./...`, `go test ./...`, the conformance suite and the planted gates. Verify: all pass, with the planted results no worse; stop for the owner if a gate moves. Result, 2026-12-28, on the tree with all four changes: vet (plain, `browsers`, `e2e`) and the unit tests pass; the driver suite passes in every engine; planted gates 24/24, with 0 control leaks and 0 budget breaks. In the planted suite, one Chrome page load (`audit-control-tooltip`) timed out while the machine's load was over 20; repeated alone it passed 3 of 3, and 3 of 3 with the old drivers.
