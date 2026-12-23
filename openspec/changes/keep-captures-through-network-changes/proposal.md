# Proposal

## Why

Two problems outside the page make Omnisnap lose captures or parts of them (backlog B51 and B52).

- **A network interface that appears or goes.** Chrome then aborts every request in flight with `ERR_NETWORK_CHANGED`. Starting or stopping a container is enough. On the owner's machine, on the night of 2026-12-22, 53 of 366 Chrome captures (14%) lost at least one resource, and several lost the whole navigation. The missing image or style sheet is then reported as a browser difference.
- **One late call closes the whole browser connection.** The WebSocket library closes the connection when the context of a write ends. A call whose time runs out while it is being sent therefore takes every page of that browser with it, and Omnisnap says the browser crashed when it did not. "use of closed network connection" appears in the logs of both kept mutation runs.

## What Changes

- **A page that lost requests to a network change is loaded again**, up to two more times. The last load counts, with whatever it lost.
- **A call that runs out of time fails alone.** The browser connection stays open.
- **The setup of an iframe ends when the iframe goes away**, and does not hold up the other iframes.
- **`--timeout` works in WebKitGTK, WPE and Safari** (backlog B54). Their driver had its own fixed limit of 30 s, so a longer one had no effect.
- **User-visible effect:** fewer captures fail or lack content. A page hit by a network change takes longer, up to two more loads.

## Capabilities

### New Capabilities

- `capture-connection-loss`: what Omnisnap does when the network or one browser call fails while it captures a page.

### Modified Capabilities

None.

## Impact

- **Failure policy:** the reload is a new retry. The owner asked on 2026-12-23 for every known error to be fixed before the release.
- **Code:** `internal/capture/page.go`, `internal/drivers/wsrpc/conn.go`, `internal/drivers/cdp/targets.go`, `internal/drivers/classic/session.go`.
- **Docs:** `specs/SPEC-capture.md`, `specs/SPEC-drivers.md`, and the wiki's `Capture-Pipeline.md` and `Drivers.md`.
- **Kept benchmark captures** can no longer be scored again.
