# Proposal

## Why

Nothing in Omnisnap sets `prefers-color-scheme`, so each engine takes the theme from wherever it looks for one. On a Linux desktop set to dark, WebKitGTK loads pages in their dark theme while headless Chrome and Firefox load them in light. In the first mutation run, 6 of the 110 development sites are dark in WebKitGTK and light in Chrome (git-scm.com, nodejs.org, shodan.io, sharethis.com, hatena.ne.jp, dondominio.com). On such a page every element can be reported as drawn differently, and none of it is a browser difference.

The result also depends on the user's desktop: the same page gives other findings on another machine. This is cause 1 of backlog B49.

## What Changes

- **Every engine Omnisnap can control captures in the light theme**, whatever the desktop says: Blink through CDP media emulation, Firefox through a profile preference, WebKitGTK and WPE through their environment.
- **Each capture records the theme the page saw**, in a new optional field `meta.colorScheme`.
- **A warning says when two engines saw different themes.** Safari has no known way to set it from outside, so on a Mac in dark mode the warning is what the user gets.
- **User-visible effect:** WebKitGTK findings change on pages with a dark theme when the desktop is dark. The release notes say so.

A dark option (`--color-scheme dark`) is out of scope; the design keeps room for it.

## Capabilities

### New Capabilities

- `capture-color-scheme`: which theme pages are captured in, how it is recorded, and what happens when it cannot be set.

### Modified Capabilities

None.

## Impact

- **Needs the owner's approval**, because it changes what is measured: a line in `internal/process/prefs.go`, WebKit's launch environment, and an optional property in `schema/capture.schema.json`.
- **Code:** `internal/drivers/cdp/session.go`, `internal/process/{prefs,webkit,wpe}.go`, `internal/capture/page.go`, `internal/schema/capture.go`, `internal/layoutdiff/warnings.go`.
- **Kept benchmark captures** can no longer be scored again (`bench/capture-paths.txt` covers these paths).
- **Docs:** `specs/SPEC-capture.md`, `SPEC-process.md`, `SPEC-drivers.md`, and the wiki pages that describe these files.
