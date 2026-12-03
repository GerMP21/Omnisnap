# Viewer

**Role.** `report.html`: one self-contained file that shows the results, works offline from `file://`, and loads nothing from the network. Module `viewer`, package [`internal/viewer`](https://github.com/GerMP21/Omnisnap/tree/main/internal/viewer).

## Inputs and outputs

- **In:** a [`Summary`](https://github.com/GerMP21/Omnisnap/blob/main/internal/schema/summary.go), and the screenshots, referenced by their relative paths in the bundle (never inlined: bundles reach hundreds of MB).
- **Out:** `<bundle>/report.html`, written atomically ([`Write`](https://github.com/GerMP21/Omnisnap/blob/main/internal/viewer/viewer.go)). `omnisnap report <bundle>` re-renders it from `summary.json`.

## How it works

[`Render`](https://github.com/GerMP21/Omnisnap/blob/main/internal/viewer/viewer.go) fills [`template.html`](https://github.com/GerMP21/Omnisnap/blob/main/internal/viewer/template.html) with three embedded files: [`style.css`](https://github.com/GerMP21/Omnisnap/blob/main/internal/viewer/style.css), the summary as a JSON **data island**, and [`app.js`](https://github.com/GerMP21/Omnisnap/blob/main/internal/viewer/app.js). `encoding/json` escapes `<`, `>` and `&`, so no page text can close the script tag, and `app.js` inserts every string as a text node, never through `innerHTML`; links are only made from `http(s)` URLs, so a page URL can never become a `javascript:` link. There is no framework: plain ES2020. Elements are built with its `h` helper, which skips `null` children; the native `append` does not (it would print `null`), so nothing that can be `null` is passed to it directly.

What `app.js` draws:

- **The viewport** next to the page URL, in a result's line and a merged page group's header, when the result has one (a job with several viewports; `viewportText`).
- **The summary table:** one row per result: page, engines, host (a column in every bundle), status, Report and Info counts, match rate and warnings.
- **Per result:** two panes, baseline and engine, with **synced proportional scrolling** (a programmatic scroll marks its pane, so the partner does not echo it back); a box on each screenshot where the cause has one (not numbered; the cause's title is its tooltip, and other instances get no box: backlog B37); clicking a cause or its box highlights it and scrolls both panes to the box's centre.
- **The causes:** Report first, then Info collapsed in a `<details>`; per cause the title, when it has more than one instance an "N instances" list (up to 50 selectors; when it lists fewer than the count, up to 50, a note says that elements inside one shadow tree are named by their host), consequence chips, selector, delta, the KB explanation and fix, the evidence as chips (mechanism, consensus, perception as a number, ink as a percentage, each intent relation; SPEC-viewer's verified fix and noise floor are not in the summary, backlog B37), and the score.
- **Dynamic regions** shaded on both panes; warnings above the panes; the design-intent list; the DOM-audit findings of both captures.
- **Merged bundles:** a host selector that filters the table and the results; its choice is kept in `localStorage` as `omnisnap-host-filter` and applied when the page opens, except when the URL's `#rN` names a result, so those anchors keep working.
- **Theme:** the stored choice, or `prefers-color-scheme` when the page opens (a later change of the system theme is not followed until a reload); the toggle switches light and dark and stores the choice as `omnisnap-theme`.
- **Keyboard:** `j` and `k` go to the next or previous visible result, Home and End to the first or last, and the URL takes its `#rN`; the keys are ignored only in a text field (backlog B36). Enter or Space on a cause or its box selects it.

## Tests

- [`viewer_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/viewer/viewer_test.go): the data island is escaped, XSS markers render as text, the report is self-contained (no external URL), no inline event handlers, audit findings rendered, a 50-page report's size and speed, a merged report's host selector and groups, a result's viewport in the data (`TestViewportReachesTheReport`; in Chrome, `TestRenderInChrome` checks the line).
- [`render_browsers_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/viewer/render_browsers_test.go) (`browsers` tag), in Chrome: the report renders with no stray text over the screenshots or under the summary, a cause with three elements and one selector shows the shared-selector note, clicking a cause scrolls both panes, the host filter works, a 50-page report stays fast. Fixtures in [`testdata/viewer`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/viewer).

## Where the code differs from the spec

- **The viewer does not read `findings.json`.** `SPEC-bundle-schema.md` says the per-page `findings.json` holds the full evidence "which the viewer reads". The viewer renders only the summary's data island, with the compact evidence; `findings.json` is written for other consumers and is not loaded (a page opened from `file://` could not fetch it anyway).
- **Boxes and evidence** (backlog B37). The spec asks for numbered boxes on both screenshots for every cause and its other instances, and for the mechanism's verified fix and ink against the noise floor in the evidence. The viewer draws one unnumbered box per side where the cause has one, none for other instances, and evidence chips without a verified fix or noise floor, which the summary does not carry.

## Spec

[`specs/SPEC-viewer.md`](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-viewer.md).

## Source files

- [`internal/viewer/viewer.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/viewer/viewer.go): `Render` and `Write`
