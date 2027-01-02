# Labelling guide

How to decide whether a difference between two browsers on a real page is a
bug. The model that labels first and the person who checks every label follow
the same guide. The labels measure how precise Omnisnap is. They never train it
or tune it.

## The question

Someone opens this page in the compared browser (`engine`). The page's
developer sees both crops side by side. **Would the developer want to fix this
difference?**

Judge the difference the packet describes, on the outlined element, and not
the rest of the page. Judge what is visible, not how the tool explains it. The
baseline is only the reference: if the page looks wrong in the baseline and
right in the other browser, the difference is still a bug.

## The four labels

| Label | Choose it when |
|---|---|
| `bug` | the page is worse in one of the browsers, and a visitor could notice |
| `acceptable` | the difference is real, but the page is as good in both |
| `capture` | the two captures do not show the same content or the same moment, so the difference says nothing about the browsers |
| `unclear` | the crops and the packet are not enough to decide |

Ask in this order, and stop at the first yes:

1. **Do the crops show different content or a different moment?** → `capture`
2. **Is something visibly worse in one browser?** → `bug`
3. **Can you see the difference, or its absence, well enough to say it does no
   harm?** → `acceptable`
4. Otherwise → `unclear`

### `capture`

Another advert or none, a carousel on another slide, an animation at another
point, a cookie notice or pop-up in one capture only, an image or font that had
not loaded yet, other news, prices or recommendations, a bot check, or a page
in another language.

Omnisnap's own way of capturing causes some of these. They are `capture` too:

- **Content that fades in on scroll** and is blank or half transparent in one
  crop, while the space for it is there.
- **A joined screenshot.** A page can be photographed in parts. A header or a
  cookie notice then appears in the middle of the page, content is repeated or
  cut at a straight horizontal line, or the outline sits beside its element.
- **Light theme in one browser, dark theme in the other.**
- **A page without its styles**: plain links and lists down the left side.

A difference that *follows* from one of these is `capture` too: a block that
sits lower because the advert above it is taller.

It is not `capture` when the content is missing because the browser does not
support it, or shows it wrongly on every load. If nothing in the crops tells
the two apart, choose `unclear`.

### `bug`

- content that is missing, cut off, covered or outside its box;
- text that overlaps something, or wraps so that a menu, a button or a heading
  breaks;
- a row or grid that loses its alignment, or an item that falls to another line;
- a control that cannot be used or read;
- an image that is stretched, or has clearly the wrong size;
- spacing that is visibly off compared with its neighbours.

The harm must be visible. A large number in `delta` is not a bug by itself, and
a small one may be, if it pushes a word out of a button.

### `acceptable`

- text a few pixels wider or narrower that nothing depends on;
- a paragraph that wraps at another word and still reads well, even with one
  line more or less, and the blocks that move down because of it;
- native controls, scroll bars and default fonts drawn in each browser's style;
- a difference in an element nobody sees: empty, transparent or hidden;
- a difference of size or place in a box whose visible content looks the same.

### `unclear`

Use it when the evidence is missing, not when the choice is hard: the element is
outside the screenshot, the crop does not reach the place that differs, or you
cannot tell a slow image from a missing one. When you hesitate between `bug` and
`acceptable` and you can see the difference, choose one, with the question at
the top.

## Special cases

- **The element exists in one browser only.** Look at what a visitor sees there.
  If the same content is visible in both, it is `acceptable`. If content is
  missing, choose between `capture` and `bug` with the rules above.
- **`instances` above 1.** The crop shows one of them; label what it shows.
- **Moved, but otherwise equal.** Find the reason in the crops. Moved because of
  different content above: `capture`. Moved a little with the text:
  `acceptable`. Now covering something or out of line: `bug`.
- **The page is broken in both.** Judge only what differs.
- **A note says that the element is outside the screenshot.** If it is outside
  the page on purpose in both browsers, such as a closed menu, it is
  `acceptable`. Otherwise it is `unclear`.

## Examples

Those for `capture`, `acceptable` and `unclear` are causes from the
development half. Those for `bug` are pages of the planted suite
(`testdata/planted`), because no clear bug was found among the 78 development
causes looked at to write this guide.

| Label | Page | What the crops show |
|---|---|---|
| `capture` | akismet.com, Firefox, "Hidden in Chrome" | The heading "Built for every place people post." is there in Firefox. Chrome has the same empty space: it fades in on scroll. |
| `capture` | nodejs.org, WebKitGTK, "Drawn differently" | A partner's logo on a light page in Chrome and on a dark page in WebKitGTK. |
| `capture` | hostinger.com, WebKitGTK, "Width differs" | Chrome lists other plan features than WebKitGTK, where the site's header also cuts the middle of the page. |
| `capture` | douban.com, Firefox, "Width differs" | In Chrome the page has no styles: blue links in a list. |
| `acceptable` | medallia.com, WebKitGTK, "Wraps differently" | A card's text takes five lines instead of four and still fits the card. |
| `acceptable` | bazos.sk, WebKitGTK, "Breaks an alignment the other engines keep" | A search field is 35 px further right because the native list before it is wider. The row is intact. |
| `acceptable` | signal.org, Firefox, "Overflows downwards" | The footer looks the same in both. |
| `unclear` | lokalise.com, Firefox, "Height differs" | A section is 628 px taller, but both crops are blank, so what fills it cannot be seen. |
| `unclear` | mgid.com, WebKitGTK, "Height differs" | A carousel image has no height in Chrome and 289 px in WebKitGTK, but it is outside both screenshots. |
| `unclear` | colorado.edu, WebKitGTK, "Children moved" | The footer's logo is missing in WebKitGTK, where the page ends in white. Nothing tells a missing footer from a badly joined screenshot. |
| `bug` | planted `01-card-width`, Firefox | The middle card is 89 px narrower than its neighbours and leaves a gap in the row. |
| `bug` | planted `03-overflow`, Firefox | A table is 564 px wider and runs off the page. |
| `bug` | planted `04-missing`, Firefox | The maintenance notice under the header is missing. |
