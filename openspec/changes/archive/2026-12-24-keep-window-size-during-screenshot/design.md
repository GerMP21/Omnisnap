# Design

## Context

`Session.Screenshot` calls `Page.captureScreenshot` with `captureBeyondViewport`. On Chrome 158 a test page logged `resize 1x1`, a `matchMedia` change, a CSS transition and a reloaded `<picture>` during that call, then `resize 1280x800`. The same happens with and without a clip, and with and without an emulated viewport. An image no taller than the window causes none of it.

## Goals / Non-Goals

**Goals:** the image shows the page as it was measured.

**Non-Goals:** pages wider than the window and scaled screens, which keep Chrome's single image and so its 1x1 px step.

## Decisions

1. **Join window-sized images with `ScrollAndStitch`.** An image no taller than the window does not change its size. The code is the one WebKit uses, with its handling of fixed and sticky elements and of what a page does when it scrolls.
   - *Page scripts off during the single image:* built and dropped. Chrome then applies `@media (scripting: none)` styles, so the image shows the page as if JavaScript were off, and two of two real pages checked became taller.
   - *Taller emulated window:* no 1x1 step, but it changes every `vh` size.
   - *Clip without `captureBeyondViewport`, or the emulated `viewport` override:* the part below the window is blank.
   - *Other emulation parameters* (`dontSetVisibleSize`, `setVisibleSize`, `screenHeight`, `mobile`): the page still sees the change.
2. **The single image stays for a page wider than the window or a scaled screen.** A joined image has no pixels past the right edge, and it is in CSS pixels while the single one is in device pixels, as Firefox's is.
3. **Fixed boxes are hidden without a transition**, with everything inside them.

## Risks / Trade-offs

- [Chrome is the baseline, so every comparison uses its new image] → the planted gates and the conformance suite run on it before the change is accepted.
- [Joined images have their own limits: shadow roots are not observed, and what a page adds or removes on scroll stays so] → the same limits as WebKit's.
- [Chrome's image takes longer] → on a test page of 5,800 px, 1.0 s against 0.5 to 1.1 s.
