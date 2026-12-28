# Tasks

## 1. Before changing the product

- [x] 1.1 Try the two ways to set the screen (design decision 4), and English in a container without the `en_US.UTF-8` locale. Verify: the results are written in `design.md`; stop for the owner if a requirement cannot be met. Result: both work; without the locale (hidden with `LOCPATH`, not a container) the four engines still ask for English.
- [x] 1.2 Compare captures of the planted pages with and without the new pointer, screen and language in Chrome, Firefox and WebKitGTK. Verify: the pages whose geometry or picture changed are listed in `design.md`, with the reason for each. Result: no page changed because of this change.

## 2. The environment

- [x] 2.1 Report a mouse in Blink browsers, and in WebKitGTK when Weston can (design decisions 1 and 2). Verify: a conformance scenario (`browsers` tag) reads the four media features and checks that nothing is hovered, in Chrome, Edge, Brave, Firefox and WebKitGTK; unit tests cover a Weston with and without the option. Result: `TestConformanceEnvironment` passes in Chrome, Chromium, Edge, Brave, Firefox and WebKitGTK (Weston 15.0.1).
- [x] 2.2 Warn once when Weston cannot provide a pointer. Verify: a unit test with a fake `weston` checks the human output and the `warning` progress event, and that a second page adds none.
- [x] 2.3 Start every browser in English (design decision 3). Verify: the conformance scenario runs with `LANG=es_UY.UTF-8` and with `LANG=C.UTF-8`, and checks `navigator.languages`, `Intl` and the `Accept-Language` header in every engine, WPE included.
- [x] 2.4 Give every engine the 1920x1200 screen (design decision 4), Brave included unless `--brave-screen=false` (the owner's decision, 2026-12-28). Verify: the conformance scenario checks the screen and the viewport; a unit test checks the flag. Result: `TestConformanceEnvironment` and `TestBraveScreenFlag` pass.
- [x] 2.5 Update `specs/SPEC-process.md`, `specs/SPEC-branded.md`, the user documentation, the release notes (with the breaking change first) and the wiki pages Process-Management, Branded-Browsers and Testing-and-CI. Verify: `go test ./test/internals/` passes.

## 3. The user agent in frames

- [x] 3.1 Send the override to children of type `iframe` (design decision 5). Verify: `TestConformanceBlinkUserAgent` also reads `navigator.userAgent` inside a cross-site frame and a frame within it, and fails on the code before the change. The recorded CDP transcripts are updated. Result: with the old driver it fails in Brave, Chrome, Chromium and Edge.
- [x] 3.2 Update `specs/SPEC-drivers.md` and the wiki page Drivers. Verify: `go test ./test/internals/` passes.

## 4. Integration

- [x] 4.1 Compare a page with `pointer` and `hover` rules using the product. Verify: no cause in Firefox or WebKitGTK; the build before the change gives two. Result: `TestPlantedProductPages` finds no cause; the build before gives two in Firefox (the width of the link, and the text that only Firefox shows).
- [x] 4.2 Run `go vet ./...`, `go test ./...`, the conformance suite and the planted gates. Verify: all pass, with the planted results no worse; stop for the owner if a gate moves. Result, 2026-12-28, on the tree with all four changes: vet (plain, `browsers`, `e2e`) and the unit tests pass; the driver suite passes in every engine; planted gates 24/24, with 0 control leaks and 0 budget breaks. In the planted suite, one Chrome page load (`audit-control-tooltip`) timed out while the machine's load was over 20; repeated alone it passed 3 of 3, and 3 of 3 with the old drivers.
