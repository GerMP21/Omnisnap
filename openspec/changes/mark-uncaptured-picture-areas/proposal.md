# Proposal

## Why

The full-page picture of Chrome and WebKitGTK can lose what it had already photographed, and it shows white where nothing was photographed. The comparison takes that white for the page's own. Found on 2026-12-28 in the review of the capture path at `f3ee075`, before the last recapture of the benchmark:

- A fixed bar at the bottom of a page under two screens tall is painted over by the next screen. In 3 of the 241 sites of the kept mutation run a fixed element is lost this way.
- On a page that does not scroll, every screen is taken at the top, so the last one erases the fixed header. 5 pictures are blank below the first screen.
- WebKitGTK has no pixels past the window's right edge: 16 of 16 pages wider than the window are white there. 4 of the 823 Report causes of the benchmark's development half are "Drawn differently" past that edge, all in WebKitGTK.

## What Changes

- **A later screen no longer paints over an earlier one.** Each adds only the rows that are not in the picture yet.
- **Scrolling stops when the page does not move**, instead of photographing the same screen again.
- **A part of the page that was not photographed is transparent in the picture**, not white.
- **An element with a transparent part is not judged by its picture.** Its geometry is compared as before.
- **User-visible effect:** fixed bars show in the picture where the first screen showed them, some false "Drawn differently" causes go away, and the report's pictures have see-through areas where Omnisnap has no picture.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `full-page-screenshots`: what the joined picture keeps of each screen, and what it shows where there is no picture.
- `graphics-appearance-check`: elements without a complete picture are not compared by it.

## Impact

- **Changes what is measured.** The owner asked for the plan on 2026-12-28.
- **Code:** `internal/drivers/stitch.go`, `internal/appearance/`, `internal/capture/painted.go`. No new dependency and no schema change.
- **Every kept benchmark capture stops being reusable** (`bench/capture-paths.txt`), so this goes in before the recapture.
- **Docs:** `specs/SPEC-drivers.md`, `specs/SPEC-appearance-diff.md`, `specs/SPEC-capture.md`, and the wiki pages Drivers, Appearance-Diff, Triage and Capture-Pipeline.
