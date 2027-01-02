package drivers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
)

// Screenshot caps: a capture is never larger than 2560 x 16000 CSS px
// (SPEC-capture.md), whatever the page claims.
const (
	MaxShotWidth  = 2560
	MaxShotHeight = 16000
)

// Frame is one viewport-sized screenshot and the document y it was taken at.
type Frame struct {
	Y   int
	PNG []byte
}

// Stitch joins viewport-sized frames into one width x height image. A row that
// a frame has drawn stays: a later frame adds only the rows below it, because
// the first one shows the page with its fixed elements, as it was measured.
// What no frame covers is transparent, which means "no picture" to every reader
// of the image (mark-uncaptured-picture-areas); the rest is opaque. It is the Go replacement for the spike's JS stitching (which
// made WebKit captures about 2.5x slower than the other engines): png.Decode
// and image/draw do the work natively.
func Stitch(width, height int, frames []Frame) ([]byte, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("drivers: stitch: %dx%d image", width, height)
	}
	canvas := image.NewRGBA(image.Rect(0, 0, width, height))
	covered := 0 // the rows above it are drawn
	for i, f := range frames {
		img, err := png.Decode(bytes.NewReader(f.PNG))
		if err != nil {
			return nil, fmt.Errorf("drivers: stitch: frame %d: %w", i, err)
		}
		b := img.Bounds()
		// The frame's rows go to canvas y = f.Y + (row - b.Min.Y); columns
		// start at the frame's left edge. Rows past the canvas and columns
		// past its width are dropped (a 2560 px cap, or DPR > 1).
		dst := image.Rect(0, max(f.Y, covered), b.Dx(), f.Y+b.Dy()).Intersect(canvas.Bounds())
		if dst.Empty() {
			continue // nothing new, or entirely above or below the capture
		}
		covered = dst.Max.Y
		src := image.Pt(b.Min.X+dst.Min.X, b.Min.Y+dst.Min.Y-f.Y)
		draw.Draw(canvas, dst, image.White, image.Point{}, draw.Src)
		draw.Draw(canvas, dst, img, src, draw.Over)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, canvas); err != nil {
		return nil, fmt.Errorf("drivers: stitch: encode: %w", err)
	}
	return buf.Bytes(), nil
}

// The scroll-and-stitch scripts. The page's geometry was read before any of
// them runs, so the joined screenshot has to show the page as it was then: a
// page answers scrolling (a header turns fixed and leaves the flow), and each
// frame would show another layout. Fixed elements are tagged, then hidden once
// the first frame is taken, so a header appears once. Sticky elements are
// pinned where they were measured: hiding them too would lose the ones further
// down the page, which no frame has shown yet.
//
// A MutationObserver on the document does not see inside shadow roots, and
// elements the page adds or removes stay so (SPEC-drivers.md).
const (
	// holdScript pins the sticky elements: relative keeps their place in the
	// flow and stays the containing block of their children, z-index 0 keeps
	// their stacking context, and an offset puts back one that was stuck. A
	// sticky element that appears later is tagged like a fixed one.
	//
	// It then starts recording what the page changes in its class, style
	// and hidden attributes. __omnisnapHold puts back the first recorded
	// value of each, then tags the elements that are fixed by now. Other
	// attributes stay: undoing src would remove images that loaded meanwhile.
	holdScript = `(() => {
  const pinned = new Map();
  for (const el of document.querySelectorAll('body *')) {
    const cs = getComputedStyle(el);
    if (cs.position !== 'sticky' || !el.style) continue;
    const r = el.getBoundingClientRect();
    pinned.set(el, { style: el.getAttribute('style'), z: cs.zIndex, x: r.left, y: r.top });
  }
  for (const [el, { z }] of pinned) {
    const set = (name, value) => el.style.setProperty(name, value, 'important');
    set('position', 'relative');
    for (const side of ['top', 'right', 'bottom', 'left']) set(side, 'auto');
    if (z === 'auto') set('z-index', '0');
  }
  for (const [el, { x, y }] of pinned) { // parents first: a child moves with its parent
    const r = el.getBoundingClientRect();
    if (Math.abs(x - r.left) >= 0.5) el.style.setProperty('left', x - r.left + 'px', 'important');
    if (Math.abs(y - r.top) >= 0.5) el.style.setProperty('top', y - r.top + 'px', 'important');
  }
  // The attribute gets its exact text back. A strict Content Security Policy
  // lets it change and not the style, which then is set as well.
  const putStyle = (el, text) => {
    el.setAttribute('style', text);
    const want = document.createElement('i').style;
    want.cssText = text;
    if (!el.style || el.style.cssText === want.cssText) return;
    el.style.cssText = text;
    el.setAttribute('style', text);
  };
  const queue = [];
  const observer = new MutationObserver((records) => { queue.push(...records); });
  const tag = () => {
    for (const el of document.querySelectorAll('body *')) {
      const p = getComputedStyle(el).position;
      if (p === 'fixed' || p === 'sticky') el.setAttribute('data-omnisnap-fixed', '');
    }
  };
  tag();
  observer.observe(document.documentElement, {
    subtree: true, attributes: true, attributeOldValue: true, attributeFilter: ['class', 'style', 'hidden'],
  });
  window.__omnisnapHold = () => {
    queue.push(...observer.takeRecords());
    const first = new Map();
    for (const r of queue.splice(0)) {
      if (!first.has(r.target)) first.set(r.target, new Map());
      const values = first.get(r.target);
      if (!values.has(r.attributeName)) values.set(r.attributeName, r.oldValue);
    }
    for (const [el, values] of first) {
      for (const [name, value] of values) {
        if (el.getAttribute(name) === value) continue;
        if (value === null) el.removeAttribute(name);
        else if (name === 'style') putStyle(el, value);
        else el.setAttribute(name, value);
      }
    }
    observer.takeRecords(); // our own changes
    tag();
  };
  window.__omnisnapHold.stop = () => {
    observer.disconnect();
    for (const [el, { style }] of pinned) {
      el.getAttribute('style'); // WebKit writes it out lazily, and would leave it empty
      if (style === null) el.removeAttribute('style'); else putStyle(el, style);
    }
    delete window.__omnisnapHold;
  };
  return 0;
})()`
	// hideFixedScript hides them and waits two animation frames, as
	// scrollToScript does: without the wait Safari's next frame still shows
	// them, and a fixed header is in the picture twice.
	hideFixedScript = `new Promise((resolve) => {
  // A constructed style sheet: a strict Content Security Policy blocks a
  // <style> element.
  const s = new CSSStyleSheet();
  // Without a transition: with one, the content is still visible in the frame.
  s.replaceSync('[data-omnisnap-fixed], [data-omnisnap-fixed] * { visibility: hidden !important; transition: none !important; }');
  document.adoptedStyleSheets = [...document.adoptedStyleSheets, s];
  window.__omnisnapHideFixed = s;
  const raf = window.__omnisnapRAF || requestAnimationFrame;
  raf(() => raf(() => resolve(0)));
})`
	// scrollToScript scrolls, lets the page answer for two animation frames,
	// undoes the answer and waits two more, so the frame captured is the one
	// the page paints at that offset. The scroll is instant whatever the
	// page's scroll-behavior: a smooth one is still moving when the frame is
	// taken.
	scrollToScript = `new Promise((resolve) => {
  scrollTo({ top: %d, behavior: 'instant' });
  const raf = window.__omnisnapRAF || requestAnimationFrame;
  const frames = (then) => raf(() => raf(then));
  frames(() => {
    window.__omnisnapHold();
    frames(() => resolve(Math.round(scrollY)));
  });
})`
	// restoreFixedScript goes back to the top, undoes the page's answer to
	// that too, and removes everything the scripts above added.
	restoreFixedScript = `new Promise((resolve) => {
  scrollTo({ top: 0, behavior: 'instant' });
  const raf = window.__omnisnapRAF || requestAnimationFrame;
  raf(() => raf(() => {
    if (window.__omnisnapHold) { window.__omnisnapHold(); window.__omnisnapHold.stop(); }
    document.adoptedStyleSheets = [...document.adoptedStyleSheets].filter((s) => s !== window.__omnisnapHideFixed);
    delete window.__omnisnapHideFixed;
    for (const el of document.querySelectorAll('[data-omnisnap-fixed]')) el.removeAttribute('data-omnisnap-fixed');
    resolve(0);
  }));
})`
)

// EvalFunc runs a script in the page and returns its string result.
type EvalFunc func(ctx context.Context, expr string) (string, error)

// ShotFunc returns a PNG of the current viewport.
type ShotFunc func(ctx context.Context) ([]byte, error)

// ScrollAndStitch captures a whole page through a session that can only
// screenshot its viewport (WebDriver Classic; BiDi without document-origin
// support). docW and docH are the document's scroll size in CSS px; frames
// are taken every viewportHeight px until the page is covered, or until it does
// not scroll any further.
func ScrollAndStitch(ctx context.Context, evaluate EvalFunc, shot ShotFunc, docW, docH float64, viewportHeight int) ([]byte, error) {
	if viewportHeight <= 0 {
		return nil, fmt.Errorf("drivers: stitch: viewport height %d", viewportHeight)
	}
	width := min(int(math.Ceil(docW)), MaxShotWidth)
	height := min(int(math.Ceil(docH)), MaxShotHeight)
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("drivers: stitch: document size %vx%v", docW, docH)
	}
	if _, err := evaluate(ctx, holdScript); err != nil {
		return nil, fmt.Errorf("drivers: stitch: hold the page: %w", err)
	}
	defer func() {
		// Best effort: the page may be gone (navigation, crash).
		_, _ = evaluate(context.WithoutCancel(ctx), restoreFixedScript)
	}()

	var frames []Frame
	for y := 0; y < height; y += viewportHeight {
		raw, err := evaluate(ctx, fmt.Sprintf(scrollToScript, y))
		if err != nil {
			return nil, fmt.Errorf("drivers: stitch: scroll to %d: %w", y, err)
		}
		var scrollY int
		if err := json.Unmarshal([]byte(raw), &scrollY); err != nil {
			return nil, fmt.Errorf("drivers: stitch: scroll position %q: %w", raw, err)
		}
		if n := len(frames); n > 0 && scrollY <= frames[n-1].Y {
			break // the page does not scroll there: it would be the same screen again
		}
		if len(frames) == 1 {
			if _, err := evaluate(ctx, hideFixedScript); err != nil {
				return nil, fmt.Errorf("drivers: stitch: hide fixed elements: %w", err)
			}
		}
		frame, err := shot(ctx)
		if err != nil {
			return nil, fmt.Errorf("drivers: stitch: frame at %d: %w", y, err)
		}
		img, err := png.Decode(bytes.NewReader(frame))
		if err != nil {
			return nil, fmt.Errorf("drivers: stitch: frame at %d: %w", y, err)
		}
		frames = append(frames, Frame{Y: scrollY, PNG: frame})
		// A full-document screenshot (some drivers ignore the viewport) or
		// the last row: nothing left to scroll.
		if img.Bounds().Dy() > viewportHeight+1 || scrollY+img.Bounds().Dy() >= height {
			break
		}
	}
	return Stitch(width, height, frames)
}
