# Proposal

## Why

Backlog B28 (History ZANZIBAR-121): on a live `omnisnap run`, the four planted appearance bugs on media elements (`appearance-image-swap`, `appearance-svg-fill`, `appearance-canvas`, `appearance-filter`) land in **Info**. SPEC-triage §3's second exception demotes a cause whose only kind and consequence are `appearance`, on a media tag, when the `lh` probe removes it. An appearance cause has no geometry difference by construction (`appearance.Detect` skips an element whose geometry changed), so the probes compare nothing and the mechanism is always `lh`. The exception therefore demotes every appearance cause on a media element, real or not.

What the exception catches on the crawl is not what its rationale says either. Looking at the 500-page crawl's media appearance causes (2026-12-02), they are a lazy image's grey placeholder in one engine against the picture in the other, rotating or personalised pictures, and page overlays, not line-box struts around inline images: most of the elements are `display: block`. They differ in **shape**. The planted bugs, and the engine bugs they stand for (a fill or filter one engine does not apply, an image swapped by engine-specific CSS), draw the **same shape in another colour**.

The owner moved B28 into `v0.3.0-rc.2` on 2026-12-02, with B29 to B37.

## What Changes

- `appearance.Recolored`: two crops are recoloured when their ink agrees (≥ 0.9, or neither has ink against its own background) and their mean luminance differs by at least 64 of 255 levels. `Detect` sets it on each graphics-tag cause.
- The media exception keeps a recoloured cause in **Report**. Every other media appearance cause stays Info, as today.
- SPEC-triage §3 states the recoloured clause and replaces the strut rationale with what the crawl shows. The `lh` mechanism itself is unchanged (the model reads it as a feature; B31 retrains on the same features).
- `TestPlantedAppearanceBugs` runs with the probes, as a live run does, and logs each cause's tier and mechanism.
- Not changed: the schemas, the SSIM threshold, the model and its features.

Not **BREAKING**: no flag, schema, exit code or wrapper API changes. Some live media causes move from Info to Report (counted in design.md).

## Capabilities

### New Capabilities

- `triage-media-appearance`: when an appearance cause on a media element is Info and when it stays in Report.

### Modified Capabilities

None.

## Impact

- Code: `internal/appearance/ink.go`, `internal/appearance/graphics.go`, `internal/pipeline/diff.go`, `internal/triage/types.go`, `internal/triage/group.go`, `internal/triage/tier.go`.
- Tests: `internal/appearance/ink_test.go` (`TestRecolored`), `internal/triage/consequences_test.go` (`TestLineHeightOnMediaDemotion`), `test/e2e/appearance_test.go` (probes).
- Docs: `specs/SPEC-triage.md` §3, `specs/SPEC-appearance-diff.md`, the wiki's `Triage.md`, `Appearance-Diff.md` and `Ground-Truth-and-the-Model.md`, `tasks/backlog.md` (B28).
- Release: `v0.3.0-rc.2` (release-v0-3-0 task 3.12).
