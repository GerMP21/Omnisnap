# Proposal

## Why

While Chrome renders an image taller than its window, it tells the page that the window is 1x1 px, and then restores it (backlog B53). A page that builds its content by window size answers as it would on a tiny phone. cloudx.ai takes its demos out: about 1,300 of 3,300 elements disappear between the measurement and the image. The other browsers do not do this, so Omnisnap reports the missing parts as browser differences. Chrome is the baseline, so they are reported against every other engine.

## What Changes

- **Chrome's full-page image is taken one screen at a time and joined**, as it already is in WebKitGTK, WPE and Safari. The page's window keeps its size.
- **A fixed box that fades is no longer repeated in joined images.** A cookie notice whose buttons have a CSS transition showed them again on the second screen, in every engine whose image is joined.
- **User-visible effect:** Chrome's image shows the page that was measured. Every Chrome image of a page taller than its window is now made another way.

## Capabilities

### New Capabilities

- `full-page-image-in-chrome`: what a page may notice while Chrome's full-page image is taken.

### Modified Capabilities

None.

## Impact

- **Code:** `internal/drivers/cdp/screenshot.go` and `internal/drivers/stitch.go`. Every Blink browser uses them.
- **Docs:** `specs/SPEC-drivers.md`, the wiki's `Drivers.md`, and the release notes.
- **Kept benchmark captures** can no longer be scored again. They already had to be taken again.
