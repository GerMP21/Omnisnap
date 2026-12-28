# Proposal

## Why

A page can ask what pointer, language and screen its visitor has, and each browser that Omnisnap starts answers something else. The page then lays itself out differently, and Omnisnap reports it as a difference between engines. Measured on 2026-12-28, on Linux:

| | Chrome | Firefox | WebKitGTK |
|---|---|---|---|
| Pointer | none, no hover | mouse, hover | touch, no hover |
| Language, on a Spanish (Uruguay) system | `es-419` | `en-US` | `es-UY` |
| Language, with `LANG=C.UTF-8` (containers) | `en-US` | `en-US` | `C` |
| Screen | 800x600, smaller than its window | 1366x768 | 1920x1200 |

On a small page with `pointer` and `hover` rules, the product reported two false Report causes. How many real sites are affected is not known.

Also, Chrome's frames from other sites still read `HeadlessChrome` in `navigator.userAgent`, although `send-regular-chrome-user-agent` requires the regular one there. Its test checked only the request.

## What Changes

- **Every engine says it has a mouse:** a fine pointer that can hover. WebKitGTK needs a Weston that can provide one (15 does; 12, 13 and 14 do not). With an older one the capture goes on, with a warning.
- **BREAKING: every engine asks for pages in English (`en-US`)**, whatever the system's language. Today Chrome and WebKitGTK follow the system. Someone who tests a page that answers in the visitor's language now gets its English version in every engine.
- **Every engine has the same screen, 1920x1200.**
- **Chrome's frames from other sites read the regular user agent**, as already specified.

## Capabilities

### New Capabilities

- `browser-environment`: what the browsers tell a page about its visitor's pointer, language and screen.

### Modified Capabilities

None. `chrome-user-agent`, still in the change `send-regular-chrome-user-agent`, already requires the frames' user agent; this change makes it true.

## Impact

- **Changes launch flags, preferences and environment variables, and so what is measured.** The owner asked for the plan on 2026-12-28, with English in every engine.
- **Code:** `internal/process/` (`blink.go`, `prefs.go`, `gecko.go`, `webkit.go`, `wpe.go`), `internal/drivers/cdp/`. No new dependency.
- **Every kept benchmark capture stops being reusable**, so this goes in before the recapture.
- **Docs:** `specs/SPEC-process.md`, `specs/SPEC-drivers.md`, `specs/SPEC-branded.md`, the user documentation, and the wiki pages Process-Management, Drivers, Branded-Browsers and Testing-and-CI.
