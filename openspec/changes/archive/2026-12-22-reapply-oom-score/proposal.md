# Proposal

## Why

Backlog B30. `TestOOMScoreOnRealBrowsers` failed once in CI (`e30ca3d`, run 46799737348): a Firefox `Web Content` process read `oom_score_adj` 0 right after `ApplyOOMScore`, where every descendant must read 1000. A child inherits its parent's score, and Firefox's parent reads 1000 from its start. So either Firefox lowered the score itself, or something forked from a process that was never set. The owner asked for this before the stable (2026-12-02).

What is known (2026-12-02, on the owner's machine, Firefox 161):
- Firefox has a Linux writer for `/proc/<pid>/oom_score_adj` (`LinuxProcessPriority - SetProcessPriority` and the path are in `libxul.so`), driven by its process priority manager. An unprivileged process may lower a score down to the lowest value the process ever had, which is 0 for a Firefox child, since Omnisnap raises the parent from outside without `CAP_SYS_RESOURCE`.
- In 20-second probes that navigated a tab every 2 s, with `MOZ_LOG` on `ProcessPriorityManager`, `LinuxProcessPriority` and `Hal`, the manager moved content processes through PREALLOC, FOREGROUND and BACKGROUND. But the Linux writer never logged, and no process went below 1000. The cause is not reproduced on this Firefox, so CI's Firefox may differ.

Either way the score is re-applied only when a tab opens. A process that Firefox lowers, or that appears while the page loads, keeps a low score for the whole measurement, which is when memory is short.

## What Changes

- The score is re-applied once more after a page has loaded, before it is measured (and still when each tab opens).
- `TestOOMScoreOnRealBrowsers` re-applies and re-reads before it fails, so a fork that is legitimately late cannot fail it. A process still below 1000 after the re-apply fails it, and the failure names the process's parent, its start time relative to the re-apply, the browser version and the scores of its siblings, so the next CI failure shows the cause.
- The CI step logs Firefox's `LinuxProcessPriority` module, so a run where Firefox writes the score shows it.
- SPEC-process says when the score is applied.

Not **BREAKING**.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `browser-concurrency`: the out-of-memory requirement says the score is re-applied after each page loads.

## Impact

- Code: `internal/capture` (`Options` gains a hook run after the page loads), `internal/cli/run.go` (passes the re-apply), `internal/process/oom_browsers_test.go`.
- CI: `.github/workflows/ci.yml` (the "Out-of-memory score (Linux)" step's environment).
- Docs: `specs/SPEC-process.md` ("Resources"), the wiki pages for the touched files, `tasks/backlog.md` (B30).
- Release: `v0.3.0-rc.2`. The step must pass 20 runs in a row on `ubuntu-latest`, which needs the pull request (task 4.2).
