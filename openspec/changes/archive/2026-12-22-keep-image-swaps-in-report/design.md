# Design

## Context

- `appearance.Detect` gives an `appearance` cause to a matched graphic (`img`, `svg`, `canvas`, `video`, `picture`, `iframe`, or a `bg` element) whose geometry did not change and whose crops' SSIM is under 0.90.
- `evidence.Mechanism` compares geometry deltas under each probe. An appearance cause has none, so the first probe, `lh`, already "removes" it.
- `lineHeightOnMedia` (`internal/triage/tier.go`) demotes a cause whose only kind and consequence are `appearance`, on a media tag, with mechanism `lh`. On the 457-site crawl (2026-11-19) that took the rules from 13.4 to 3.8 Report causes per clean page.
- On a live run the four planted media pages give Info; `TestPlantedAppearanceBugs` did not see it because it ran without probes, so no mechanism was set.

## Goals / Non-Goals

**Goals:** the planted media swaps are Report on a live run; the crawl's media appearance causes stay Info, within a measured margin.

**Non-goals:** changing the mechanism (the model reads it as a feature, and B31 retrains on the same features), the SSIM threshold, or the non-media rules.

## Decisions

1. **Separate by shape, not by mechanism or display.** Measured on the crawl (2026-12-02, Chrome against Firefox):
   - The display does not separate: most of the demoted media elements are `display: block` or flex items, not inline images with a strut.
   - Run-to-run stability does not either: about half are the same in both of an engine's runs and still differ between engines (a lazy image is a placeholder in every Firefox run).
   - The image URL (`u`) does not: most have the same `src` on both sides.
   - Looking at the crops: a grey placeholder against a picture, two different pictures, a page overlay. Their shapes differ. The planted bugs keep the shape and change the colour.
2. **The recoloured test.** Two crops on the shared extent `InkEvidence` uses: the mean luminance differs by ≥ 64 levels, and the ink masks agree at ≥ 0.9, or the two crops together have fewer than 8 ink pixels (each flat against its own background). 64 is under the planted pages' shifts (blue to yellow is about 93, the inverted filter about 235) and over a white page against a light grey placeholder (about 30). 0.9 is the agreement of a shape drawn in place (`InkEvidence` gives a one-pixel shift 1.0 with its dilation).
3. **Carried as a set of A uids.** `Graphic.Recolored` comes out of `Detect` for graphics tags only (a `bg` element is not a media tag, and the rule does not read it there). The pipeline collects the uids into `triage.Options.Recolored`, and `tierOf` skips the media exception for them. No schema field: the summary does not show it.
4. **The e2e test runs with probes.** It reads each engine's `probes.json.gz`, as a live run's comparison does, so the test fails where B28 failed.

## Risks / Trade-offs

- [A recolouring by the page, not the engine, is promoted] → measured (task 2.3): 70 of 4,413 crawl media causes, on 24 of 457 pages, +0.15 Report causes per clean page. Most are icons under a semi-transparent overlay, or a fade caught mid-way, in one engine. A follow-up could also compare a ring around the box and skip a cause whose surroundings shift the same way; not done here.
- [A swap to a different shape (a different picture by engine-specific CSS) stays Info] → accepted: on a live page that is indistinguishable from personalised content by pixels.

## Migration Plan

Nothing to migrate. Rollback: drop the `Recolored` condition in `tierOf`.

## Open Questions

None.
