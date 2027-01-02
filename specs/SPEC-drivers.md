# Spec: drivers

Module id: `drivers` · Packages: `internal/drivers` (interface), `internal/drivers/{cdp,bidi,classic}` · Depends on: `process` · Milestone: M0 · Conventions: [CONVENTIONS.md](CONVENTIONS.md)

## Objective

Speak each engine family's automation protocol directly, with no intermediate proxy (PRD Feature 2), behind one small interface that `capture` uses identically for every engine:

- **CDP** for Blink (Chrome, Chromium, Edge, Brave, Opera, Vivaldi);
- **WebDriver BiDi** for Gecko (Firefox; its CDP is disabled since v129);
- **WebDriver Classic** for WebKit (Safari via `safaridriver`, WebKitGTK via `WebKitWebDriver`).

## Tech stack

`github.com/coder/websocket` for CDP and BiDi; `net/http` for Classic; `image/png` for decoding and stitching; no protocol code generation (hand-written subset).

## Interface

```go
type Session interface {
	Navigate(ctx context.Context, url string) error                  // waits for "load"
	WaitNetworkIdle(ctx context.Context, idle, limit time.Duration) error // ErrUnsupported on Classic
	Evaluate(ctx context.Context, expr string) (string, error)        // expr may return a Promise; result is a string (scripts return JSON strings)
	AddPreloadScript(ctx context.Context, src string) error           // ErrUnsupported on Classic
	SetViewport(ctx context.Context, w, h int, dpr float64) (Viewport, error) // returns the size actually obtained
	Screenshot(ctx context.Context, clip Rect) ([]byte, error)        // full-page PNG of clip, document coordinates
	FailedRequests() []FailedRequest                                  // url, error text (e.g. ERR_BLOCKED_BY_CLIENT)
	Capabilities() Capabilities                                       // preload, networkIdle, fullPageScreenshot, ...
	Close(ctx context.Context) error
}
```

Typed errors: `ErrTimeout`, `ErrNavigation`, `ErrScript` (with the page's message), `ErrCrashed`, `ErrUnsupported`.

### Per protocol

| Need | CDP | BiDi | Classic |
|---|---|---|---|
| Navigate + load | `Page.navigate` + `Page.loadEventFired` | `browsingContext.navigate` `wait: complete` | `POST /url` (pageLoad timeout 30 s, or the call's own deadline when it is later) |
| The same address up to its `#fragment` | `about:blank` first: the browser would only scroll, with no load event | `about:blank` first | `about:blank` first |
| JavaScript dialogs | `Page.javascriptDialogOpening`, subscribed before `Page.enable`; `Page.handleJavaScriptDialog` with `accept: false`, or `true` for `beforeunload` | Firefox dismisses them itself | `unhandledPromptBehavior: ignore`, and the session sends `POST /alert/dismiss` and repeats the command that met the dialog |
| Evaluate (await promise) | `Runtime.evaluate` `awaitPromise` | `script.evaluate` `awaitPromise` | `POST /execute/async` with a `Promise.resolve(expr).then(done)` wrapper (works whether or not the driver awaits sync results). The result comes inside a list, because a dialog ends the command with `null`; the evaluation is kept in the page under a number, so repeating the command does not run it twice |
| Preload script | `Page.addScriptToEvaluateOnNewDocument` | `script.addPreloadScript` | unsupported (so no network-quiet signal: PRD 1.1.0) |
| Network idle / failures | `Network.*` events, `loadingFailed.blockedReason` | `network.beforeRequestSent` / `network.fetchError` | unsupported; fixed settle waits in `capture` |
| Child targets (cross-site iframes, workers) | `Target.setAutoAttach` (flatten, `waitForDebuggerOnStart`), then `Network.enable` and `Runtime.runIfWaitingForDebugger` per child, sent in that order without waiting for the answers (a paused service worker answers only once it is resumed, backlog B58) and ended when the child goes away; one ordered event stream for the page and its children (added 2026-11-17: without it a cross-site iframe keeps the page from ever going idle) | network events cover every browsing context | unsupported |
| Viewport | `Emulation.setDeviceMetricsOverride`, with a 1920x1200 screen on Linux (`SPEC-process.md`) | `browsingContext.setViewport` | window rect, measure-and-correct loop (window chrome varies, resize is async) |
| Full-page screenshot | scroll-and-stitch viewport shots, as for Classic: `captureBeyondViewport` tells the page that its window is 1x1 px (backlog B53). It stays, with a clip, for a page wider than the viewport or a scale other than 1 | `browsingContext.captureScreenshot` `origin: document` + clip | scroll-and-stitch viewport shots: instant scrolls, the page's answer to them undone before each frame, sticky elements pinned where they were measured, fixed ones hidden after the first frame, with two animation frames for the page to be drawn without them |
| User agent | the browser's own without the word `Headless` (`Emulation.setUserAgentOverride` with its own client hints, per session and in every frame from another site); `navigator.webdriver` is not touched | the browser's own | the browser's own |
| Light theme | `Emulation.setEmulatedMedia` per session | a launch preference (`SPEC-process.md`) | launch environment on WebKitGTK; none on Safari |
| Timeouts | per call | per call | `POST /timeouts` script 60 s, pageLoad 30 s, raised for a call with a later deadline; the HTTP call ends with the caller's deadline, or after 2 min when there is none |

While a page is scrolled for its screenshot, changes it makes to `class`, `style` and `hidden` attributes are put back before each frame, and elements that are fixed by then are looked for again, so the screenshot shows the page as its geometry was read (backlog B49). Limits: changes inside shadow roots are not seen, and elements the page adds, removes or moves stay so.

Stitching happens in Go (fast PNG decode/encode), unlike the spike's pure-JS PNG library, which made WebKit captures about 2.5× slower than the other engines.

A joined picture keeps what each screen showed: a row that is drawn stays, and a later screen adds only the rows below it, so a fixed element stands where it was measured. When the page does not scroll any further, no more screens are taken. The parts that no screen covers (past the window's right edge, below the last screen) are **transparent**, and the rest is opaque: readers of the picture take a transparent pixel as "not photographed" (`SPEC-appearance-diff.md`).

Dialogs are dismissed because that is what a visitor who closes them gets: `confirm` answers `false` and `prompt` answers `null`. When WebKitWebDriver is asked to dismiss them itself, a command that meets an open dialog answers as if it had run, and it has not (WebKitGTK and WPE 2.54, 2026-12-28).

What a driver adds to a page while it takes a screenshot is a constructed style sheet (`document.adoptedStyleSheets`), which a strict Content Security Policy does not block, as it blocks a `<style>` element. The policy itself stays in force.

## Commands

```
go test ./internal/drivers/...                       # unit: message encoding, stitching, error mapping (recorded transcripts)
go test -tags browsers ./internal/drivers/...        # conformance suite against real engines + local test server
```

## Project structure

`internal/drivers/{driver.go, errors.go, scale.go, stitch.go}` (`scale.go` scales a device-pixel screenshot to CSS px), `internal/drivers/cdp/`, `internal/drivers/bidi/`, `internal/drivers/classic/`, `internal/drivers/wsrpc/` (the websocket transport CDP and BiDi share), `internal/drivers/replaytest/` (test-only: replays a transcript as a fake websocket endpoint); `testdata/drivers/transcripts/` recorded protocol exchanges. The conformance pages are served by `conformanceServer` in `conformance_test.go`, so there is no `testdata/drivers/pages/`.

## Code style

Per conventions. One goroutine owns each websocket's reads; requests are matched by id; every call has a context deadline. No retries inside drivers (policy lives in `capture`).

## Testing strategy

- **Unit:** replay recorded transcripts (CDP, BiDi, Classic) for each method, including error replies and timeouts.
- **Conformance (`browsers`):** the same suite runs against every available engine with a local test server:
  - `Evaluate` returns identical JSON for the same expression (an `extract.js` run on a fixed page gives the same tree in all three families);
  - a full-page screenshot of a 5,000 px page has exactly `docW × docH` pixels and matches a reference within 1% pixel difference per engine;
  - failed requests include a blocked request in Brave with a warmed profile (`ERR_BLOCKED_BY_CLIENT`);
  - viewport is exactly 1280×800 CSS px after `SetViewport` in every engine (WebKit via the correction loop inside a private display; WPE via `--size` at launch, since its driver reports `setWindowRect: false`). WebKitGTK without a private display may get a smaller window: the capture records the size it got and a `shotNote`, and it is still compared (`SPEC-capture.md` §1; backlog B19, won't do, 2026-11-29);
  - Classic engines report `NavigationErrors: false` (the driver accepts the URL and renders its own error page) and CDP/BiDi `true`; the conformance suite branches on it;
  - each typed error surfaces from a page built to trigger it.

## Boundaries

- **Always:** report capabilities honestly (`capture` adapts to them); surface the page's own error text in `ErrScript`.
- **Ask first:** using a protocol feature outside the table (each is maintenance across three protocols).
- **Never:** route through a proxy driver (chromedriver, geckodriver) where the protocol is reachable directly; swallow errors.

## Success criteria

1. The conformance suite passes on: Chrome, Edge, Firefox (all OSes), WebKitGTK (Linux), Safari (macOS runner).
2. WebKit full-page capture of a 10,000 px page completes in ≤ 2× the Chrome time on the same machine (spike: about 2.5× slower with JS stitching).
3. Zero goroutine leaks after `Close`, checked in house by counting goroutines before and after `Close`: `TestNoGoroutineLeak` in `cdp/session_test.go` and `bidi/session_test.go`, and `TestConformance` in `conformance_test.go`, once every engine it ran is closed. `goleak` was never approved; using it would be a new dependency, asked first (CONVENTIONS, "Dependencies").
4. The planted suite captured through these drivers yields the same geometry as the spike's captures (golden comparison, ≤ 0.1 px per box).

## Open questions

- BiDi screenshot `origin: document` support in the Firefox ESR in use: confirm; fallback is scroll-and-stitch as for Classic.
- **Safari on a hosted macOS runner (2026-11-19): it works.** The smoke test ran green in 1 min 10 s on `macos-latest` (macOS 26.7.2 build 25G332, image macos-26-arm64 20261102.0473.1): `safaridriver --enable` needs no password on the runner, and the timings were newSession 11 893 ms, navigate 2 722 ms, execute 421 ms, screenshot 1 135 ms, driverReady 833 ms, deleteSession 11 ms, total 17 021 ms. What it proves is that Safari runs unattended with a passwordless safaridriver and that a session, a navigation, an evaluation and a screenshot all work; it did not prove our driver's conformance on Safari. That is closed too: `internal/drivers/classic` drives safaridriver, and `conformance_webkit_darwin_test.go` runs on `macos-latest` in `ci.yml` (`OMNISNAP_EXPECT_ENGINES=blink,gecko,safari`).
- Should Blink use BiDi too (via its CDP-backed BiDi), to reduce protocols to two? Proposed: no; CDP is richer and stable.
