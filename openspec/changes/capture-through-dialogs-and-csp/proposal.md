# Proposal

## Why

Some pages do things that stop Omnisnap, or quietly switch off a part of it, in some engines and not in others. Found on 2026-12-28 in the review of the capture path at `f3ee075`:

- **A page that calls `alert()`, `confirm()` or `prompt()` is lost.** Chrome waits until the navigation times out, and as Chrome is the baseline, the page is reported unreachable. WebKitGTK fails with "unexpected alert open". Firefox dismisses the dialog and goes on.
- **A strict Content Security Policy blocks the styles Omnisnap adds**, in every engine. A fixed header is then repeated down the picture in Chrome and WebKitGTK, the font probe changes nothing, and the page's own answers to scrolling are not undone. In the lab, none of the 72 bugs injected in the 3 sites with such a policy (of 241) had an effect.
- **Loading the same address with a `#fragment` again** in a tab times out in Chrome and does not reload in Firefox. The reload after a network change does this.
- **A WebKit call ends after 2 minutes** even when the job allows more. This was found by reading the code.

## What Changes

- **Dialogs are dismissed in every engine**, as Firefox does now: `alert` returns, `confirm` gives `false`, `prompt` gives `null`.
- **Omnisnap's styles work under any Content Security Policy.** The policy itself stays in force for the page.
- **Every navigation loads the page anew**, also when only the fragment differs from the page that is open.
- **The job's timeouts hold in WebKit too.**

## Capabilities

### New Capabilities

- `page-dialogs`: what happens to a dialog that a page opens while it is captured.
- `strict-content-policy`: capturing pages whose Content Security Policy forbids inline styles.
- `page-loading`: when a page counts as loaded anew, and how long a load may take.

### Modified Capabilities

None.

## Impact

- **Changes the injected scripts and the WebDriver capabilities.** The owner asked for the plan on 2026-12-28.
- **Code:** `assets/inject/{stabilize,probes}.js`, `internal/drivers/stitch.go`, `internal/drivers/{cdp,bidi,classic}/`, `internal/groundtruth/inject/mutate.js`. No new dependency.
- **Every kept benchmark capture stops being reusable**, so this goes in before the recapture.
- **Docs:** `specs/SPEC-capture.md`, `specs/SPEC-drivers.md`, `specs/SPEC-ground-truth.md`, and the wiki pages Capture-Pipeline, Drivers and Ground-Truth-and-the-Model.
