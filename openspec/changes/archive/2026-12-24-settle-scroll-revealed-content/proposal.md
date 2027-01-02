# Proposal

## Why

Many pages keep content hidden until the reader scrolls to it. To make it appear, `stabilize.js` scrolls through the page in steps before anything is measured. On a page with `scroll-behavior: smooth` those steps are animated, and each new one starts before the last has arrived, so the page may never pass over its lower parts. Their headings and cards stay hidden in that engine's capture. How far each engine gets differs, so Omnisnap reports content as missing in one browser when it is there in all of them.

In Chrome, 14 to 22 texts of sonobi.com stayed hidden in two of three captures, and 120 on akismet.com. With instant steps they were 0 and 7. Of the 109 development sites that could be read, 35 set smooth scrolling on the root element. This is cause 3 of backlog B49, whose guess (timers frozen too early) turned out not to be the main reason.

A second cause shows the same symptom. On sonobi.com Chrome's full-page screenshot leaves out two decorative images that the page reports as loaded and visible, because they were not decoded yet (`decoding="async"`, far from the viewport).

## What Changes

- **The settling scroll is instant**, in every engine: two lines of `assets/inject/stabilize.js`.
- **User-visible effect:** on pages with smooth scrolling, captures show content that was missing before, and false "missing" findings go away. The release notes say so.
- **Loaded images are decoded before the freeze**, for 3 s at most. It took about 40 ms on sonobi.com.

No other wait or timeout changes.

## Capabilities

### New Capabilities

- `capture-settling`: what the settling step guarantees about content that appears on scroll.

### Modified Capabilities

None.

## Impact

- **Needs the owner's approval:** `stabilize.js` is pinned by `assets/inject/SHA256SUMS`, and the ranking model and the precision results were measured with today's version.
- **Code:** `assets/inject/stabilize.js`, its copy in `spikes/layout-diff/inject/` (a test keeps the two equal) and `SHA256SUMS`.
- **Kept benchmark captures** can no longer be scored again.
- **Docs:** `specs/SPEC-capture.md` and the wiki's `Capture-Pipeline.md`.
- **Related:** `fix-joined-screenshots` fixes the same problem in the screenshot step.
