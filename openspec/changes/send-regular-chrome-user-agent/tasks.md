# Tasks

## 1. Before changing the product

- [x] 1.1 Try the override on shared and service workers, through the targets the driver already follows. Verify: the result is written in `design.md`, and the exception in the specification is kept or removed accordingly. **Done 2026-12-28:** the exception stays.
- [x] 1.2 Compare Chrome captures of the planted pages with and without the override. Verify: geometry and pictures are identical; stop for the owner if anything moved. **Done 2026-12-28:** 52 pages of `testdata/planted/` in Chrome 158, one capture each: every tree and every picture is identical; only the user agent in the metadata (and the timings) differs.

## 2. The user agent

- [x] 2.1 Read the hints once per browser and send the override in `cdp.NewSession` (design decisions 1 to 3). Verify: a conformance scenario (`browsers` tag) checks, on a local server, the user agent of the first request, a cross-origin iframe and a dedicated worker, the hints against those of a browser without the override, and `navigator.webdriver`; it passes in Chrome, Edge and Brave. The recorded CDP transcripts are updated. **Done 2026-12-28:** `TestConformanceBlinkUserAgent` passes in Chrome, Chromium, Edge and Brave.
- [x] 2.2 Keep the headless user agent and warn when the hints cannot be read (design decision 4). Verify: a unit test with a fake browser that gives none. **Done 2026-12-28:** `TestWithoutHintsTheUserAgentIsLeftAlone`, `TestAHeadlessUserAgentIsAWarning`.
- [x] 2.3 Update the three specs of the proposal, the wiki pages found with `grep -rl '<path>' docs/internals/`, and the release notes. The user documentation says what Chrome sends and that automation is not hidden. Verify: `go test ./test/internals/` passes.

## 3. Integration

- [x] 3.1 Capture douban.com and xfinity.com in the three engines with the build before and after. Verify: Chrome's page height is within 1% of Firefox's on both; Report causes before and after are on this line. **Done 2026-12-28:** douban.com: Chrome's page 15,651 px before and 5,957 after, Firefox 5,966, WebKitGTK 5,956; Report causes 53 to 0 in Firefox and 53 to 2 in WebKitGTK. xfinity.com/national (the benchmark's address): Chrome and Firefox 5,833 px, 2 Report causes in Firefox; WebKitGTK ran out of time loading it, and had 5,833 px on the home page an hour before. Before the change Chrome got "Access Denied" on xfinity.com. The site still refused one of two Chrome captures of its home page afterwards: it does not go by the user agent only.
- [x] 3.2 Run `go vet ./...`, `go test ./...`, the conformance suite and the planted gates. Verify: all pass, with the same planted results. **Done 2026-12-28.**

## Workflow follow-up

- Capture the benchmark sets again once, after this change, `use-compared-run-evidence` and `demote-differences-in-content` are all in, not after each. Then score and label them.
- Point backlog B56 at the result when this is archived.
