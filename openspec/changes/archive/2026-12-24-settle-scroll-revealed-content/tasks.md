# Tasks

## 1. The fix

- [x] 1.1 Get the owner's approval to change `stabilize.js`. Then add a conformance page (`browsers` tag) with smooth scrolling and at least ten sections revealed by an `IntersectionObserver`. Verify: on today's script at least one engine leaves a section hidden; if none does, make the page taller until it fails, and record what it took. **Done 2026-12-22:** the owner approved it. On the old script the scenario failed in the four engines; Chrome left 24 of 30 sections hidden.
- [x] 1.2 Pass `behavior: 'instant'` in both scrolls of `assets/inject/stabilize.js`, copy the file to `spikes/layout-diff/inject/` and update `SHA256SUMS`. Verify: the scenario passes in Chrome, Firefox and WebKitGTK, the scroll position is 0 afterwards, and `go test ./assets/inject/` passes. **Done 2026-12-22:** the scenario passes in Chrome, Firefox, WebKitGTK and WPE, at the top of the page; `go test ./assets/inject/` passes.
- [x] 1.3 Decode loaded images before the freeze (design decision 4). Verify: Chrome draws both images of sonobi.com in three captures out of three, and `go test ./assets/inject/` passes. **Done 2026-12-23:** in three captures of two runs each, Chrome drew both images in 6 of 6 runs, and in 0 of 6 with the build before this step. Report causes against Firefox: 5, 4 and 5 before, 2, 2 and 2 after. Settling took no longer (5.9 to 6.2 s, against 6.0 to 6.8 s); on island.io, with about 40 pending images, 8.2 and 8.7 s against 6.9 and 8.0 s.
- [x] 1.4 Wait for the size of loading videos (design decision 5). Verify: the scenario fails with the script before and passes with the one after, in every engine that plays VP8 **Done 2026-12-23:** Chrome and Firefox failed before; all four engines pass after. On hostinger.com the videos can still arrive after the 5 s limit in WebKitGTK (one of two captures); the capture then records that the page changed.

## 2. Checks

- [x] 2.1 Run `go vet ./...`, `go test ./...`, the conformance suite and the end-to-end gates (`go test -tags e2e ./test/e2e/...`). Verify: all pass, with no change in the planted gates' results. **Done 2026-12-23:** vet with every tag, unit, conformance (Chrome, Firefox, WebKitGTK, WPE), browser and end-to-end tests pass on the final tree.
- [x] 2.2 Capture sonobi.com, akismet.com, acronis.com, cloudx.ai and four more development sites with smooth scrolling in Chrome and Firefox, three times each, with the build before this change and the build after it. Verify: hidden texts and Report causes per site, before and after, are written on this line; no site has more content missing than before. No picture is committed. **Done 2026-12-23** (old build to new, with the other B49 changes; Report causes against Firefox in three rounds, and hidden texts in Chrome): akismet 61, 62, 60 to 2, 1, 4, hidden texts 46-51 to 11, as in Firefox; gandi 6, 6, 6 to 1, 1, 1; cloudx 18, 18, 18 to 17, 17, 16; eskimi 3, 3, 3 to 3, 3, 3; colorado 10, 13, 10 to 7, 10, 10; ucsd 5, 1, 3 to 7, 1, 4; acronis 14, 17, 14 to 1 in the one round where Chrome finished (a lost connection and a network change stopped the others); sonobi 29 to 4 in one round (see 1.3). Hidden texts never went up in the captures that finished.

## 3. Docs

- [x] 3.1 Update `specs/SPEC-capture.md` (the settling step), the wiki pages that describe `stabilize.js`, and the release notes. Verify: `go test ./test/internals/` passes. **Done 2026-12-23.**

## Workflow follow-up

- `bench reuse-check` refuses captures made before this change. Capture the benchmark sets again once, after the three changes of backlog B49, not after each.
