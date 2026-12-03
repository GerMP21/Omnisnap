# Design

## Context

- `capture.WriteFailure` writes `failed.json` (`slug`, `url`, `reason`, `at`) and `capture.ReadFailure` reads it. `--resume` already uses it (`capture.ResumeState`).
- `writeBundle` (`internal/cli/bundle.go`) sets `failed` with "baseline capture missing: <captureError>" when the baseline's `-a.json` cannot be read. `pageStatus` (`internal/cli/run.go`) returns `failed` when any engine's `-a.json` is missing.
- Consumers already handle `unreachable`: the PR comment (`page could not be loaded (unreachable, or a bot check)`), `tools/site/build.py` (`NOT_COMPARED`), the wrappers' `PageStatus` types, the release self-test's assert (it accepts either status today).

## Goals / Non-Goals

**Goals:** the status and the reason the schemas promise. **Non-goals:** changing the failure policy, the exit codes or `failed.json`'s format.

## Decisions

1. **`failed.json` decides.** `writeBundle` reads it once per page with `capture.ReadFailure`. When it exists, every result of the page is `unreachable` with the warning `f.Reason`, before the baseline and engine checks. `pageStatus` checks it first too. One source of truth, the file the capture writes and `--resume` reads.
2. **The reason is the warning as written.** "baseline capture missing: not captured" goes for this case; the reason already names the element count and title, or the timeout or navigation error.
3. **An unreadable `failed.json` is reported, not hidden.** `ReadFailure` returns a decode error for a corrupt file: the results stay `unreachable` with the warning `page marked unreachable (failed.json: <error>)`.
4. **The self-test tightens.** `e2e-report.yml`'s bot-wall step requires `unreachable` on every OS and the comment line `page could not be loaded`. Its comment about B29 goes.

## Risks / Trade-offs

- [A consumer filtered on `failed` for bot walls] → `unreachable` was documented for that case from the start; the release notes name the change.

## Migration Plan

Ships in `v0.3.0-rc.2`. Rollback is a revert.

## Open Questions

None.
