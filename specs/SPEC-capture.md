# Spec: capture

Module id: `capture` · Package: `internal/capture` · Depends on: `drivers`, `bundle-schema` (and `process`, `discovery` through them) · Milestone: M0 · Conventions: [CONVENTIONS.md](CONVENTIONS.md)

## Objective

For every page of a job and every engine, produce a **comparable** capture: the same viewport, the same fonts, the page settled to the same state, geometry and screenshot taken at the same moment, plus the causal probes, written to the bundle. Most of the spike's precision work was capture discipline; this module encodes it.

## Behaviour

### Per page, per engine, per run

1. **Normalize** (launch-time parts live in `process`): the page's viewport, 1280×800 at DPR 1 unless the job gives another (a job with several viewports captures every page at each, under its own slug, `SPEC-cli.md` Viewports; the browser is resized before each navigation, not relaunched) (WebKit: measure-and-correct loop). An engine that cannot be sized (WebKitGTK without a private display) is captured at the size it got: `meta.vw`/`meta.vh` record it, `meta.shotNote` says `viewport could only be sized to <W>x<H>`, and it is still compared, with the warning `layout viewport differs` when the layout widths differ (backlog B19, won't do). Pages see the light theme (`prefers-color-scheme: light`) in every engine that can be set, whatever the desktop says: Blink, Firefox and WebKitGTK are told so (`SPEC-process.md`, `SPEC-drivers.md`), WPE already does, and Safari cannot be told. `meta.colorScheme` records what the page saw, and a comparison of two captures that differ carries the warning `color schemes differ` (backlog B49). Blink browsers send their regular user agent, without `Headless` (`SPEC-drivers.md`, backlog B56); when that cannot be set, the result carries the warning `<engine> told the site that it is HeadlessChrome`. `meta.ua` records what the page saw. Then: root scrollbar and gutter hidden (`scrollbar-width: none` on the root), font parity verified once per run (`check-fonts`).
2. **Navigate**: `load` within 30 s; then network idle (500 ms quiet, max 8 s) where the driver supports it; Classic: fixed 1.5 s settle.
3. **Stabilize** (`stabilize.js`): hide the root scrollbar, `readyState`, `document.fonts.ready`, stepped scroll to trigger lazy content (jumping to the bottom misses middle content; each step is instant whatever the page's `scroll-behavior`, since a smooth one is cut short by the next and never reaches the lower parts, backlog B49), wait for images (5 s at most) and for the size of videos that are loading or say they are ready without one (15 s after the scroll at most, less after a slow scroll, never under 5 s; WebKitGTK can call a video ready many seconds before it knows its size), on a page with timers of its own wait until 5 s after the scroll and note what still changes later than 2.5 s after it (the capture marks those elements `mv`, backlog B50), finish or freeze animations, two animation frames, decode every loaded image (3 s at most; Chrome's screenshot can leave out one that is complete but not decoded), then **freeze JS timers** (the saved `requestAnimationFrame` is kept for later settling).
4. **Extract** (`extract.js`): geometry tree (format in `SPEC-bundle-schema.md`). Classes are split as HTML splits them, on ASCII whitespace only, so a non-breaking space inside a class stays part of that class (`SPEC-layout-diff.md` §8); own text and names are still normalized on any whitespace.
5. **Screenshot**: full page, max 2560×16000 px. Then the **painted check**: a visible text box (own text, not hidden, at least 4×4 px, wholly inside the screenshot and in a part of it that was photographed) has ink when its pixels span more than 24 levels in some color channel; a capture with at least 10 visible text boxes, fewer than 10% of them inked, is unpainted. When the driver can take element screenshots (WebDriver Classic), the screenshot is taken again through element screenshots of `<html>` and checked again; a painted retake is kept, and `meta.shotNote` says how it was taken. Otherwise the capture fails ("the browser painted none of the page's text"), before the re-measure and the probes. Decided by the owner, 2026-11-27 (backlog B17: Safari 27.2 on a macOS runner image laid pages out and painted nothing); the retake 2026-11-28 (ZANZIBAR-67: on GitHub's macOS runner VMs Safari's window drew no text while its element screenshots did).
6. **Re-measure** after the screenshot (`meta.post`): if height or node count changed, the result carries a warning (the page changed between geometry and screenshot).
7. **Probes** (`probes.js`): re-extract under `lh` (whole-pixel line-height), `font` (one font), `controls` (neutral form controls), `all`; gzip to `<engine>-<run>.probes.json.gz`. Skippable (`probes: false`).
8. **Write** atomically (temp file + rename).

### Runs, lanes and timing

- **Two runs** per engine (`runs: 2`): run b reveals dynamic content (`layout-diff` masks it and pairs the best-matching runs).
- **Interleaving**: run a of every engine, then run b, so a live page can't drift between engines. When a job has more engines than the live-browser cap (`--max-browsers`, default 3; `SPEC-process.md`, Resources), engines run in consecutive groups and the interleaving holds within each group: every page goes through the first group's engines, then through the next group's.
- **Lanes**: CDP/BiDi engines in one lane (sequential), WebKit/Classic in a parallel lane. Wall time is the slower lane, not the sum: the spike measured WebKit at 51 s median per capture vs 20–24 s for Chrome/Firefox on top-site homepages. With the working headless lane WebKit is faster than the spike's numbers, so on a loaded machine the CDP+BiDi lane can set the wall time; the capture cost test `TestLaneWallTime` (`cost_browsers_test.go`, `browsers` tag) prints both lanes and the combined run when `OMNISNAP_COST=1` is set. The variable is a switch of the cost tests (that one and `TestPlantedDiskBudget`), not of the binary.
- **Failure policy** (live pages only; planted pages are always fully captured):
  - baseline run a fails with a timeout or network error → the other engines skip run a, run b is skipped, the page is marked `unreachable` (`failed.json`);
  - baseline run a has < 50 elements and its title, trimmed, is empty or contains a challenge or error title (bot wall: case-insensitive substrings in `internal/capture/policy.go`, each seen on the 500-site crawl: `just a moment`, `attention required`, `access denied`, `forbidden`, `403`, `429`, `too many requests`, `503`, `service unavailable`, `captcha`, `are you a robot`, `confirm you are human`, `client challenge`, `request could not be satisfied`, `has been blocked`, `temporarily unavailable`) → `unreachable`, and `failed.json` names the element count and the title. A small page under any other title is compared, and each of its results carries the warning `small page: N elements on the baseline`. A wall whose title the list misses is compared too; adding a title is a fix. With `--allow-small-pages` (a planted or test page is small by design) neither applies, only the timeout/navigation rules. Since `v0.3.0-rc.1`; earlier releases rejected every page under 50 elements (backlog B7, row 7);
  - an engine that failed run a skips its run b (a capture that fails the painted check is a failed run like any other: it lists as `capture failed` and counts toward exit 3);
  - a page whose navigation or any request fails with `ERR_NETWORK_CHANGED` (the machine's network changed: Chrome aborts what is in flight) is loaded again, at most three loads in all; the last one counts;
  - a browser or page crash (any page, live or planted): the engine's browser is relaunched and the run retried once. A second crash, or a browser that does not start again, takes the engine out of the job with one message naming the crash (a progress `engine` event with status `failed`); its later captures are recorded as skipped (`<engine>-<run>.error.txt`, so each result names the crash, `--resume` counts them as attempted and `--retry-failed` takes them again), and the other engines go on. A lost baseline does not make a page unreachable (the crash is the browser's, not the page's). Decided by the owner, 2026-11-19 (Task 89).
- **Resume**: a page counts as done when every engine was attempted to the end (run b captured or failed); `--resume` skips done pages and pages marked unreachable. `--retry-failed` takes again the failed captures of a page and the later runs their failure skipped (a crash-lost engine's captures included), as well as unreachable pages; finished captures are kept.

### Fonts

`omnisnap check-fonts` (and a pre-flight inside every job): each engine resolves the generic families to the same fonts; a mismatch is a job warning naming the fonts. Missing-glyph detection: a page using a script with no installed font gets a warning (spike lesson 2: CJK boxes differ per engine).

## Commands

```
go test ./internal/capture/...                         # unit: policy, resume, lane scheduling, atomic writes (fake drivers)
go test -tags browsers ./internal/capture/...          # real engines on the planted suite
go run ./cmd/omnisnap run <job.json> --allow-small-pages   # manual: a job listing the served planted pages
```

## Project structure

`internal/capture/{capture.go, crash.go, evidence.go, fonts.go, lanes.go, page.go, painted.go, policy.go, probes.go, resume.go, write.go}`; `assets/inject/{stabilize,extract,probes}.js`. The unit tests drive a scripted session (`fakeSession` in `fake_test.go`) instead of a browser; the `browsers` tests capture the planted pages (`testdata/planted/`, served over HTTP).

## Code style

Per conventions. The pipeline steps are plain functions over a `drivers.Session`; the lane scheduler is separate and tested with fake sessions that record call order and timing.

## Testing strategy

- **Unit (fake sessions):** interleaving order; lanes overlap; failure policy (each branch, the crash retry and the lost engine: `internal/capture/crash_test.go`, `internal/cli/crash_test.go`); resume decisions; atomic writes (no partial files after a crash simulated mid-write).
- **Integration (`browsers`):** the planted suite (31 pages) in Chrome, Firefox, WebKitGTK (and WPE when installed). Probes cost < 1.5 s median (`TestProbeCost`); the disk budget is measured with `OMNISNAP_COST=1` (`TestPlantedDiskBudget`).
- **Determinism:** run a vs run b of every static planted page produce identical geometry (0 boxes differ by > 0.1 px).
- **Golden:** geometry of the planted suite equals the spike's captures within 0.1 px per box (same injected scripts, same normalization). Inline elements' vertical metrics use the layout-diff's own 2 px tolerance, because an inline line box measures the font's ascent and descent (see `testdata/golden/README.md` "Tolerances").

## Boundaries

- **Always:** add styles to a page as constructed style sheets, which work under any Content Security Policy, and remove only those; never turn the page's policy off (`capture-through-dialogs-and-csp`); apply the same normalization to every engine; record what could not be normalized as a warning.
- **Ask first:** changing an injected script, a wait, a timeout, the viewport, or the failure policy (all change what is measured).
- **Never:** compare captures taken with different normalization; leave a half-written capture file.

## Success criteria

1. Planted suite, Chrome + Firefox + WebKitGTK, 2 runs: 0 failed captures; run a and run b identical on static pages.
2. Every engine that can be sized reports exactly the job's viewport in CSS px (1280×800 by default) (`meta.vw`, `meta.vh`); one that cannot records the size it got, with the `shotNote`, and is compared with the `layout viewport differs` warning.
3. Geometry matches the spike captures within 0.1 px per box (golden).
4. Wall time on the planted suite ≤ 1.2 × the WebKit lane alone (lanes work).
5. On a 100-site live crawl: no capture exceeds 120 s; unreachable pages cost ≤ 35 s each; `--resume` after a kill recaptures nothing already done.

## Open questions

- Clock control (fake timers before page scripts): possible on CDP/BiDi, impossible on Classic (PRD 1.2.0 #7). Deferred; how much do dynamic pages hurt in report mode first?
- A/B variants (Stripe served a random variant per session): seed cookies/storage per job? Deferred until report-mode data shows how often states diverge.
- ~~Should the CLI treat small pages (under 50 elements) as bot walls, or only when requests were blocked or the title matches a challenge page?~~ (`docs/status-2026-11-19.md`) Answered 2026-11-30 (backlog B7, change settle-public-surface-questions): now, by title: under 50 elements and an empty or challenge title (the failure policy above); any other small page is compared with a `small page` warning.
- ~~Viewports beyond 1280×800 (mobile widths) in v1, or one viewport only? Proposed: `viewport` is configurable, the default stays 1280×800.~~ Answered 2026-11-30 (backlog B7, change settle-public-surface-questions): now: several viewports per job (`viewports`, or `--viewport` repeated), each (page, viewport) its own slug, `<slug>--<w>x<h>`; the default stays one viewport, 1280×800.
