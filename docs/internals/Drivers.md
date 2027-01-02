# Drivers

**Role.** One interface that capture uses for every engine, over three protocols spoken directly, with no proxy driver (no chromedriver, no geckodriver). Module `drivers`, package [`internal/drivers`](https://github.com/GerMP21/Omnisnap/tree/main/internal/drivers).

## The interface

[`drivers.Session`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/driver.go) is one page (tab) in a running browser:

| Method | Does |
|---|---|
| `Navigate` | loads a URL and waits for the load event |
| `WaitNetworkIdle` | returns once no request has been in flight for `idle`, or `ErrTimeout` after `limit` |
| `Evaluate` | runs an expression in the page, awaiting a Promise; the injected scripts return JSON strings |
| `AddPreloadScript` | runs a script before any page script on every navigation |
| `SetViewport` | sets the CSS viewport and returns the size actually obtained |
| `Screenshot` | a PNG of a clip in document coordinates |
| `FailedRequests` | the requests that failed since the last navigation, with the engine's error text (`net::ERR_BLOCKED_BY_CLIENT`…) |
| `Capabilities` | which optional features work; capture adapts to them |
| `Close` | closes the page |

A session may also implement [`ElementScreenshotter`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/driver.go): `ElementScreenshot` returns the same clip through element screenshots of `<html>`. Classic sessions have it. Capture uses it only to retake a screenshot that holds none of the page's text (backlog B17, [Capture pipeline](Capture-Pipeline)).

Typed errors ([`errors.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/errors.go)): `ErrTimeout`, `ErrNavigation`, `ErrScript` (carrying the page's own message), `ErrCrashed`, `ErrUnsupported`. Capture's failure policy is written against these: a timeout or navigation error on the baseline makes the page unreachable, and `ErrCrashed` triggers the retry in a fresh browser.

[`Capabilities`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/driver.go) are reported honestly per session:

| | CDP (Blink) | BiDi (Gecko) | Classic (WebKit) |
|---|---|---|---|
| `Preload` | yes | yes | no |
| `NetworkIdle` (and failed requests) | yes | yes, unless subscribing to network events fails when the session opens | no |
| `FullPageScreenshot` | yes (the session stitches it itself, see below) | yes, until a capture with `origin: document` is refused (some Firefox ESR builds); then no, and the session stitches | no: scroll and stitch |
| `NavigationErrors` | yes | yes | no, for WebKitGTK, WPE and Safari alike: WebKitGTK shows its own error page and the command succeeds (a driver error is still returned as `ErrNavigation`) |

## The three protocols

| Package | Engine | How |
|---|---|---|
| [`cdp`](https://github.com/GerMP21/Omnisnap/tree/main/internal/drivers/cdp) | Blink: Chrome, Chromium, Edge, Brave, Opera, Vivaldi | Chrome DevTools Protocol over WebSocket. Auto-attaches child targets (`Target.setAutoAttach`, flattened), so a cross-site iframe or worker is in the same ordered event stream and network idle covers it; without that a cross-site iframe kept the page from ever going idle. A child's setup calls are sent one after another without waiting for their answers, because a paused service worker answers only once it is resumed (backlog B58). The session dismisses the page's dialogs ([`answerDialogs`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/cdp/session.go)): an open one stopped the page and the other tabs of its process. A `beforeunload` dialog is accepted, or the tab would keep the old page. On Linux `SetViewport` also gives the page a 1920x1200 screen ([Process management](Process-Management)). Every session emulates the light theme (`Emulation.setEmulatedMedia`). It also sends the user agent the browser sends with a window, `Chrome/` instead of `HeadlessChrome/` ([`identity.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/cdp/identity.go), backlog B56): some sites answer the other one with a broken page. The override goes with the browser's own client hints, read once per browser in a tab on `chrome://version`, because an override alone removes them. `navigator.webdriver` stays true. A frame from another site is a target of its own and gets the override before it runs ([`targets.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/cdp/targets.go)). A shared worker still reads and sends `HeadlessChrome`. When the hints cannot be read nothing is overridden, and the result carries a warning. Full-page screenshots are stitched from viewport shots ([`screenshot.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/cdp/screenshot.go)): with `captureBeyondViewport` Chrome tells the page that its window is 1x1 px while it renders the image, and pages that build their content by window size took parts out (cloudx.ai). That single shot stays for a page wider than the viewport or a scale other than 1. |
| [`bidi`](https://github.com/GerMP21/Omnisnap/tree/main/internal/drivers/bidi) | Gecko: Firefox, Firefox ESR | WebDriver BiDi, which Firefox serves on `--remote-debugging-port` (its CDP is gone since Firefox 129). Preload with `script.addPreloadScript`; network events only when subscribed; screenshots with `origin: document`. Firefox ESR builds that answer "unsupported operation" fall back to scroll-and-stitch ([`screenshot.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/bidi/screenshot.go)). |
| [`classic`](https://github.com/GerMP21/Omnisnap/tree/main/internal/drivers/classic) | WebKit: WebKitGTK, WPE, Safari | WebDriver Classic: plain HTTP, no driver library. No network events and no preload, so capture uses fixed settle waits. The viewport is set through the window rect with a measure-and-correct loop, because window chrome varies and resizing is asynchronous ([`session.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/classic/session.go)). The driver has its own page-load and script timeouts (30 s and 60 s); a call with a later deadline raises them first, and the HTTP call lasts as long as the caller's deadline, or 2 minutes without one. The session dismisses dialogs itself ([`command`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/classic/session.go), `dismiss`): asked to do it, WebKitWebDriver answers a command that met a dialog with `null`, as if it had run. A script is numbered and its result kept in the page, so it runs once even when its command is sent again. Screenshots are viewport-only and stitched in Go. `ElementScreenshot` stitches `GET /element/{id}/screenshot` of `<html>` the same way: safaridriver's viewport screenshot captures the window, while its element screenshot is painted by the web process. On GitHub's macOS runner VMs, Safari 27.2's window drew no text but its element screenshots did (diagnosis run 46165615017). |

Two shared pieces:

- [`wsrpc`](https://github.com/GerMP21/Omnisnap/tree/main/internal/drivers/wsrpc): the WebSocket JSON-RPC transport under CDP and BiDi. One goroutine owns the reads; calls are matched to replies by id; events go to subscribers by route and method. Each protocol plugs in a codec for its message format.
- [`stitch.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/stitch.go): [`ScrollAndStitch`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/stitch.go) scrolls the page a viewport at a time, takes a shot of each, and stitches them in Go. The scrolls are instant whatever the page's `scroll-behavior`. The page's answer to them is undone before each shot (its `class`, `style` and `hidden` changes, recorded by a `MutationObserver`), so the frames show the page as its geometry was read, and fixed elements, looked for again on every frame, are hidden after the first one, without their transitions, so they appear once. The script that hides them waits two animation frames: without that, Safari's next frame still showed them. The rule that hides them is a constructed style sheet, and an inline style is put back through `style.cssText` when the attribute alone has no effect: a strict Content Security Policy blocks a `<style>` element and an inline style attribute, not these. Sticky elements are pinned at the place they were measured (`position: relative`, put back at the end): until 0.3.1 they were hidden as well, which lost every sticky element below the first screen. A row that is drawn stays: a later frame adds only the rows below it, and no more frames are taken when the page does not scroll any further, so a bottom bar on a page of a screen and a half stays where it was measured. What no frame covers is transparent, which means "no picture" to the comparison ([Appearance diff](Appearance-Diff)). Shadow roots are not observed, and elements the page adds or removes stay so. The spike did this in JavaScript and it made WebKit captures about 2.5× slower.

[`OnlyFragmentDiffers`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/fragment.go) says when a browser would only scroll instead of loading a page (the same address up to its `#`). `Navigate` then goes through `about:blank` first, in the three drivers.

## Failure handling

A closed connection (the browser died) turns every pending and later call into `ErrCrashed` ([`wsrpc/conn.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/wsrpc/conn.go)), and `Close` into a no-op; CDP also watches `Inspector.targetCrashed` for a crashed page. A call past its context deadline is `ErrTimeout`, and fails alone: the library closes the connection when a write's context ends, so writes carry their own 30 s limit instead of the call's. The setup of a child target ends when the target goes away.

## Tests

- **Unit tests on recorded transcripts.** [`replaytest`](https://github.com/GerMP21/Omnisnap/tree/main/internal/drivers/replaytest) replays JSONL transcripts from [`testdata/drivers/transcripts`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/drivers/transcripts) as a fake WebSocket endpoint for the CDP and BiDi drivers; Classic has its own replay test ([`replay_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/classic/replay_test.go)), including `TestElementScreenshotStitchesHTML` for the element-screenshot path; `TestLongerDeadlinesReachTheDriver` ([`timeouts_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/classic/timeouts_test.go)) checks the raised timeouts. No browser needed.
- **Dialogs and fragments on transcripts:** `TestDialogsAndFragments` (CDP), `TestDialogsAreDismissed`, `TestSessionsDismissDialogs` and `TestTheCallersDeadlineLimitsACall` (Classic); `TestFramesGetTheRegularUserAgent` (CDP).
- **More conformance scenarios** (`browsers` tag): [`conformance_pages_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/conformance_pages_test.go), dialogs during and after the load and before leaving, an address that differs in its fragment, and a page under `style-src 'self'` with style sheets of its own; [`conformance_environment_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/conformance_environment_test.go), the pointer, the language and the screen; [`conformance_pictures_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/conformance_pictures_test.go), what a joined picture leaves transparent; [`useragent_browsers_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/useragent_browsers_test.go), the user agent in the page, its frames and its worker.
- **The conformance suite** ([`TestConformance`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/conformance_test.go), `browsers` tag): the same scenarios against every engine family installed: the viewport is exactly 1280×800, pages and their cross-site frames see the light theme (not Safari), a service worker starts and serves the page (not checked in Safari), the full-page screenshot matches the page as measured when it answers scrolling or scrolls smoothly, `stabilize.js` scrolls past every section, `extract.js` gives the same geometry tree on a layout-neutral page, counts same-tag siblings as CSS does, splits classes on ASCII whitespace only (a non-breaking space stays inside its class, and the selector built from it selects the element), the scripts survive a page that overrides DOM methods, the full-page screenshot is `docW × docH`, element screenshots stitch a three-viewport page in place with its text painted (sessions with `ElementScreenshotter`), taking the screenshot does not resize the page, typed errors, and honest capabilities. [`TestConformanceBlinkUserAgent`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/useragent_browsers_test.go) (same tag) compares every Blink browser installed with itself left alone: only that word differs, in the page, a frame from another origin and a dedicated worker. [`TestConformancePictures`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/conformance_pictures_test.go) checks what the full-page picture keeps and leaves transparent. On macOS runner VMs Safari's window draws only some layers of a page (backlog B17), so in Safari the tests of content outside them use element screenshots, and those of fixed elements the window. Harnesses are named by family and protocol (`blink (cdp)`, `gecko (bidi)`, and the WebKit ones per OS). CI sets `OMNISNAP_EXPECT_ENGINES` per runner so a missing engine fails instead of skipping.

## Where the code differs from the spec

Nothing found: the interface, the typed errors and the per-protocol table in the spec match the code.

## Spec

[`specs/SPEC-drivers.md`](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-drivers.md).

## Source files

- [`internal/drivers/driver.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/driver.go): `Session` and `Capabilities`: the one interface capture uses
- [`internal/drivers/errors.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/errors.go): the typed errors capture's failure policy branches on
- [`internal/drivers/stitch.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/stitch.go): scroll-and-stitch full-page screenshots
- [`internal/drivers/fragment.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/fragment.go): `OnlyFragmentDiffers`
- [`internal/drivers/scale.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/scale.go): `ScalePNG`
- [`internal/drivers/wsrpc/conn.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/wsrpc/conn.go): the websocket transport CDP and BiDi share
- [`internal/drivers/cdp/conn.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/cdp/conn.go): CDP's message codec
- [`internal/drivers/cdp/session.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/cdp/session.go): the CDP session
- [`internal/drivers/cdp/identity.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/cdp/identity.go): the user agent and client hints a session sends
- [`internal/drivers/cdp/targets.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/cdp/targets.go): the child targets attached to a session
- [`internal/drivers/cdp/network.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/cdp/network.go): CDP network tracking
- [`internal/drivers/cdp/preload.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/cdp/preload.go): CDP preload scripts
- [`internal/drivers/cdp/screenshot.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/cdp/screenshot.go): CDP screenshots
- [`internal/drivers/bidi/conn.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/bidi/conn.go): BiDi's message codec
- [`internal/drivers/bidi/session.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/bidi/session.go): the BiDi session
- [`internal/drivers/bidi/network.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/bidi/network.go): BiDi network tracking
- [`internal/drivers/bidi/preload.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/bidi/preload.go): BiDi preload scripts
- [`internal/drivers/bidi/remote.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/bidi/remote.go): BiDi remote values to JSON
- [`internal/drivers/bidi/screenshot.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/bidi/screenshot.go): BiDi screenshots
- [`internal/drivers/classic/client.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/classic/client.go): the WebDriver Classic HTTP client
- [`internal/drivers/classic/session.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/classic/session.go): the Classic session
- [`internal/drivers/replaytest/replay.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/replaytest/replay.go): replays recorded transcripts for the unit tests
