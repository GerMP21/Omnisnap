# Design

## Context

The driver asks Chrome to pause each new child target, sets it up with `Network.enable` and `Target.setAutoAttach`, and resumes it with `Runtime.runIfWaitingForDebugger`. It waited for each answer before the next call. A paused service worker answers `Network.enable` only after it is resumed, so all three calls ran out of time.

## Goals / Non-Goals

**Goals:** a service worker starts, and none of its requests is missed.

**Non-Goals:** the user agent inside service workers (`send-regular-chrome-user-agent`).

## Decisions

### 1. Send the three calls in order, then wait for the answers

The browser handles a target's calls in the order they arrive, so network tracking is on before the target runs.

*Alternatives:* resume first and enable the network after, which misses the first requests; or treat service workers apart, which needs a second path for the same calls.

### 2. The connection gets a call in two steps

`wsrpc.Conn.Send` returns once the call is written, with a function that waits for the answer. `Call` is built on it.

## Risks / Trade-offs

- [A worker that downloads many files keeps the page from going idle] → The wait has its limit of 8 s, as before. Firefox and WebKitGTK already ran these workers.
- [The second capture of a page can be served by the worker that the first one installed] → The other engines already behave so, and it is what a returning visitor gets.
