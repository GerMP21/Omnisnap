# Design

## Context

`drivers.ScrollAndStitch` serves Chrome (pages taller than and no wider than the window) and WebKit. Firefox photographs the whole document itself. `Stitch` starts from a white canvas and draws each screen whole. From the second one on, fixed elements are hidden, so where two screens overlap the page without its fixed elements wins.

Measured with small pages in Chrome 158, Firefox 162 and WebKitGTK: a fixed bar at 770 px, or at 320 px, on a 1000 px page is white in Chrome and WebKitGTK and red in Firefox. Chrome photographs a page wider than the window in one shot, so it has those pixels.

The pictures are read by `internal/appearance` (ink, similarity, recolouring, displacement) and by `internal/capture/painted.go`. None looks at transparency: a transparent pixel reads as black.

## Goals / Non-Goals

**Goals:**
- A pixel in the picture is either what the engine drew, or is known to be missing.

**Non-Goals:**
- Photographing past the window's right edge in WebKitGTK.
- Photographing content that a page keeps behind `overflow: hidden`.

## Decisions

### 1. Draw only the rows that are not covered yet

`Stitch` keeps the lowest row drawn so far and clips each frame to what is below it. The first screen, with its fixed elements, always wins: it is the state the geometry was read in.

*Alternative:* hide the fixed elements only in the overlap. It needs another picture per screen and still depends on the order of drawing.

### 2. Stop when the scroll position does not advance

After each scroll, if the reported position equals the previous frame's, no picture is taken and the loop ends.

### 3. Transparent means "no picture"

The canvas starts transparent, and frames are drawn opaque. PNG already carries it, so neither the capture format nor the bundle schema changes, and bundles from earlier releases keep their meaning: they have no transparent pixel.

*Alternatives:*
- A field in the capture with the covered area: a schema change, and every reader of a picture would need the capture too.
- Cropping the picture to the covered area: the viewer places boxes by the picture's size.
- Scrolling sideways in WebKitGTK as well: it can (320 of 320 px on the test page), but doubles the screens of 1 page in 15 for the few elements there.

### 4. One check, in `internal/appearance`

One function says whether a box is completely photographed. Every reader of pixels there asks it first, and answers "nothing to compare" when it is not. Testing the box's bottom right pixel is enough, because the missing areas are strips along the picture's right and bottom edges. `painted.go` skips transparent text boxes the same way: they are no sign of an unpainted page.

A box that ends past the picture itself keeps today's behaviour.

## Risks / Trade-offs

- [A cause that the pictures ruled out before now has no pixel evidence] → Only elements in missing areas are affected, where that evidence was false. The planted gates and the kept captures' Report counts are compared before and after.
- [Someone's tool reads our PNG and expects no transparency] → The release notes say so.
- [Holding rows from the first screen shows a sticky or lazy element in its first state] → It is the state that was measured (`full-page-screenshots`, "The screenshot shows the state the geometry was read in").
