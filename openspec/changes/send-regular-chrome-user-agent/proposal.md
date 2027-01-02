# Proposal

## Why

Chrome started without a window puts `HeadlessChrome` in its user agent, and some sites answer that with another page. douban.com refuses its stylesheets (HTTP 418) and xfinity.com leaves parts of the page unbuilt; with `Chrome` in its place both load as they do for a visitor. Chrome is the baseline, so every other engine is then blamed for differences that are not theirs: these two sites give 179 of the 985 Report causes on the benchmark's development half (backlog B56).

Firefox and WebKitGTK already send the user agent they send with a window.

## What Changes

- **Chrome, Chromium, Edge and Brave send the user agent they send with a window:** `Chrome/` in place of `HeadlessChrome/`. Nothing else in it changes, and neither do the client hints, which already name the regular browser.
- **Automation is not hidden.** `navigator.webdriver` stays `true`. The change is for seeing the page a visitor sees, not for getting past bot checks, and a page that asks for a challenge is still reported as such.
- **User-visible effect:** results change on sites that treat headless browsers differently, and a site's logs no longer show `HeadlessChrome`. The release notes say so.

## Capabilities

### New Capabilities

- `chrome-user-agent`: how Blink browsers identify themselves to the pages they capture.

### Modified Capabilities

None.

## Impact

- **Changes what is measured.** The owner asked for the plan with this included on 2026-12-28.
- **Code:** `internal/drivers/cdp/`. No new dependency.
- **Every kept benchmark capture stops being reusable** (`bench/capture-paths.txt` covers the path). The sets have to be captured, scored and labelled again.
- **Docs:** `specs/SPEC-drivers.md`, `specs/SPEC-capture.md`, `specs/SPEC-branded.md`, and the wiki pages that describe these files.
