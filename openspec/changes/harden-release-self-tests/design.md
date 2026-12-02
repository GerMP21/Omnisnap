# Design

## Context

See proposal.md for the two problems.

- **What `e2e-report.yml` asserts today** (assert job, after `report.yml` ran on Linux, Windows and macOS and merged the bundles):
  - no `*.error.txt` in the per-OS bundles says "painted none of the page's text" (B17);
  - `merged/summary.json` exists, `merged/comment.md` holds the `omnisnap-report` marker and `table#target`;
  - `merged/summary.json` lists three hosts.

  A host is listed as soon as its bundle reaches the merge, even when every capture in it failed, and `table#target` needs only one host. The pages are `01-card-width.html` (47 elements: below the bot-wall rule on every host) and `03-overflow.html` (82 elements: the one page every host should compare).
- **What a merged summary looks like.** In the `v0.2.0-rc.5` release run (46197887129, artifact `selftest-report-merged`, downloaded 2026-11-29), page slugs carry the server's host and port (`127.0.0.1-8099-03-overflow.html`), host ids are `os-arch` (`darwin-arm64`, `linux-amd64`, `windows-amd64`), and every result has `host.os`. The `03-overflow.html` results were: Linux firefox and webkitgtk `ok`; Windows edge and firefox `ok`; macOS edge, firefox and safari `ok`. All `01-card-width.html` results were `failed`. So the new check passes on today's release, and it would have failed a release that captured nothing on Windows.
- **The other self-test.** `e2e-action.yml` serves no pages on Windows on purpose, so every Windows capture there fails and its merged comment must say so. It cannot show that a release binary captures on Windows, and this change keeps it as the fault-injection test.
- **The deferred B6 checks** (`openspec/changes/archive/2026-11-29-cap-live-browsers/tasks.md`):
  - 2.5: on a Linux VM with 4 GB and no swap, a memory hog (`stress-ng --vm 1 --vm-bytes 90%`) next to a three-engine job; `journalctl -k` must show the kernel's out-of-memory killer picking an Omnisnap browser, and the job must still write its bundle, with the crash policy's retry or a lost engine. Both halves are already shown separately: every launched process reads `oom_score_adj` 1000 (42 processes locally, 34 on CI, run 45868538448), and a killed browser is retried or marked lost (Task 89).
  - 3.7, second run: the planted suite with all eight engines on the owner's machine and `--max-browsers 8` (one group), compared with the first run (`--max-browsers 3`, three groups, done 2026-11-25): 24 of 24 planted findings and no Report cause on the controls in both, and the same run pairing per engine. The owner's machine had 3.9 GB available with swap full, and eight engines need about 3.8 GB (the sum of the single-engine peaks, task 1.1), so it was deferred.
  - The first run also found 24 `intent-size` Report causes on `28-table-layout` for every engine (budget 3). That is backlog B13, fixed in change `fix-selector-and-triage-noise`, which also ships in `v0.3.0-rc.1`.
- **Tools at hand.** `test/wrappers/check_summary.py <summary.json>` checks the planted gates (recall, budgets, controls, KB fixtures) on any summary, standard library only. The task 1.1 memory sampler of `cap-live-browsers` was a throwaway kept out of the repository, and stays so.

## Goals / Non-Goals

**Goals:**
- A release whose binary captures nothing on any one of the three operating systems is red before npm and PyPI.
- The two B6 checks are tracked tasks with checkboxes until they are done or dropped by the owner.

**Non-Goals:**
- A fault-injected run of the reusable-workflow self-test in CI. `report.yml` is the consumer's workflow, and adding a fault switch to it, or to the self-test's inputs, would add test-only paths to what consumers run.
- Running the B6 checks on hosted runners: they have neither the engines (Brave, Firefox ESR and WPE are missing) nor a way to starve memory safely.
- Making the B6 checks automatic.

## Decisions

### 1. Check every host, not only Windows

The step checks each operating system in `hosts` of the merged summary: for each `os` among `linux`, `windows` and `darwin`, at least one result whose `page.url` ends with `/03-overflow.html` has status `ok` or `diverged`. Both statuses mean both captures exist (`failed` means a capture is missing, `unreachable` that the baseline failed or hit a bot wall: `summary.schema.json`, `result.status`).

B8 names Windows because it is the only host no self-test proves today. Linux and macOS are proven by `e2e-action.yml`, but only for a binary built from the tag, not for the published asset `report.yml` downloads. Checking all three costs nothing, and `e2e-report.yml` already requires all three hosts to reach the merge.

*Alternative:* Windows only, as B8 is worded. Rejected: it leaves the same hole for a broken macOS or Linux asset, which is the asset consumers download.

### 2. Match the page by URL, inline in the workflow

The slug depends on the server's host and port (`127.0.0.1-8099-03-overflow.html`), so the check matches `page.url` by its file name. The script is a few lines of `python3` in a new step of the assert job, like the host count already is. The failure prints one `::error::` line per host that has no successful result, with the statuses it did have, for example `::error::windows has no successful capture of 03-overflow.html (results: failed, failed)`.

*Alternative:* a script file under `tools/` with a unit test. Rejected for now: one condition does not need a module, and the step is checked against two real summaries before it lands (task 1.2). If the assert job grows further, the checks move to a tested script together.

### 3. Prove the step on real summaries, not by breaking a release

The step is run by hand on the `v0.2.0-rc.5` merged summary (passes) and on a copy where Windows' `03-overflow.html` results are set to `failed` (fails, naming `windows`). Then the pull request runs `e2e-report.yml` for real, since its `pull_request` paths include the file, with the newest release binary. That covers B8's "a dispatched run with a binary that cannot capture on Windows is red" without publishing a broken binary to test with.

### 4. The B6 checks run on the v0.3.0-rc.1 binary, on a machine the owner provides

Both are run with the `v0.3.0-rc.1` release binary (`omnisnap_v0.3.0-rc.1_linux_amd64` from its GitHub release), so their record names a released build. For 3.7's second run that binary also carries B13's fix, so `check_summary.py` can hold the per-page budgets too. The two runs of 3.7 are taken with the same binary, on the same machine, the same day, so the run pairing comparison means something; the first run of 2026-11-25 is not reused.

- **2.5 (out-of-memory):** a Linux VM with 4 GB of memory and no swap (for example Ubuntu 26.04 in a local hypervisor), with Chrome, Firefox, WebKitGTK and Weston installed and `stress-ng` on the VM only. `stress-ng` is a tool on the VM, not a project dependency.
- **3.7 (eight at once):** the owner's machine with at least 8 GB available (other applications closed, swap not full), or a Linux VM with 16 GB with all eight engines installed (Brave, Chrome, Chromium, Edge, Firefox, Firefox ESR, WebKitGTK, WPE). The owner chooses which (Open Questions).

The record of each goes in this change's task line: date, machine, binary, the commands, the kernel log line or the gate results, and the exit code. Nothing is committed under `testdata/`.

## Risks / Trade-offs

- [A flaky host makes the release run red more often] → the check only needs one successful result per host, out of two or three engines, on a static local page, and the rc.5 run had every one `ok`. A flaky red run can be re-run alone (`docs/internals/Release-Process.md`), and the step's error names the host, so a real break is easy to tell from a flake.
- [A runner image drops a browser and a host ends with only its baseline] → a host with only one engine has no result at all, so the check fails and names it. That is the point: a host that compares nothing should not count as tested.
- [The out-of-memory killer picks a process outside the job on the VM (sshd, the hypervisor agent)] → the test is a VM with nothing else of value on it, and that outcome is itself the result to record: it would mean the score did not work.
- [The eight-engine run gets the owner's own browsers killed again, as on 2026-11-25] → it runs only with 8 GB free or on a VM, and the owner's personal Firefox is closed during the run.
- [The checks never get a machine] → the owner can drop them; task 2.4 records that and closes B6 for what shipped.

## Migration Plan

- The new step lands on `dev`, and the pull request's own `e2e-report.yml` run tests it against `v0.2.0-rc.5`. From `v0.3.0-rc.1` on, every release run's `e2e-report` job includes it, and `packages` waits for it as before.
- Rollback: revert the step. Nothing else depends on it.

## Open Questions

- **Do the two B6 checks gate the stable `v0.3.0`?** The owner deferred them to after `v0.3.0` on 2026-11-26, and then put this change into v0.3.0-rc.1 on 2026-11-29. Recommendation: they do not gate it. The B8 step ships with v0.3.0-rc.1 and gates every release; the B6 checks run on the v0.3.0-rc.1 binary as soon as a machine is available, before or after the stable tag, and B6 stays open until they are recorded. If the owner wants them to gate the stable, `release-v0-3-0` gets a dependency on tasks 2.2 and 2.3.
- **Which machine runs 3.7's second run:** the owner's machine with 8 GB free, or a 16 GB VM with the eight engines installed? Recommendation: the owner's machine, which already has all eight engines and the first run's setup, with other applications closed and swap cleared. This does not change the tasks, only the line they record.
