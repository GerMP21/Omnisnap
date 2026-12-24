# Design

## Context

`stabilize.js` scrolls the page, waits for images, finishes animations and freezes the page's timers. `DynamicMask` compares an engine's two runs and masks what differs. Many sites already spend about 5 s of the settling step waiting for images.

## Goals / Non-Goals

**Goals:** ignore what moves by itself, whether or not two runs caught it at different moments.

**Non-Goals:** adverts and lists that change between visits, and demos that end right after the scroll (cloudx.ai): nothing moves when Omnisnap looks.

## Decisions

1. **Watch with a `MutationObserver`** from the end of the scroll, on the attributes that change the drawing (`class`, `style`, `src` and similar), text and rendered children. Alternative tried on 2026-12-23: run b waits 4 s more, so that the two runs differ. It went from 222 to 156 causes over three rounds, but one round gained nothing, because the carousel can be on the same slide again.
2. **Only changes later than 2.5 s count.** Content revealed by the scroll has ended by then. On 14 recorded sites, everything still changing after 2.5 s was a carousel, a logo strip, a rotating text or an animated button.
3. **Watch until 5 s after the scroll, and only if the page has created timers.** The image wait counts, so most real sites pay nothing. A timer's id says whether the page created one.
4. **`html`, `body` and elements covering half of the page or more are never marked.** A class changing on a wrapper does not make its content moving.
5. **Either run's mark masks the element**, together with the comparison of runs, which stays.

## Risks / Trade-offs

- [A real difference inside a carousel is not reported] → it was already ignored whenever the two runs differed. The ignored regions are shaded in the viewer.
- [A slider slower than 5 s is not seen] → the comparison of the two runs may still catch it.
