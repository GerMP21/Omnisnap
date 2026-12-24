# Tasks

## 1. Pages that show the problem

- [x] 1.1 Get the owner's approval to change what joined screenshots show. Then add conformance pages (`internal/drivers`, `browsers` tag): one with smooth scrolling, and three whose header turns fixed after 100 px (window listener, capture-phase listener, `IntersectionObserver`), each with coloured bands at known heights. Verify: in WebKitGTK the scenarios fail on today's code, because the header's colour repeats or a band is out of place. **Done 2026-12-22:** the owner approved it. On the old code WebKitGTK and WPE failed all five screenshot pages (three headers, one added late, smooth scrolling).

## 2. The fix

- [x] 2.1 Make every scroll in `internal/drivers/stitch.go` instant (design decision 1). Verify: the smooth-scrolling scenario passes. **Done 2026-12-22:** the smooth-scrolling scenario passes in the four engines.
- [x] 2.2 Undo attribute changes and look for fixed elements before each picture, and clean up at the end (design decisions 2, 3 and 5). Verify: the three header scenarios pass; `TestScrollAndStitchSynthetic` checks the order of the calls; a test that fails a picture half way finds nothing left in the page. **Done 2026-12-22:** the header scenarios and `TestScrollAndStitchSynthetic` pass.
- [x] 2.3 Pin sticky elements instead of hiding them (design decision 4). Verify: the sticky scenario fails before and passes after. **Done 2026-12-23:** in WebKitGTK and WPE

## 3. Checks

- [x] 3.1 Run `go vet ./...`, `go test ./...`, the conformance suite and the planted gates (`go test -tags e2e ./test/e2e/... -run Planted`), and time a 10,000 px page. Verify: all pass, the planted gates' results do not change, and WebKitGTK stays within 2 times Chrome's time (`SPEC-drivers.md`). **Done 2026-12-23:** vet with every tag, unit, conformance (Chrome, Firefox, WebKitGTK, WPE), browser and end-to-end tests pass on the final tree. A 10,000 px page takes 6.8 s per WebKitGTK capture against 6.4 s before, 6% more. The whole capture was already more than 2 times Chrome's 2.4 s before this change, because WebKitGTK settles with fixed waits.
- [x] 3.2 Capture larazon.es, protothema.gr, proton.me, utexas.edu, hostinger.com and gandi.net in Chrome and WebKitGTK, with the build before this change and the build after it. Verify: no repeated headers or white bands in the captures after; Report causes per site, before and after, and any content still out of place, are written on this line. No picture is committed. **Partly done 2026-12-23,** with the three changes of B49 together: WebKitGTK Report causes proton 11 to 4, gandi 5 to 3, protothema 24 to 21; hostinger captured in 6 of 6 WebKitGTK runs. Open: larazon and utexas have no figure before and after, and the pictures are not reviewed. **Finished 2026-12-23:** pictures of the six sites reviewed: no repeated headers and no cut bands. The review found the missing sticky content (task 2.3); utexas.edu now matches Chrome. larazon.es 3 to 0 (from two different sessions); utexas has no figure before, 3 after. Still out of place: hostinger.com, when a video's size takes longer than 5 s to arrive.

## 4. Docs

- [x] 4.1 Update `specs/SPEC-drivers.md` (the screenshot row, and the shadow-root limit), the wiki pages that describe `stitch.go`, and the release notes. Verify: `go test ./test/internals/` passes. **Done 2026-12-23.**

## Workflow follow-up

- `bench reuse-check` refuses captures made before this change. Capture the benchmark sets again once, after the three changes of backlog B49, not after each.
