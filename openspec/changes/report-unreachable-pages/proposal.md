# Proposal

## Why

Backlog B29. When the baseline's run a hits a bot wall, a timeout or a navigation error, the capture writes `<slug>/failed.json` with the reason. But the bundle never reads it. Every result of the page says `failed` with "baseline capture missing: not captured", and so does the `page-done` progress event. `summary.schema.json`, `progress.schema.json`, SPEC-bundle-schema and SPEC-capture all promise `unreachable` for this case, and the PR comment's "page could not be loaded (unreachable, or a bot check)" line never shows on a real run. The status is part of the public surface the stable promises. The owner chose to fix the code, not the schema, before the stable (2026-12-02).

## What Changes

- A page with `failed.json` gets status `unreachable` in every result of `summary.json` and in its `page-done` event. Each result carries the `failed.json` reason as its warning.
- A missing capture of a reachable page stays `failed`, with the warning it has now.
- Exit codes do not change: an unreachable page has no successful capture, as before.
- The report self-test (`e2e-report.yml`) asserts `unreachable` and the comment's "page could not be loaded" line for `bot-wall.html`, instead of accepting either status.

Not **BREAKING**: `unreachable` was always in the schemas, the wrappers' types and the comment. A consumer that treated a bot wall as `failed` now sees `unreachable`. The release notes say so.

## Capabilities

### New Capabilities

- `unreachable-pages`: how a page the capture marked unreachable is reported.

### Modified Capabilities

None.

## Impact

- Code: `internal/cli/bundle.go` (`writeBundle`), `internal/cli/run.go` (`pageStatus`).
- Tests: `internal/cli/botwall_test.go` (a bot wall and a baseline timeout on the fake machine, with the summary validated against the schema).
- CI: `.github/workflows/e2e-report.yml` (the bot-wall step).
- Docs: `specs/SPEC-bundle-schema.md`, `specs/SPEC-capture.md` if needed, the wiki pages that describe `writeBundle` and `pageStatus`, `tasks/backlog.md` (B29).
- Release: `v0.3.0-rc.2` (release-v0-3-0 task 3.12).
