# Tasks

## 1. Records

- [x] 1.1 Point backlog B29 at this change (in progress here, for `v0.3.0-rc.2`; owner 2026-12-02: the code changes, not the schema). Verify: `grep -n 'report-unreachable-pages' tasks/backlog.md` finds B29's Status line.
  - Note 2026-12-02: backlog Status lines point here.

## 2. The status

- [x] 2.1 `writeBundle`: a page with `failed.json` gives every result `unreachable` and the reason as its warning (design decisions 1 to 3). Verify: `TestChallengeTitleIsABotWall` checks the status, the warning and the schema; a new test does the same for a baseline timeout on the fake machine; `go test ./internal/cli/` passes.
  - Note 2026-12-02: bundle.go reads capture.ReadFailure before the baseline check; TestChallengeTitleIsABotWall and TestBaselineTimeoutIsUnreachable (fakeMachine.timeoutNav) check status, warning and schema; TestEveryCaptureFailedIsExit3 now expects unreachable (a baseline navigation error). A corrupt failed.json gives the "page marked unreachable (failed.json: …)" warning; no test covers that branch.
- [x] 2.2 `pageStatus`: `unreachable` when `failed.json` exists. Verify: the bot-wall test reads `--json` progress and finds `page-done` with status `unreachable`.
  - Note 2026-12-02: pageStatus checks failed.json first; both tests read the --json page-done event (the event type is page-done, not page_done: the change artifacts are corrected).
- [x] 2.3 A reachable page with a missing engine capture stays `failed`. Verify: an existing or new fake-machine test with a failed Firefox capture still gives `failed` and `firefox capture missing: …`.
  - Note 2026-12-02: TestMissingEngineCaptureStaysFailed: Firefox navigation fails, the baseline loads: failed, "firefox capture missing: …", no failed.json, page-done failed.

## 3. CI and docs

- [x] 3.1 `e2e-report.yml`'s bot-wall step requires `unreachable` and `page could not be loaded` (design decision 4). Verify: `grep -n 'B29' .github/workflows/e2e-report.yml` finds nothing; the step's Python and grep accept only the new status.
  - Note 2026-12-02: e2e-report.yml requires unreachable plus the bot-wall reason and the "page could not be loaded" row; the B29 comment is gone. Also e2e-action.yml (not in the plan): its Windows fault injection (connection refused) now gives unreachable, so its comment check greps "| page could not be loaded (unreachable, or a bot check) |" instead of "| capture failed |". actionlint clean.
- [x] 3.2 Specs and wiki: SPEC-bundle-schema's `status` line says when each value is written; every wiki page `grep -rl` finds for `bundle.go` and `run.go` that describes the result status. Verify: `go test ./test/internals/` passes.
  - Note 2026-12-02: SPEC-bundle-schema status line; CLI-and-Orchestration.md (writeBundle, botwall tests), GitHub-Action.md (both self-tests). README and github-action-setup.md already said unreachable. go test ./test/internals/ ok. e2e-report.yml is strict only on a tagged run: a PR run tests the newest published binary, which predates B29.
- [x] 3.3 Run `go vet ./...` and `go test ./...`. Verify: both pass.
  - Note 2026-12-02: go vet ./... (also with -tags browsers e2e) and go test ./... pass on the rc.2 working tree (2026-12-02).
- [x] 3.4 Hand off to `release-v0-3-0` task 3.12: the release-note line (a bot wall or a baseline timeout is now `unreachable`, with the reason, in `summary.json`, progress and the PR comment) and the check on the tag (the report self-test's bot-wall step). Backlog B29 becomes done when rc.2 ships. Verify: `grep -n 'report-unreachable-pages' openspec/changes/release-v0-3-0/tasks.md` finds it.
  - Note 2026-12-02: release-v0-3-0 3.12 lists the change, its line and the tag check.
