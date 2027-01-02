# Appearance diff

**Role.** Measure what geometry cannot see. Two jobs: find graphics drawn differently at the same position and size (an image swapped, an SVG fill, a canvas), and give every cause **ink** evidence, which says whether its change is visible in the pixels. Module `appearance-diff`, package [`internal/appearance`](https://github.com/GerMP21/Omnisnap/tree/main/internal/appearance), called from [`pipeline.Run`](https://github.com/GerMP21/Omnisnap/blob/main/internal/pipeline/diff.go).

## Inputs and outputs

- **In:** the screenshots of the two runs that were compared ([Layout diff](Layout-Diff), pairing), the matched trees, the deltas and the dynamic masks.
- **Out:** `appearance` causes (one per graphic drawn differently, with its SSIM in the note) and, per cause, an ink measurement against the page's noise floor.

## How it works

### Registration

Each element is cropped at **its own box in each engine's screenshot**: piecewise registration through the matched DOM boxes. A cascade of reflow therefore lines up: a paragraph pushed 40 px down in Firefox is compared with itself, not with what is 40 px below it in Chrome. Crops beyond the screenshot (pages taller than 16,000 px) are skipped. So is an element that a picture does not show whole: a joined screenshot is transparent where no screen was taken ([Drivers](Drivers)), and every reader of pixels asks [`photographed`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ink.go) first. Its geometry is still compared. Crops over 400,000 pixels are sampled every second pixel ([`ink.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ink.go)).

### Graphics drawn differently: SSIM

[`Detect`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/graphics.go) looks at every matched element whose tag is a graphic ([`Graphics`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ssim.go): `img`, `svg`, `canvas`, `video`, `picture`, `iframe`) or that the capture marks `bg` (a CSS background image: a `url()` or a gradient), visible on both sides, with **no geometric change** (that is layout-diff's business) and not masked as dynamic. It computes the SSIM of the two crops' luma with a ±3 px offset search, so a one-pixel registration error is not a drawn difference ([`Similarity`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ssim.go)). Below **0.90**, the element gets an `appearance` cause ([`ssim.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ssim.go)). A global SSIM is enough: the crops are single elements, not photographs.

For a graphics tag, `Detect` also says whether the two crops are **recoloured** ([`Recolored`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ink.go)): on the extent `InkEvidence` uses, the mean luma differs by at least 64 of 255 levels, and the ink masks agree at 0.9 or more, or the two crops have fewer than 8 ink pixels together (each flat against its own background). That is the same shape in another colour: a fill or filter one engine does not apply, an image swapped by engine-specific CSS. A lazy image's placeholder against the picture, or two different pictures, have different shapes. The pipeline passes the recoloured nodes to triage, which keeps them out of the media exception ([Triage](Triage), backlog B28).

A background image is compared without the text over it ([`SimilarityWithHoles`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ssim.go)): [`Holes`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/graphics.go) lists the element's own lines (strips across its box, one line-height tall, since the capture has each line's top but not its extent) and the boxes of visible descendants with own text or that are graphics themselves. The union of both sides' holes, relative to each element, is filled in both crops with the crop's background luma, the same histogram mode as the ink mask (`backgroundLuma`). Without it a heading over a hero image is compared through glyphs that every engine rasterizes differently. Captures from before the `bg` mark compare the graphics tags only, so golden results do not change.

### Displaced pictures

A page that moves after its geometry is read (a banner that opens) makes unchanged graphics below it look drawn differently. [`Displaced`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/displaced.go) looks for the graphic's drawing up to 250 px higher and lower, and asks the six nearest texts that layout says did not move. When at least three of them, and more than half, are displaced by the same amount, triage moves the cause to Info ([Triage](Triage), step 6). A background that is misplaced while the text around it is in place stays in Report ([`TestDisplaced`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/displaced_test.go), planted page `appearance-background-misplaced`). It runs only on graphics that would be in Report.

### Ink agreement: evidence

[`InkEvidence`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ink.go):

1. The **ink mask** of a crop is the pixels that differ from its background luma by more than 32. The background is the histogram mode in 4-level bins, so a border or an edge line cannot become the background (the spike's first version used the border median and counted a bordered card's whole interior as ink). The mask is dilated by one pixel in eight directions.
2. **Agreement** = (A's ink near B's ink + B's ink near A's ink) / (A's ink + B's ink).
3. A crop with less than 20 px of ink has nothing drawn: no evidence.

The **noise floor** is per page ([`inkFloor`](https://github.com/GerMP21/Omnisnap/blob/main/internal/pipeline/diff.go), [`NoiseFloor`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ink.go)): the 5th percentile of agreement over up to 120 unchanged, visible text or graphics elements of at least 200 px² that are neither masked nor changed, clamped to [0.5, 0.97]; 0.85 with fewer than 10 samples. A cause is **observable** when its agreement is below the floor. Fonts render slightly differently in every engine, so a fixed threshold would call every text element changed; the floor measures what "unchanged" looks like on this page.

Luma is computed with each product rounded on its own: Go may fuse `x*y+z` into one FMA instruction (it does on arm64), and the unrounded sums moved pixels across the mask threshold (18,109 ink pixels where the spike, in JavaScript, counted 18,082) ([`ink.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ink.go)).

## Failure handling

No screenshot of the compared run on either side: no appearance causes and no ink evidence. The other run's screenshot is never used in its place: the page may have had another height. A crop outside the screenshot, or a degenerate one, or one that was not photographed whole: that element is skipped.

## Tests

- [`ssim_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ssim_test.go): identical crops, a shifted crop (found by the offset search), different content, unrelated noise, a crop outside the screenshot.
- [`graphics_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/graphics_test.go): a painted-out difference is ignored, a different background is not, a plain `div` is never compared, a `bg` element is, and `Holes`.
- [`ink_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ink_test.go): identical, shifted by one pixel, missing, a bordered box, recoloured, beyond the screenshot, the noise floor, different box widths, and `TestRecolored` (one shape in two colours is recoloured; a small brightness shift, a picture against a placeholder and different marks are not).
- [`photographed_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/photographed_test.go): an element with a part that was not photographed is not judged by any reader, and its neighbours are judged as before.
- [`TestInkParityWithTheSpike`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ink_parity_test.go): the same agreement as the spike on golden crops, to the pixel.
- With browsers, [`test/e2e/appearance_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/appearance_test.go) on the planted appearance pages, the background-image swap and its control among them; with the probes, as a live run compares (so the four media swaps must be Report with mechanism `lh`); a control is also compared with WebKitGTK when `OMNISNAP_GOLDEN_WEBKIT=1`, and each target's SSIM, tier and mechanism are logged. `TestPlantedBeyondTheScreen` compares a page wider than the window: only the moved box is a cause.

## Where the code differs from the spec

- **No page-level DSSIM state alarm.** The spec computes a page-level DSSIM "only as a state alarm" for engines that rendered different page states. The code has no page-level DSSIM; the different-states warning comes from node counts and page heights ([Layout diff](Layout-Diff), warnings).

## Spec

[`specs/SPEC-appearance-diff.md`](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-appearance-diff.md).

## Source files

- [`internal/appearance/ink.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ink.go): ink: crops, masks, `InkEvidence` and `Recolored`
- [`internal/appearance/displaced.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/displaced.go): `Displaced`
- [`internal/appearance/ssim.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ssim.go): `Similarity`, `SimilarityWithHoles`
- [`internal/appearance/graphics.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/graphics.go): graphics whose pixels differ where geometry matched
