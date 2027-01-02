# Spec: appearance-diff

Module id: `appearance-diff` · Package: `internal/appearance` · Depends on: `layout-diff` · Milestone: M1 · Conventions: [CONVENTIONS.md](CONVENTIONS.md)

## Objective

Catch what geometry can't see (an image, SVG, canvas or video drawn differently in the same box) and measure whether a geometric difference is **visible**, without the rasterization noise that made whole-page pixel diffs useless (round 1: bug-free controls failed DSSIM 0.02 because Skia and Firefox rasterize the same glyphs differently).

Two outputs:

1. **Appearance-only causes** for graphics elements whose geometry matched but whose pixels differ beyond the noise.
2. **Ink evidence** for every geometric cause: is the change visible on screen? (feeds `triage`).

## Behaviour

### Registration

Each element is cropped at **its own box in each engine's screenshot** (piecewise registration through the matched DOM boxes), so reflow cascades line up. The screenshots are those of the two runs that were compared (`SPEC-layout-diff.md`, pairing), never another run's. Crops beyond the screenshot (pages taller than 16,000 px) are skipped.

An element is compared only when both pictures show all of it. A joined screenshot is transparent where no screen was taken (`SPEC-drivers.md`); an element that reaches there gets no appearance cause, no ink evidence and no displacement. Its geometry is compared as always.

### Graphics SSIM (appearance-only causes)

- Elements: `img`, `svg`, `canvas`, `video`, `picture`, `iframe`, and elements with a background image, matched, with equal geometry (no layout cause), not dynamic (masked). A background image is what the capture marks `bg`: a computed `background-image` with a `url()` image or a gradient function (`linear-`, `radial-`, `conic-gradient()` and their `repeating-` forms; owner, 2026-11-29). Captures without the mark compare the graphics tags only.
- **Paint-out.** Before a background image's crops are compared, the text over it is painted out in both crops with the crop's background luma (the histogram mode, as for the ink mask): the element's own lines, as strips across its box, and the boxes of its visible descendants that have own text or are graphics compared on their own. The union of both sides' holes is painted in both. Glyphs over an image would otherwise be compared, and every engine rasterizes them differently (round 1).
- SSIM on the luma of both crops with a ±3 px offset search; report an appearance-only cause when the best SSIM < 0.90 (initial value; the spike's crops were clean on stable pages, threshold to be confirmed on the planted appearance pages).
- **Recoloured.** A graphics-tag cause also says whether its crops are recoloured: on the shared extent the ink uses, the mean luminance differs by ≥ 64 of 255 levels, and the ink masks agree at ≥ 0.9 or the two crops have fewer than 8 ink pixels together (each flat against its own background). It is the same shape drawn in another colour; triage keeps such a media cause in Report (`SPEC-triage.md` §3, backlog B28). It is not set for a background image.
- Page-level DSSIM is computed only as a **state alarm** ("engines rendered different page states"), never as a finding.

### Ink agreement (evidence)

- Ink mask = pixels that differ from the crop's background luma (histogram mode, 4-level bins) by > 32, dilated by 1 px. A crop border or edge line can't become the background (the spike's first version, which used the border median, counted a bordered card's whole interior as ink).
- Agreement = (A ink near B ink + B ink near A ink) / (A ink + B ink).
- **Per-page noise floor**: 5th percentile of agreement over up to 120 unchanged visible text/media elements (ink ≥ 20 px); clamped to [0.5, 0.97]; default 0.85 with < 10 samples.
- A cause's ink evidence: `{agreement, ink, floor, observable: agreement < floor}`; `null` when nothing is drawn (ink < 20) or when a picture does not show the whole element.

## Commands

```
go test ./internal/appearance/...                         # unit on fixture PNGs
go test -tags e2e ./test/e2e/... -run Appearance          # planted appearance pages
```

### Displaced pictures

A page can move between the reading of its geometry and its screenshot. A graphic drawn differently is then looked for up to 250 px higher and lower in the baseline's picture. It is **displaced** when its drawing correlates at 0.90 or more more than 3 px away, and at least three, and more than half, of the six nearest unchanged texts are displaced by the same amount (within 3 px). Triage moves such a cause to Info (`SPEC-triage.md` § 3). A graphic misplaced on its own stays in Report. The numbers are the SSIM threshold and search radius of this module and pages displaced on purpose in the tests, not the benchmark's labels (backlog B57).

## Project structure

`internal/appearance/{graphics.go, ink.go, ssim.go, displaced.go}`, with the noise floor (`NoiseFloor`) in `ink.go`; planted pages `testdata/planted/appearance-*.html` with their answers in `appearance-expectations.json`, among them `appearance-background-swap` (a background image swapped in Firefox) and `appearance-control-background` (a heading over a background image, and a gradient panel), and `appearance-background-misplaced` (a background 10 px too low in Firefox, with the text around it in place: Report); `appearance-beyond-the-screen` (wider than the window, `TestPlantedBeyondTheScreen`) has a test of its own instead of an answer.

## Code style

Per conventions. Image work on `image.Gray` buffers; no per-pixel allocation; crops larger than 400k px sampled every 2nd pixel (spike behaviour).

## Testing strategy

- **Unit:** every reader of pixels leaves an element alone when a picture lacks a part of it; ink agreement of identical, shifted-by-1 px, recoloured and missing crops; background detection on bordered boxes; noise floor on synthetic samples. Painting out: two crops that differ only inside a painted-out box compare as equal, different background bitmaps do not, and an element with neither a graphics tag nor `bg` is never compared.
- **Parity:** ink agreement within 0.01 of the spike (`lib/ink.mjs`) on the round-5 planted captures.
- **Planted appearance pages (new):** an image swapped, an SVG fill changed, a canvas drawn differently, a CSS filter applied, each in Firefox only (`.ff` rule); plus 2 controls with images, SVG and canvas.

## Boundaries

- **Always:** compare registered crops only; keep page-level pixel metrics out of findings.
- **Ask first:** changing the SSIM threshold, ink threshold, dilation or noise-floor percentile.
- **Never:** report a whole-page pixel diff across engines.

## Success criteria

1. Each planted appearance bug is reported as an appearance-only cause at the right element.
2. 0 appearance-only causes on all control pages in every engine.
3. Ink parity with the spike within 0.01.
4. ≤ 300 ms per page pair for ink + SSIM on a typical page (≤ 200 graphics elements).

## Open questions

- Video and canvas content that animates: always masked as dynamic, or compared after the timer freeze?
- ~~Background images: include in v1 or limit to replaced elements first?~~ Answered 2026-11-29 (owner, align-specs-with-code): included, gradients too, with the text over them painted out. Measured on `appearance-control-background`: the gradient panel scored SSIM 0.9999 Chrome vs Firefox and vs WebKitGTK, the heading over the image 0.9998 and 1.0000.
