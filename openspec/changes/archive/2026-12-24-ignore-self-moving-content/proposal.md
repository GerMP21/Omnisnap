# Proposal

## Why

Carousels, rotating texts and animated demos are at another moment in each browser's capture, so Omnisnap reports differences that no browser made (backlog B50). They were about 72 of the 187 Report causes left on 30 real sites after the other capture fixes. Omnisnap ignores what differs between an engine's two runs, but a carousel is often on the same slide in both.

There is also an opposite error. When the changed element is `body` or `html`, the whole page is ignored and the result says there are no differences. It happened on grafana.com and hatena.

## What Changes

- **While a page settles, Omnisnap watches which elements still change more than 2.5 s after its scroll ended.** They move by themselves, and the comparison ignores them with everything inside them.
- **A change in `html` or `body` no longer hides the whole page.** Only that element is ignored.
- **User-visible effect:** fewer false differences, and real differences inside a carousel are not reported. A page that uses timers and settled quickly takes up to about 5 s more per capture. A page without timers takes no longer.

## Capabilities

### New Capabilities

- `dynamic-content`: which parts of a page are left out of a comparison because they change by themselves.

### Modified Capabilities

None.

## Impact

- **Waits and injected scripts:** the settling step gets longer, and the capture gains one optional node flag, `mv`. The owner chose this option on 2026-12-23.
- **Code:** `assets/inject/stabilize.js`, `assets/inject/extract.js`, `internal/schema/capture.go`, `schema/capture.schema.json`, `internal/layoutdiff/masks.go`, `internal/pipeline/diff.go`.
- **Docs:** `specs/SPEC-capture.md`, `specs/SPEC-layout-diff.md`, `specs/SPEC-bundle-schema.md`, and the wiki's `Capture-Pipeline.md`, `Layout-Diff.md`, `Data-Contracts.md`.
- **Kept benchmark captures** can no longer be scored again.
