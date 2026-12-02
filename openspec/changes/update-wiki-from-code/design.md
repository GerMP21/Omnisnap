# Design

## Context

See proposal.md for why. What shapes the approach:

- **The wiki has its own test.** `test/internals/internals_test.go` runs in every `go test ./...`. It checks the following:
  - every page but Home, Glossary, `_Sidebar` and `_Footer` ends with `## Source files`;
  - every repository link points at `main` without a line anchor and names a path that exists (`blob/` for files, `tree/` for directories);
  - every non-test Go file under `cmd/`, `internal/`, `tools/` and `assets/` is named in some page's Source files;
  - links between pages resolve;
  - the sidebar links every page.

  It cannot tell whether a sentence is still true. That is rule 7 in `CONTRIBUTING.md`: a change updates every page that describes what it touched.
- **v0.3.0-rc.1 changes code that these pages describe.** `align-specs-with-code` (version output, auto-warm, filter-list versions, background-image SSIM, the `webkit` alias, the KB in `assets/kb/`, `internal/schema/cmd/validate`), `fix-audit-code-bugs` (B22 to B27), `fix-lab-labels`, `fix-selector-and-triage-noise`, `harden-install` and `harden-release-self-tests` each update their own pages under rule 7. This change covers what was already wrong at `44d8299`, plus the areas nobody checked, and runs last.
- **Observed at `44d8299`:**
  - `defaultMaxBrowsers = 3` and the `--max-browsers` flag are in `internal/cli/options.go`, and the groups are in `runJob` (`run.go`). `groups_test.go` tests them.
  - `signals_windows.go` returns only `os.Interrupt`, and SIGTERM and SIGHUP are in `signals_unix.go`.
  - `TestCaptureOnePage` and five other tests are in `internal/capture/capture_test.go`. `fake_test.go` holds only the fake session.
  - `policy.go` writes `failed.json`.
  - `cost_browsers_test.go` skips both `TestLaneWallTime` and `TestPlantedDiskBudget` unless `OMNISNAP_COST=1`.
  - `ci.yml`'s test job runs "Website build tests" (`python3 -m unittest discover tools/site`, Linux only).
  - In the conformance job, the viewer step and "Out-of-memory score (Linux)" run on Linux only; "Process cleanup (Job Objects)", "Install fixtures (Windows)" and "Branded blocking (Edge)" run on Windows only; "Enable Safari" runs on macOS only. So `TestBlinkLaunchCloseCycles`, `TestWebKitCyclesLeaveNoProcesses` and the real-browser process tests do not run on Linux or macOS in CI.
  - `release.yml`'s jobs are `release`, `deploy`, `e2e-action`, `e2e-report` and `packages`, and `packages` needs `[release, e2e-action, e2e-report]`.
  - Tests read these environment switches: `CI`, `OMNISNAP_CHROME`, `OMNISNAP_COST`, `OMNISNAP_EXPECT_BROWSERS`, `OMNISNAP_EXPECT_ENGINES`, `OMNISNAP_FIREFOX`, `OMNISNAP_GOLDEN_WEBKIT`, `OMNISNAP_SAFARIDRIVER`, `OMNISNAP_WEBKIT_BROWSER`, `OMNISNAP_WEBKIT_CONFORMANCE`, `OMNISNAP_WEBKIT_DRIVER`, `OMNISNAP_WEBKIT_VIEWPORT` and `WEBKIT_HEADLESS`. The product code also reads `OMNISNAP_NO_SANDBOX`, `OMNISNAP_WEBKIT`, `OMNISNAP_WPE_BROWSER` and `OMNISNAP_WPE_DRIVER`.
  - `internal/discovery/linux.go` (`wpeSource`) and `internal/process/wpe.go` (`FindWPE`) read `OMNISNAP_WPE_DRIVER` and `OMNISNAP_WPE_BROWSER`.
  - `action/action.yml` has the `allow-small-pages` input (default `"false"`) and the `bundle` output. `e2e-action.yml` passes `allow-small-pages: "true"`. `report.yml` has no such input.
  - `assets/model/gbdt-meta.json` `cv.trees_at_rules_recall` is `fp 686`, `false_alarm_rate 0.1477`, `reports_per_clean_page 1.50`.
  - A single-family run exits 0 with a hint (`TestSingleFamilyHint`, `run.go`). Exit 2 means no usable baseline. CLI-and-Orchestration's exit table and Architecture step 2 still say "fewer than two engine families".
- **Areas the audit did not check, and where their truth lives:**
  - Process-Management's per-family rows: `prefs.go`, `webkit.go`, `wpe.go`.
  - Drivers' capability table: `Capabilities()` in `cdp/session.go`, `bidi/session.go` and `classic/session.go`.
  - Install's sizes: `TestInstallESRFromMozilla`'s log in the latest "Install (network)" run. Its Windows chain: `find7z`, `carve7z` and `extract7z` in `sfx.go`.
  - Merge-and-PR-Comment's layout: `Merge` and `Apply` in `merge.go`.
  - Viewer's behaviours: `app.js`.
  - Website's hero numbers: `findings.json` in the `omnisnap-merged` artifact of release run 46175620749.
  - The Glossary's probes: `assets/inject/probes.js`. Triage's consequence thresholds: `consequences.go`.

## Goals / Non-Goals

**Goals:**
- Every sentence on the touched pages that names a file, function, flag, test, threshold, number or CI step can be traced to the code or a run at the v0.3.0-rc.1 tag.
- The seven areas the audit did not cover have been checked, each with a recorded result.

**Non-Goals:**
- Changing code, workflows or tests, even where a check finds the code wrong (decision 3).
- Pages a v0.3.0-rc.1 code change rewrites under rule 7, beyond the final check.
- Restructuring pages or the sidebar. Edits stay at the sentence and table-row level.

## Decisions

### 1. The change runs last, and each fix re-checks its claim first

The tasks are applied after every other v0.3.0-rc.1 change has merged into `dev`, just before `release-v0-3-0` tags `v0.3.0-rc.1`. Each task starts by re-reading the code it cites, because an v0.3.0-rc.1 change may already have fixed the sentence (rule 7) or changed the code under it. A task whose finding is gone records "already fixed by `<change>`" in its line and edits nothing. This avoids two changes editing the same row and keeps the record honest.

*Alternative:* land the today's-drift fixes now and only the final check at the end. Rejected: the pages change again in v0.3.0-rc.1 (CLI-and-Orchestration, Capture-Pipeline, Release-Process, Triage, Branded-Browsers, Repository-Layout), so early edits would conflict with those changes. The owner also asked for this change to run last.

### 2. A coverage check reads the code and compares claim by claim, and its result is recorded

For each area that was not covered, the task lists every factual claim in the named section: each flag, environment variable, threshold, size, function name and behaviour. It reads the code or run that backs the claim and records the result in the task's line, as the house record style does ("matches", or "fixed: <what>"). It fixes the page where they differ. Numbers measured on a run (Install's sizes, Website's hero) cite the run ID they now come from.

### 3. When a check finds the code wrong, the page says what the code does, and the bug goes to the backlog

This is a documentation change. If a coverage check shows that the code, not the page, is wrong (a prefs value that defeats its own comment, say), the page describes the code's real behaviour. The problem becomes a new backlog item in `tasks/backlog.md` with its evidence, numbered after the highest existing item, and its Status line says "proposed". This task's line names that item. The fix is planned separately (AGENTS "Planning").

### 4. The environment switches are listed in full, split by who reads them

Testing-and-CI's switch list becomes two short lists. The first holds switches that tests read: CI expectations, cost runs, and browser-path overrides for the harnesses. The second holds switches that the product reads and tests set: `OMNISNAP_NO_SANDBOX`, `OMNISNAP_WEBKIT`, `OMNISNAP_WPE_*` and `WEBKIT_HEADLESS`. Each entry names the test or file that reads it. A full list is what a contributor needs when a harness skips on their machine.

*Alternative:* keep the list as "the CI subset" and say so. Rejected: the local overrides (`OMNISNAP_CHROME`, `OMNISNAP_WEBKIT_DRIVER` and the rest) are exactly what is undocumented today.

### 5. Exit-code wording follows `align-specs-with-code`'s SPEC-cli fix

The exit-code-2 rows in CLI-and-Orchestration and Architecture take the meaning that `align-specs-with-code` writes into SPEC-cli: no usable baseline, meaning no Blink browser, a baseline that is missing or not Blink, or one that did not start. If that change has already fixed the wiki rows, the task records it and moves on.

## Risks / Trade-offs

- [The v0.3.0-rc.1 changes run late, and this change squeezes the tag] → Group 1's tasks are small and independent. Task 4.1, the final check, can start as soon as the last code change merges. A task whose page an unmerged change still rewrites waits for that change. The rest go ahead.
- [A coverage check needs a run artifact that has expired (Website's hero, from run 46175620749)] → Use the newest release run's `omnisnap-merged` artifact instead, and update the page to cite that run. If the numbers changed, the hero SVG in `site/index.html` is out of date too. That is a site edit, outside this change, and it goes to `update-records-and-user-docs` or the backlog.
- [New links point at files that exist on `dev` but not yet on `main`] → `test/internals` checks the working tree, and `wiki.yml` publishes only from `main`, so the pages and the files they link reach `main` together in the v0.3.0-rc.1 merge.

## Migration Plan

Docs only. It merges into `dev` last before `v0.3.0-rc.1`. `wiki.yml` republishes the GitHub Wiki when `dev` reaches `main`. Rollback is a revert, and the next publish mirrors it.

## Open Questions

- **Code bugs a coverage check finds: v0.3.0-rc.1, or after `v0.3.0`?** Decision 3 puts them in the backlog. Whether one of them is worth a code change in v0.3.0-rc.1 is the owner's call, item by item. Recommendation: none goes into v0.3.0-rc.1 unless it misleads users or breaks a gate. The candidate already carries the owner's seven spec-driven code changes and B22 to B27.
