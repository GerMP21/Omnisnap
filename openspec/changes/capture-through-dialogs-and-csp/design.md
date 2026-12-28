# Design

## Context

Tried on 2026-12-28 with small pages, in Chrome 158, Firefox 162, WebKitGTK and WPE:

| Fix | Chrome | Firefox | WebKitGTK | WPE |
|---|---|---|---|---|
| Dismiss dialogs | works, with `Page.handleJavaScriptDialog` | already does | works, with `unhandledPromptBehavior: dismiss` | works, same way |
| Under `style-src 'self'`: a `<style>` element | blocked | blocked | blocked | blocked |
| ...a constructed style sheet | works | works | works | works |
| ...`setAttribute('style', ...)` | attribute changes, style does not | same | same | same |
| ...`style.cssText = ...` | works | works | works | works |
| Same `#fragment` address again | does not reload | does not reload | reloads | reloads |
| ...through `about:blank` first | reloads | reloads | reloads | reloads |

A dialog left open in Chrome also froze the other tabs of the same process.

Four places add a `<style>`: `stabilize.js` (scrollbars), `probes.js`, `stitch.go` (hide fixed elements) and `mutate.js`. `stitch.go` also puts attributes back with `setAttribute('style', ...)`.

## Goals / Non-Goals

**Goals:**
- The same page gives a capture in every engine, or in none.

**Non-Goals:**
- Answering dialogs in a way the job chooses.
- Pages that ask for a password (HTTP authentication).
- Safari, which was not tried: it gets the same standard capability and is checked where the Safari tests run.

## Decisions

### 1. Dismiss, do not accept

It is what Firefox does today and what a visitor who closes the dialog gets. In Chrome a handler is subscribed before `Page.enable`, so a dialog in the first script is seen. `beforeunload` is the exception and is accepted: dismissing it keeps the old page.

*Alternative:* replace `window.alert` and its siblings with a script. WebKit has no way to run it before the page's own scripts.

In the Classic driver the session dismisses the dialogs itself (`unhandledPromptBehavior: ignore`, then `POST /alert/dismiss`). The first version asked the driver to do it, and the conformance scenario failed in WebKitGTK and WPE: with `dismiss`, a command that meets an open dialog answers `null` as if it had run, so a measurement was lost without an error. A page that opens a dialog while a script runs ends that script's command with `null` too, although the script goes on. So each evaluation is numbered and kept in the page, the command is sent again after the dialog, and the script runs once. Navigation ends early at a dialog as well: the session then waits for the load event with a script.

### 2. Constructed style sheets everywhere

Each of the four places adds a `CSSStyleSheet` to `document.adoptedStyleSheets` and removes that same sheet, and only it, afterwards. There is one path for all pages, not a second one for strict policies. Constructed sheets come after the document's in the cascade, as the added elements did in most cases, and leave no element in the page.

*Alternatives:*
- `Page.setBypassCSP`: Chrome only, and it changes what the page itself shows.
- A `nonce`: not known to Omnisnap in general.

### 3. Put attributes back as before, and the style as well when the policy blocks it

`setAttribute` stays, because it restores the exact text. When the element's style does not follow it, `style.cssText` is set too. Pages without a strict policy keep today's behaviour.

### 4. Go through a blank page only when needed

All three drivers remember the address they last loaded (WebKit reloads the same address, but only scrolls to another `#` of it: found by the conformance scenario). When the new one has a fragment and equals the old one up to it, they load `about:blank` first. Doing it always would add a step, and a history entry, to every page.

### 5. The caller's deadline limits a WebDriver call

The HTTP client's fixed 2 minutes apply only to calls without a deadline.

## Risks / Trade-offs

- [A page replaces `document.adoptedStyleSheets` while Omnisnap's sheet is in it] → The timers are frozen by then for the probes, the picture and the mutants. For the scrollbar sheet, added at the start, `stabilize.js` checks at its end that it is still there and adds it again.
- [The place in the cascade changes, so an injected bug can win where it lost] → Task 2.4 compares the planted pages and the effective mutants before and after.
- [A page that opens dialogs without end] → The page's timeout ends it, as today.
