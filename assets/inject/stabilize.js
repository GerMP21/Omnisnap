// Omnisnap page stabilizer. Evaluated in the page as ONE expression
// (CDP Runtime.evaluate / BiDi script.evaluate with awaitPromise).
// Kept engine-agnostic: the Go core will embed this file unchanged.
// Returns a JSON string so deep results never hit protocol depth limits.
(async () => {
  const t0 = performance.now();
  let own = 0; // timers this script starts
  const sleep = (ms) => new Promise((r) => { own++; setTimeout(r, ms); });
  const frames = () => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
  const within = (p, ms) => Promise.race([p, sleep(ms)]);

  // Same layout viewport in every engine: no root scrollbar and no reserved
  // gutter (Chrome keeps a 15px gutter for `scrollbar-gutter: stable` even
  // with --hide-scrollbars; Firefox's overlay scrollbars never reserve one).
  // A constructed style sheet, because a strict Content Security Policy blocks
  // a <style> element.
  const norm = new CSSStyleSheet();
  norm.replaceSync('html { scrollbar-width: none !important; }');
  const normalize = () => {
    if (![...document.adoptedStyleSheets].includes(norm)) document.adoptedStyleSheets = [...document.adoptedStyleSheets, norm];
  };
  normalize();

  if (document.readyState !== 'complete') {
    await within(new Promise((r) => addEventListener('load', r, { once: true })), 15000);
  }
  if (document.fonts) await within(document.fonts.ready, 5000);

  // Stepped scroll: an instant jump to the bottom skips IntersectionObserver
  // callbacks for content in the middle, so lazy content would never load.
  // Each step is instant whatever the page's scroll-behavior: a smooth one is
  // cut short by the next, and the page never reaches its lower parts.
  const step = Math.max(200, Math.floor(innerHeight * 0.8));
  const maxH = Math.min(document.documentElement.scrollHeight, 30000);
  for (let y = 0; y < maxH; y += step) {
    scrollTo({ top: y, behavior: 'instant' });
    await frames();
    await sleep(60);
  }
  scrollTo({ top: 0, behavior: 'instant' });
  await frames();

  // What still changes a while after the scroll moves by itself (a carousel,
  // a rotating text): content that appears on scroll has ended by then.
  const SETTLED = 2500;
  const WATCH = 5000;
  const t1 = performance.now();
  const moving = new Set();
  const area = (el) => { const b = el.getBoundingClientRect(); return b.width * b.height; };
  const inert = new Set(['SCRIPT', 'STYLE', 'LINK', 'META', 'NOSCRIPT', 'TEMPLATE', 'IFRAME', 'HEAD']);
  const drawn = (n) => (n.nodeType === 3 ? n.nodeValue.trim() !== '' : n.nodeType === 1 && !inert.has(n.tagName));
  const watcher = new MutationObserver((records) => {
    if (performance.now() - t1 < SETTLED) return;
    for (const r of records) {
      const el = r.type === 'characterData' ? r.target.parentElement : r.target;
      if (!el || el.nodeType !== 1 || inert.has(el.tagName)) continue;
      if (r.type === 'attributes' && el.getAttribute(r.attributeName) === r.oldValue) continue;
      if (r.type === 'childList' && ![...r.addedNodes, ...r.removedNodes].some(drawn)) continue;
      moving.add(el);
    }
  });
  watcher.observe(document.documentElement, {
    subtree: true, childList: true, characterData: true, attributes: true, attributeOldValue: true,
    attributeFilter: ['class', 'style', 'hidden', 'src', 'srcset', 'd', 'transform', 'width', 'height', 'viewBox'],
  });

  const pending = [...document.images].filter((i) => !i.complete);
  await within(
    Promise.all(pending.map((i) => new Promise((r) => {
      i.addEventListener('load', r, { once: true });
      i.addEventListener('error', r, { once: true });
    }))),
    5000,
  );
  // A video takes its real height when its size arrives. WebKitGTK can say
  // that a video is ready to play many seconds before it knows the size, so
  // the size itself is what counts. The limit is shorter after a slow scroll,
  // to stay well inside the script timeout.
  // A video seen loading is waited for until it has a size or fails, because
  // between the two it can look like one that never started.
  const started = new Set();
  const unsized = (v) => {
    if (v.videoWidth > 0 || v.error) return false;
    const src = v.hasAttribute('src'); // without it, state 3 means that no <source> works
    if (v.readyState > 0 || v.networkState === 2 || (v.networkState === 3 && src)) started.add(v);
    return started.has(v) && (v.networkState !== 3 || src);
  };
  const videos = [...document.querySelectorAll('video')];
  const videoLimit = t1 + Math.max(5000, Math.min(15000, 40000 - (t1 - t0)));
  while (videos.filter(unsized).length > 0 && performance.now() < videoLimit) await sleep(100);
  if (document.fonts) await within(document.fonts.ready, 3000);

  // A page that never started a timer has nothing that moves by itself.
  const pageTimers = setTimeout(() => {}, 0) - ++own;
  const left = WATCH - (performance.now() - t1);
  if (pageTimers > 0 && left > 0) await sleep(left);
  watcher.disconnect();
  const page = document.documentElement.scrollHeight * innerWidth;
  window.__omnisnapMoving = new WeakSet([...moving].filter((el) => el !== document.body && area(el) < page / 2));

  // Finite animations jump to their end state; infinite ones freeze at t=0.
  let finished = 0;
  let frozen = 0;
  if (document.getAnimations) {
    for (const a of document.getAnimations()) {
      try {
        const end = a.effect && a.effect.getComputedTiming().endTime;
        if (Number.isFinite(end)) { a.finish(); finished++; } else { a.pause(); a.currentTime = 0; frozen++; }
      } catch (_) { /* some animations refuse finish(); ignore */ }
    }
  }
  await frames();

  // Decode what has loaded, while the timers still run: Chrome's screenshot of
  // the whole page can leave out an image that is complete and visible but was
  // not decoded yet (decoding="async", far from the viewport).
  await within(
    Promise.all([...document.images].filter((i) => i.complete && i.naturalWidth > 0).map((i) => i.decode().catch(() => {}))),
    3000,
  );

  // Freeze JS timers for the rest of the capture, so geometry and screenshot
  // describe the SAME moment (a slideshow advanced between the two on
  // synaptech-solutions.com). Works over every protocol, WebDriver Classic
  // included; it does not make engines show the same slide (that needs clock
  // control before page scripts run). The original rAF stays available for
  // Omnisnap's own scrolling.
  window.__omnisnapRAF = window.requestAnimationFrame.bind(window);
  const lastId = setTimeout(() => {}, 0);
  for (let i = 0; i <= lastId; i++) { clearTimeout(i); clearInterval(i); }
  const noop = () => 0;
  window.setTimeout = noop;
  window.setInterval = noop;
  window.requestAnimationFrame = noop;
  normalize(); // the page can have replaced its sheets meanwhile

  return JSON.stringify({ ms: Math.round(performance.now() - t0), finished, frozen, timersCleared: lastId, scrolledTo: maxH, pendingImages: pending.length });
})()
