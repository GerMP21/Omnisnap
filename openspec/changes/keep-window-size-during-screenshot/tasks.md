# Tasks

## 1. The fix

- [x] 1.1 Add a conformance page that notes changes of its window's size (`browsers` tag). Verify: it fails in Chrome on the code before. **Done 2026-12-23:** only Chrome failed.
- [x] 1.2 Join Chrome's image from window-sized ones (design decisions 1 and 2). Verify: the scenario passes in every engine. **Done 2026-12-23:** Chrome, Firefox, WebKitGTK and WPE. Turning page scripts off was tried first and dropped.
- [x] 1.3 Hide fixed boxes without a transition (design decision 3). Verify: a scenario fails before and passes after. **Done 2026-12-23:** it failed in Chrome, WebKitGTK and WPE, and passes in all.

## 2. Checks

- [x] 2.1 Capture cloudx.ai before and after. Verify: the elements after the image are the ones measured, and the Report causes of both builds are written on this line. **Done 2026-12-23:** before, 2,812 elements measured and 1,548 after the image, 18 Report causes; after, 2,812 and 2,812, 1 cause. One capture per build. protothema.gr no longer changes either (before, 216 elements more); its causes are not comparable, because its news changed between the two.
- [x] 2.2 Run `go vet` with every tag, `go test ./...`, the browser suites and the end-to-end gates. Verify: all pass. **Done 2026-12-23:** all pass on the final code. Safari was not run.

## 3. Docs

- [x] 3.1 Update `specs/SPEC-drivers.md`, the wiki's `Drivers.md`, the backlog and the release notes. Verify: `go test ./test/internals/` passes. **Done 2026-12-23.**
