# Tasks

## 1. Records

- [x] 1.1 Point backlog B30 at this change (in progress, for `v0.3.0-rc.2`, with the local findings: Firefox 161's Linux writer never logged and no process went below 1000 in the probes). Verify: `grep -n 'reapply-oom-score' tasks/backlog.md` finds B30's Status line.
  - Note 2026-12-02: backlog Status lines point here.

## 2. Re-apply after the load

- [x] 2.1 `capture.Options.AfterLoad`, called in `capture.Page` after the navigation and settle, before extraction (design decision 1); the CLI passes its re-apply. Verify: a test in `internal/capture` with a fake session records that `AfterLoad` runs after `Navigate` and before the first extraction call; a fake-machine test in `internal/cli` counts one re-apply per session plus one per capture; `go test ./internal/capture/ ./internal/cli/` passes.
  - Note 2026-12-02: capture.Options.AfterLoad and capture.Plan.AfterLoad, run after the first settle, before stabilize; run.go passes afterSession. TestAfterLoadRunsAfterNavigateBeforeExtract; TestOOMScoreAfterEverySession expects sessions + 10 captures. Both fail with the call removed.
- [x] 2.2 SPEC-process's "Resources" bullet and the wiki say the score is applied at launch, when each tab opens, and after each page loads. Verify: `go test ./test/internals/` passes.
  - Note 2026-12-02: SPEC-process Resources; Process-Management.md, Capture-Pipeline.md, CLI-and-Orchestration.md, Testing-and-CI.md. go test ./test/internals/ ok.

## 3. The test and CI

- [x] 3.1 `TestOOMScoreOnRealBrowsers` re-applies and re-reads before it fails, and a failure prints the diagnostics (design decision 3). Verify: `go test -tags browsers ./internal/process/ -run TestOOMScoreOnRealBrowsers -count=10` passes on the owner's machine.
  - Note 2026-12-02: Re-apply, 200 ms, re-read; diagnostics: command line, parent, /proc status. -count=10 passed here (Chrome, Firefox 161, WebKitGTK: 41 processes, 0 below 1000 at the first read).
- [x] 3.2 The "Out-of-memory score (Linux)" step in `ci.yml` logs `LinuxProcessPriority` and uploads the log on failure (design decision 4). Verify: the step's YAML parses (`actionlint` or the workflow's own run on the pull request).
  - Note 2026-12-02: MOZ_LOG=LinuxProcessPriority:5,ProcessPriorityManager:5 into $RUNNER_TEMP/oom-moz; artifact oom-moz-log-<run_attempt> on failure (unique per re-run, for 4.2). actionlint clean; locally the log files are written under the test.

## 4. Verification and hand-off

- [x] 4.1 Run `go vet ./...` and `go test ./...`. Verify: both pass.
  - Note 2026-12-02: go vet ./... (also with -tags browsers e2e) and go test ./... pass on the rc.2 working tree (2026-12-02).
- [x] 4.2 On the pull request, the driver conformance job's OOM step passes 20 runs in a row on `ubuntu-latest` (the owner re-runs the job, or approves dispatching it). Record the run IDs here, and any failure's diagnostics, and answer the design's open question.
  - Done 2026-12-04: 20 runs in a row of "driver conformance (ubuntu-latest)" on PR #29 passed the "Out-of-memory score (Linux)" step: CI 47331127567 (on `167b1a9`, attempt 1); 47333158536 (on `804e4a6`) attempts 2 to 20, jobs 145049961916, 145102042554, 145103655204, 145104664701, 145105979360, 145107626326, 145108964882, 145109979574, 145110981392, 145112007118, 145113031000, 145114700983, 145115714354, 145116755926, 145118092836, 145119144620, 145120461368, 145121475097 and 145122523095. Attempt 1 of 47333158536 skipped the step (Conformance failed first on WebKitGTK's viewport, 1024x691, unrelated), so it neither passed nor broke the run. `main`'s CI 47336845278 on the merge `a90ad8b` also passed it. No run failed, so no `oom-moz-log` artifact was written. The design's open question is recorded as not reproduced: with the score re-applied after each page load, no Firefox process kept a lower score in 20 runs, so neither Firefox's priority manager nor a late fork could be named.
- [x] 4.3 Hand off to `release-v0-3-0` task 3.12: the release-note line (on Linux the browsers' out-of-memory score is re-applied after each page loads). Backlog B30 becomes done when rc.2 ships and 4.2 is recorded. Verify: `grep -n 'reapply-oom-score' openspec/changes/release-v0-3-0/tasks.md` finds it.
  - Note 2026-12-02: release-v0-3-0 3.12 lists the change and its line; B30 done after 4.2.
