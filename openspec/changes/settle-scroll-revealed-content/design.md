# Design

## Context

`stabilize.js` scrolls in steps of 80% of the viewport, waiting two frames and 60 ms on each, returns to the top, waits up to 5 s for images, finishes animations and freezes timers.

Measured on 2026-12-22, counting texts that are still hidden after settling:

| Site | Smooth scrolling | Chrome today | Chrome, instant steps |
|---|---|---|---|
| sonobi.com | yes | 22, 14 and 0 in three captures | 0 in three captures |
| akismet.com | yes | 120 | 7 |
| acronis.com | yes | 63 | 63 |
| cloudx.ai | no | 210 | 161 |

Counts include menus that are meant to be hidden, so 0 is not the target everywhere. On acronis.com, Firefox also leaves 63.

Full-page screenshots with instant steps, compared by eye between Chrome and Firefox: akismet.com and acronis.com show the same content, apart from the slide a carousel is on. cloudx.ai still lacks one illustration in Chrome that Firefox shows.

**Is the freeze too early?** On 26 development sites, with instant steps, the hidden texts were counted for 3 s after the image wait. Nothing changed after the first count on 20 of them. On the other 6 the last change came between 0.3 and 1.8 s, and the number of hidden texts fell by 5 at most.

## Goals / Non-Goals

**Goals:**
- The settling scroll passes over every part of the page, in every engine.

**Non-Goals:**
- Making scripted illustrations reach the same frame in every engine. That needs clock control, which `SPEC-capture.md` defers.
- Showing content that only appears on a click or hover.

## Decisions

### 1. Pass `behavior: 'instant'` to both scrolls

It overrides the page's CSS for that call only and leaves the page's styles alone. Steps then arrive before the 60 ms wait, as the script always assumed.

*Alternative:* add `scroll-behavior: auto !important` to the style the script already injects. It would stay in the page during the measurement and appear in computed styles.

### 2. No extra wait before the freeze

A 1.5 s wait would be paid on every page and every run, and the measurement above shows little for it: at most 5 texts, on 6 of 26 sites.

### 3. Leave cloudx.ai as a known case

It sets no smooth scrolling, its count varies between captures (69 to 210), and a slower scroll or a longer wait lowered it without a clear cause. One site does not justify a new wait.

### 4. Decode loaded images before the freeze

On sonobi.com, `complete`, `naturalWidth`, visibility and opacity were all right for both images, and Chrome's screenshot still left out at least one of them in 4 of 4 captures. Calling `decode()` on them first drew both in 4 of 4, in 28 to 45 ms. The step covers every image that has loaded, ignores the ones that refuse, and gives up after 3 s.

*Alternatives:* a second screenshot, or another scroll through the page, cost more; the trials of both were not valid (the page loaded badly), so they are not ruled out.

A local page with lazy `decoding="async"` images did not reproduce it, so only the live site checks this step.

### 5. Wait for the size of loading videos

A video without its size is 150 px tall, or as tall as its poster, and takes its real height when the size arrives. On hostinger.com three videos grew from 260 to 390 px while WebKitGTK's screenshot was being joined, so the picture has a jump. Omnisnap waits while a video has no width and is loading (`networkState` 2) or says it is ready (`readyState` above 0). WebKitGTK says so up to 18 s before it knows the size (hostinger.com, on a busy machine), so `readyState` alone is not enough. The limit is 15 s after the scroll; after a slow scroll it shrinks, down to 5 s, to stay inside the 60 s script timeout. The wait ends as soon as every size is known. A video that has not started loading is not waited for. A `<video>` that only has sound never gets a size and costs the whole limit. **Still open (2026-12-23):** with the new limit, on a busy machine, 4 of 4 WebKitGTK captures of hostinger.com finished, but in 3 of them the page was still 109 to 260 px short when it was measured and reached its height afterwards. None of the Report causes left was a shift.

## Risks / Trade-offs

- [Captures no longer match those the ranking model was trained on] → Only pages with smooth scrolling change. Task 2.1 runs the planted gates and golden checks, whose pages do not use it.
- [The evidence is a few captures per site, on live pages] → Task 2.2 captures each site three times before and after.
