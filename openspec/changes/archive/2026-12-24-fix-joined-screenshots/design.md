# Design

## Context

`ScrollAndStitch` (`internal/drivers/stitch.go`) runs after `stabilize.js` and `extract.js`. It tags fixed and sticky elements once, then for each screen calls `scrollTo(0, y)`, waits two frames, reads `scrollY` and takes a picture; tagged elements are hidden from the second screen on. The page's timers and `requestAnimationFrame` are already frozen, but scroll handlers and `IntersectionObserver` callbacks still run.

Measured on 2026-12-22 in WebKitGTK:

- **Smooth scrolling.** With `scrollTo({behavior: 'instant'})`, no picture was short on utexas.edu, proton.me, ucsd.edu or hostinger.com. With today's call, 8 of proton.me's 13 pictures were.
- **Late fixed headers**, on local pages where the header turns fixed after 100 px:

| How the page does it | Today | Blocking scroll events | Undoing the change |
|---|---|---|---|
| `scroll` listener on `window` | repeated on 6 of 6 later screens | fixed | fixed |
| the same, in the capture phase | repeated | **not fixed** | fixed |
| `IntersectionObserver` | repeated | **not fixed** | fixed |

- **A prototype of this design**, with real screenshots: the header appears once on all three local pages, and on a smooth-scrolling one. On larazon.es and protothema.gr the repeated headers are gone, and proton.me is complete down to its footer.
- **How common late headers are:** of 33 development sites measured in Chrome, one had a late fixed element and two others had content that moved while scrolling. They are rarer than smooth scrolling, but they spoil the whole page.

## Goals / Non-Goals

**Goals:**
- An element's pixels are where its recorded box says, all the way down the page.
- A header appears once.

**Non-Goals:**
- Pages that insert, remove or move elements while scrolling.
- Changing how Chrome or Firefox take their screenshots.

## Decisions

### 1. Instant scrolls

Every `scrollTo` in `stitch.go` passes `behavior: 'instant'`, which overrides the page's CSS.

*Alternative:* inject `scroll-behavior: auto !important`. Not needed with the option above, and it would add one more style to the page.

### 2. Undo what the page changes

Before the first scroll, a `MutationObserver` starts recording changes to `class`, `style` and `hidden`. After each scroll settles, the first recorded value of each changed attribute is put back, two frames pass, and the picture is taken. Geometry was read before any of this, so undoing brings the page back to the state the boxes describe. That is also what Chrome's screenshot shows, since it does not scroll.

`src` and similar attributes are left alone: undoing them would remove images that loaded in between.

*Alternatives:*
- Block scroll events: fails for two of the three ways above.
- Resize the window to the page's full height: changes `vh` units and media queries, so the picture would no longer match the geometry.

### 3. Look for fixed elements on every screen

After undoing, every fixed or sticky element not yet tagged is tagged, so it is hidden from the second screen on. This covers what decision 2 cannot undo, such as a header the page adds as a new element.

### 4. Pin sticky elements instead of hiding them

Hiding every sticky element from the second screen on loses the ones further down the page, which no picture has shown yet. On utexas.edu, three photos were missing in WebKitGTK although their boxes were right (found on 2026-12-23; the fault is older than this change). Each sticky element becomes `position: relative` while the pictures are taken: it keeps its place in the flow and stays its children's containing block. `z-index: 0` keeps its stacking context, and an offset puts back an element that was stuck when the page was measured.

Alternative: hide only the sticky elements already shown. It fails for a tall one that crosses two screens.

### 5. Clean up

The observer, the tags, the pinned styles and the style element are removed at the end, on failure too, as the tags are today.

## Risks / Trade-offs

- [Undoing sets off the page's own observers, which change it again] → The picture is taken two frames after undoing. The fixed-element pass still hides a header that comes back.
- [Some content still moves] → On protothema.gr, 19 of 20 screens stayed 20 px off after undoing, for a reason not found. Task 3.2 records what is left.
- [Changes inside shadow roots are not seen] → A `MutationObserver` on the document does not enter them. Recorded as a limit in `SPEC-drivers.md`.
- [Capture time] → Two more frames and one pass over the elements per screen. Task 3.1 checks SPEC-drivers' limit for a 10,000 px page.
