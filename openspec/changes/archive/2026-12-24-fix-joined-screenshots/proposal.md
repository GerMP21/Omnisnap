# Proposal

## Why

WebKitGTK, WPE, Safari and some Firefox ESR builds can only photograph the visible part of a page. For them Omnisnap scrolls, takes a picture per screen and joins them (`ScrollAndStitch`). Two things that real pages do break the joined picture:

- **Smooth scrolling.** On a page with `scroll-behavior: smooth`, each scroll is animated and the picture is taken on the way. In WebKitGTK, pictures were up to about 2,650 px short of where they should be, which leaves white bands and missing footers. Of the 109 development sites that could be read, 35 set it on the root element.
- **Headers that become fixed after scrolling.** Omnisnap looks for fixed elements once, at the top of the page. A header that turns fixed later is painted again on every screen, and the content jumps when it leaves the flow: on larazon.es and protothema.gr, on 19 of 19 later screens.

An element's box then sits beside its pixels, and Omnisnap reports a difference that no browser made. This is cause 2 of backlog B49.

## What Changes

- **Omnisnap's scrolls are instant**, whatever the page's CSS says.
- **The page is held as it was when its geometry was read.** Class, style and `hidden` changes that the page makes in answer to Omnisnap's scrolling are undone before each picture.
- **Sticky elements further down the page are shown.** They were hidden from the second screen on.
- **Fixed elements are looked for before every picture**, so one that appears later is still hidden after the first screen.
- **User-visible effect:** screenshots from these engines, and the findings that come from them, change on such pages. The release notes say so.

Chrome and current Firefox take the whole page in one picture and are not affected.

## Capabilities

### New Capabilities

- `full-page-screenshots`: what a full-page screenshot must show in an engine that can only photograph its viewport.

### Modified Capabilities

None.

## Impact

- **Needs the owner's approval:** it changes what these engines' screenshots show. No pinned script, wait or timeout changes.
- **Code:** `internal/drivers/stitch.go`, its tests, and new pages for the conformance suite.
- **Kept benchmark captures** can no longer be scored again.
- **Docs:** `specs/SPEC-drivers.md` and the wiki's `Drivers.md`.
- **Related:** `settle-scroll-revealed-content` fixes the same smooth-scrolling problem in the settling step. Either can go first.
