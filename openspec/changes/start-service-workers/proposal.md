# Proposal

## Why

In a page captured with Chrome a service worker never starts, while it starts in Firefox, WebKitGTK and WPE (backlog B58). A page that waits for its worker is incomplete in the baseline only, and every other browser is blamed.

## What Changes

- Service workers start in Chrome, Chromium, Edge and Brave while a page is captured.
- Their requests count for network idle and for failed requests, like those of frames.

## Capabilities

### New Capabilities

- `service-worker-capture`: service workers run in captured pages.

### Modified Capabilities

None.

## Impact

- **Approved by the owner on 2026-12-28**, to enter before the benchmark is captured again.
- **Code:** `internal/drivers/wsrpc/conn.go`, `internal/drivers/cdp/targets.go`.
- **Kept benchmark captures stop being reusable**, as they already did with `send-regular-chrome-user-agent`.
- **Docs:** `specs/SPEC-drivers.md`, `docs/internals/Drivers.md`, release notes.
