# Design

## Context

`capturePage` navigates, settles and stabilizes once. The CDP driver shares one WebSocket (`internal/drivers/wsrpc`) between every page and child target of a browser.

## Goals / Non-Goals

**Goals:** a capture does not lose content to a network change that has already passed; one late call does not end a browser.

**Non-Goals:** retrying other network errors (a missing host is the page's own state), and Chrome really crashing, which the crash policy covers.

## Decisions

1. **Reload the whole page, not the lost resources.** Scripts may already have reacted to the failure, so asking again for one image does not restore the page. Alternative: only warn. Rejected, because the finding would still be false.
2. **At most three loads.** The machine that changes its network constantly must still end. After the third load the capture is kept with its failed requests recorded.
3. **`AfterLoad` runs once**, on the first load that reaches it.
4. **A write has its own limit of 30 s**, detached from the call's context. A call whose context has already ended is not sent. Only a browser that has stopped reading its socket loses its connection. Alternative: replacing the library. Not needed.
5. **An iframe's setup runs beside the event loop** and ends with the iframe. It ran inside the loop, so an iframe that never answered held up its siblings for up to 10 s, while they waited to be resumed.

## Risks / Trade-offs

- [A page takes up to three times as long to load] → only after a network change.
- [Setups of several iframes overlap] → calls are matched by id, and each child's calls keep their order. The driver tests run with the race detector.
