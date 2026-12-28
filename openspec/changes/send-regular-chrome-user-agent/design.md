# Design

## Context

Measured on 2026-12-28 against a local server, with Chrome 158, Edge 157 and Brave 159:

| | User agent | Client hints | `navigator.webdriver` |
|---|---|---|---|
| Today | `HeadlessChrome/158.0.0.0` | name the regular browser | `true` |
| `--user-agent` switch | regular, in workers too | `fullVersionList`, `architecture` and `bitness` become empty | `true` |
| Protocol override, user agent only | regular | none sent at all | not read |
| Protocol override with the browser's own hints | regular in the page, a cross-origin iframe and a dedicated worker; **a shared worker still says `HeadlessChrome`** | same as today | `true` |

The hints and `webdriver` were read in Chrome for every row; Edge and Brave were checked for the last row's user agent and hints only.

With a real Chrome, two loads per user agent: douban.com is 15,266 px tall as `HeadlessChrome` and 5,957 px as `Chrome`. xfinity.com is 5,527 px, and 5,214 and 5,833 px; Firefox and WebKitGTK capture it at 5,833 px. crowdstrike.com and moengage.com did not change.

## Goals / Non-Goals

**Goals:**
- The baseline is the page a visitor with that browser gets.

**Non-Goals:**
- Passing for a person, or getting past bot walls and challenges.
- A setting to choose a user agent.

## Decisions

### 1. Override through the protocol, with the browser's own hints

`cdp.NewSession` sends `Emulation.setUserAgentOverride` before the first navigation. The user agent is the one `Browser.getVersion` gives, with `HeadlessChrome/` replaced by `Chrome/`. The hints are passed as the browser reports them, because an override without them removes them.

*Alternatives:*
- The `--user-agent` switch: it covers shared workers, but empties three hints, and the text would have to be written for each system and version before the browser starts.
- A window on a private display: only Linux has one here, and Chrome would draw differently from every earlier capture.

### 2. Read the hints once per browser, in a tab of its own

The hints exist only in a secure page, and `about:blank` is not one. `chrome://version` is, and gave them in the three browsers. The driver reads them there once, in a tab that it closes, so the captured page's history is not touched.

### 3. A browser that does not say `HeadlessChrome` is left alone

No override is sent when the user agent does not have the word, such as in a visible launch.

### 4. If the hints cannot be read, the capture goes on as today

The user agent stays `HeadlessChrome`, `meta.ua` records it, and the result has a warning. A half-changed identity would be worse than the old one.

## Risks / Trade-offs

- [Shared and service workers still say `HeadlessChrome`] → A site that decides there can still differ. Tried on 2026-12-28 (task 1.1): the page's session never sees a shared worker, only the browser's connection does, and there the override changes the requests' header but not `navigator.userAgent`, in Chrome, Edge and Brave. A service worker behaves the same. That would be a third identity, and the driver would have to follow every worker of the browser, so the specification's exception stays.
- [A service worker never starts in a captured page in Chrome, with or without this change] → Found by task 1.1: the driver waits for an answer that the paused worker gives only after it is resumed. It is backlog B58, not part of this change.
- [A site blocks tools by this word and now lets Omnisnap in] → Omnisnap opens each page a few times, for the person who runs it, and still reports `webdriver`. The documentation says what is sent, so that a site's owner can recognise it.
- [Results change between releases] → The release notes state it.
