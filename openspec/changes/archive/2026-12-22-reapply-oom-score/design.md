# Design

## Context

- `process.ApplyOOMScore` walks every live handle's tree in `/proc` once and writes 1000 where a process reads less. `afterStart` sets each launched process at start.
- The CLI calls it after every `NewSession` (`restartable.NewSession`, `afterSession` in `internal/cli/run.go`). Each capture opens its own tab (`capture.captureOne`), so the re-apply runs once per capture, before the navigation.
- Navigation can start content processes (process switches) and change their priority. Firefox's priority manager can write their score on Linux (see the proposal).

## Goals / Non-Goals

**Goals:** the score holds during the measurement, the part of a capture that uses the most memory; a test that cannot race a late fork and still catches a lowered score; data on the cause from CI. **Non-goals:** a timer that re-applies while a browser idles; changing Firefox's prefs.

## Decisions

1. **Re-apply after the load.** `capture.Options` gains `AfterLoad func()`, called in `capture.Page` after the navigation and the settle, before extraction, probes and the screenshot. The CLI passes the same function as `afterSession`. It costs one `/proc` scan per capture, about a millisecond.
2. **No Firefox pref.** `dom.ipc.processPriorityManager.enabled=false` would stop Firefox's own writes, but the prefs file says "changing any line changes what is measured: ask first". There is no evidence yet that Firefox is the writer, and decision 1 covers either cause. If CI shows Firefox writing the score, the pref becomes a question for the owner.
3. **The test re-applies before it fails.** On a process below 1000: call `ApplyOOMScore` again, wait 200 ms, read again. Fail only if it is still below 1000, with the diagnostics. A late fork inherits 1000 or is caught by the second scan, so this cannot race. A browser that keeps lowering a score still fails.
4. **CI logs the writer.** The step sets `MOZ_LOG=LinuxProcessPriority:5` and `MOZ_LOG_FILE` under `$RUNNER_TEMP`, and uploads the log on failure.

## Risks / Trade-offs

- [The cause stays unknown if CI never fails again] → the backlog item keeps the 20-run record and the diagnostics. A failure names the cause.
- [A browser lowers the score during the measurement itself] → the window shrinks to one capture's measurement. A timer would close it, at the cost of a goroutine per job. That stays out until a measured failure shows it is needed.

## Migration Plan

Ships in `v0.3.0-rc.2`. Rollback is a revert.

## Open Questions

- What lowers the score in CI: Firefox's priority manager or a late fork? Answered by the diagnostics of task 3.1 when the step fails, or recorded as not reproduced after 20 green runs (task 4.2). **Not reproduced** (2026-12-04): the step passed 20 runs in a row on PR #29 (task 4.2), and no failure left diagnostics to name a writer.
